// Package agent provides the agent runner implementation.
package agent

import (
	"context"
	"fmt"
	"io"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/cornjosh/helloclaw/internal/memory"
	"github.com/cornjosh/helloclaw/pkg/errors"
)

// MemoryManager interface for agent memory operations.
type MemoryManager interface {
	GetOrCreateConversation(id string) (*memory.Conversation, error)
	AppendMessage(convID string, msg *schema.Message) error
	GetRecentMessages(convID string, limit int) ([]*schema.Message, error)
	GetFullSystemPrompt() (string, error)
	ClearConversation(convID string) error
	GetAllMessages(convID string) ([]*schema.Message, error)
}

// ChatModel interface for LLM models.
type ChatModel interface {
	Generate(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.Message, error)
	Stream(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error)
	BindTools(tools []*schema.ToolInfo) error
}

// Runner is the agent runner that executes the ReAct loop.
type Runner struct {
	config    *Config
	memory    MemoryManager
	tools     []tool.InvokableTool
	context   *Context
	state     *RunnerState
	chatModel ChatModel
}

// RunnerOption is a functional option for creating a runner.
type RunnerOption func(*Runner) error

// WithConfig sets the config for the runner.
func WithConfig(cfg *Config) RunnerOption {
	return func(r *Runner) error {
		r.config = cfg
		return nil
	}
}

// WithMemory sets the memory manager for the runner.
func WithMemory(m MemoryManager) RunnerOption {
	return func(r *Runner) error {
		r.memory = m
		return nil
	}
}

// WithTools sets the tools for the runner.
func WithTools(tools ...tool.InvokableTool) RunnerOption {
	return func(r *Runner) error {
		r.tools = tools
		return nil
	}
}

// WithChatModel sets the chat model for the runner.
func WithChatModel(model ChatModel) RunnerOption {
	return func(r *Runner) error {
		r.chatModel = model
		return nil
	}
}

// NewRunner creates a new agent runner.
func NewRunner(opts ...RunnerOption) (*Runner, error) {
	runner := &Runner{
		config: DefaultConfig(),
		state:  NewRunnerState(),
	}

	for _, opt := range opts {
		if err := opt(runner); err != nil {
			return nil, err
		}
	}

	// Initialize context
	runner.context = NewContext(runner.config.ConversationID)
	runner.context.MaxIterations = runner.config.MaxIterations

	return runner, nil
}

// Process processes a message and returns the response.
func (r *Runner) Process(ctx context.Context, input string) (string, error) {
	r.state = NewRunnerState()
	r.state.SetPhase(PhaseThinking)

	// Load system prompt
	if r.memory != nil {
		systemPrompt, err := r.memory.GetFullSystemPrompt()
		if err == nil && systemPrompt != "" {
			r.context.SetSystemPrompt(systemPrompt)
		}
	}

	// Load conversation history
	if r.memory != nil && r.config.ConversationID != "" {
		history, err := r.memory.GetRecentMessages(r.config.ConversationID, r.config.MaxContextWindow)
		if err == nil {
			r.context.History = history
		}
	}

	// Add user message to context
	userMsg := &schema.Message{
		Role:    schema.User,
		Content: input,
	}
	r.context.AddMessage(userMsg)

	// Save user message to memory
	if r.memory != nil {
		r.memory.AppendMessage(r.config.ConversationID, userMsg)
	}

	// Build messages for model
	messages := r.context.GetMessagesForModel()

	// Execute ReAct loop
	response, err := r.runReActLoop(ctx, messages)
	if err != nil {
		r.state.SetError(err.Error())
		return "", err
	}

	// Save assistant message to memory
	if r.memory != nil {
		assistantMsg := &schema.Message{
			Role:    schema.Assistant,
			Content: response,
		}
		r.memory.AppendMessage(r.config.ConversationID, assistantMsg)
	}

	r.state.Complete(response)
	return response, nil
}

// runReActLoop executes the ReAct loop.
func (r *Runner) runReActLoop(ctx context.Context, messages []*schema.Message) (string, error) {
	for {
		// Check iteration limit
		if r.context.IsOverIterationLimit() {
			return "", errors.ErrMaxIterationsExceeded
		}

		r.state.SetPhase(PhaseThinking)
		r.context.IncrementIteration()
		r.state.IncrementIteration()

		// Generate response from model
		if r.chatModel == nil {
			return "", errors.ErrModelNotConfigured
		}

		response, err := r.chatModel.Generate(ctx, messages)
		if err != nil {
			return "", fmt.Errorf("model generate failed: %w", err)
		}

		// Add assistant response to context
		r.context.AddMessage(response)

		// Check if there are tool calls
		if len(response.ToolCalls) == 0 {
			// No tool calls, return the response
			return response.Content, nil
		}

		// Add assistant message with tool_calls to messages before tool results
		messages = append(messages, response)

		// Process tool calls
		r.state.SetPhase(PhaseActing)
		for i := range response.ToolCalls {
			toolResult, err := r.executeToolCall(ctx, &response.ToolCalls[i])
			if err != nil {
				toolResult = fmt.Sprintf("Error: %v", err)
			}

			r.state.SetPhase(PhaseObserving)
			r.state.LastObservation = toolResult

			// Add tool result to messages
			toolMsg := &schema.Message{
				Role:       schema.Tool,
				Content:    toolResult,
				ToolCallID: response.ToolCalls[i].ID,
			}
			r.context.AddMessage(toolMsg)
			messages = append(messages, toolMsg)
		}
	}
}

// executeToolCall executes a tool call and returns the result.
func (r *Runner) executeToolCall(ctx context.Context, toolCall *schema.ToolCall) (string, error) {
	// Find the tool
	var targetTool tool.InvokableTool
	for _, t := range r.tools {
		info, err := t.Info(ctx)
		if err != nil {
			continue
		}
		if info.Name == toolCall.Function.Name {
			targetTool = t
			break
		}
	}

	if targetTool == nil {
		return "", fmt.Errorf("tool %s not found", toolCall.Function.Name)
	}

	// Execute the tool
	result, err := targetTool.InvokableRun(ctx, toolCall.Function.Arguments)
	if err != nil {
		return "", fmt.Errorf("tool execution failed: %w", err)
	}

	return result, nil
}

// Reset resets the conversation.
func (r *Runner) Reset(ctx context.Context) error {
	r.context.Clear()

	if r.memory != nil && r.config.ConversationID != "" {
		if err := r.memory.ClearConversation(r.config.ConversationID); err != nil {
			return err
		}
	}

	r.state = NewRunnerState()
	return nil
}

// SetConversationID sets the conversation ID.
func (r *Runner) SetConversationID(id string) {
	r.config.ConversationID = id
	r.context.ConversationID = id
}

// GetState returns the current runner state.
func (r *Runner) GetState() *RunnerState {
	return r.state
}

// GetContext returns the agent context.
func (r *Runner) GetContext() *Context {
	return r.context
}

// StreamReaderAdapter wraps a StreamReader to implement io.Reader.
type StreamReaderAdapter struct {
	stream *schema.StreamReader[*schema.Message]
	buffer []byte
}

// NewStreamReaderAdapter creates a new StreamReaderAdapter.
func NewStreamReaderAdapter(stream *schema.StreamReader[*schema.Message]) *StreamReaderAdapter {
	return &StreamReaderAdapter{
		stream: stream,
	}
}

// Read implements io.Reader.
func (a *StreamReaderAdapter) Read(p []byte) (n int, err error) {
	// If we have leftover buffer, use it
	if len(a.buffer) > 0 {
		n = copy(p, a.buffer)
		a.buffer = a.buffer[n:]
		return n, nil
	}

	// Read next chunk
	chunk, err := a.stream.Recv()
	if err != nil {
		return 0, err
	}

	if chunk == nil {
		return 0, io.EOF
	}

	// Copy content to buffer
	content := []byte(chunk.Content)
	n = copy(p, content)
	if n < len(content) {
		a.buffer = content[n:]
	}

	return n, nil
}

// Stream processes a message and streams the response.
func (r *Runner) Stream(ctx context.Context, input string) (io.Reader, error) {
	// Load system prompt
	if r.memory != nil {
		systemPrompt, err := r.memory.GetFullSystemPrompt()
		if err == nil && systemPrompt != "" {
			r.context.SetSystemPrompt(systemPrompt)
		}
	}

	// Add user message
	userMsg := &schema.Message{
		Role:    schema.User,
		Content: input,
	}
	r.context.AddMessage(userMsg)

	// Build messages
	messages := r.context.GetMessagesForModel()

	// Stream from model
	if r.chatModel == nil {
		return nil, errors.ErrModelNotConfigured
	}

	stream, err := r.chatModel.Stream(ctx, messages)
	if err != nil {
		return nil, err
	}

	return NewStreamReaderAdapter(stream), nil
}

// compile-time check
var _ interface {
	Process(ctx context.Context, input string) (string, error)
	Reset(ctx context.Context) error
} = (*Runner)(nil)
