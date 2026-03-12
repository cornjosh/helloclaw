// Package agent provides the agent runner implementation.
package agent

import (
	"time"

	"github.com/cloudwego/eino/schema"
)

// Context represents the agent's runtime context.
type Context struct {
	// ConversationID is the ID of the current conversation.
	ConversationID string `json:"conversation_id"`

	// SystemPrompt is the system prompt for the agent.
	SystemPrompt string `json:"system_prompt"`

	// History is the conversation history.
	History []*schema.Message `json:"history"`

	// Skills are optional skill descriptions.
	Skills []string `json:"skills,omitempty"`

	// Tools are the available tool definitions.
	Tools []*schema.ToolInfo `json:"tools,omitempty"`

	// CurrentIteration is the current ReAct iteration count.
	CurrentIteration int `json:"current_iteration"`

	// MaxIterations is the maximum iteration limit.
	MaxIterations int `json:"max_iterations"`

	// CreatedAt is when the context was created.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is when the context was last updated.
	UpdatedAt time.Time `json:"updated_at"`
}

// NewContext creates a new agent context.
func NewContext(conversationID string) *Context {
	return &Context{
		ConversationID:   conversationID,
		History:          make([]*schema.Message, 0),
		Skills:           make([]string, 0),
		Tools:            make([]*schema.ToolInfo, 0),
		CurrentIteration: 0,
		MaxIterations:    20,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
}

// AddMessage adds a message to the history.
func (c *Context) AddMessage(msg *schema.Message) {
	c.History = append(c.History, msg)
	c.UpdatedAt = time.Now()
}

// AddUserMessage adds a user message to the history.
func (c *Context) AddUserMessage(content string) {
	c.AddMessage(&schema.Message{
		Role:    schema.User,
		Content: content,
	})
}

// AddAssistantMessage adds an assistant message to the history.
func (c *Context) AddAssistantMessage(content string) {
	c.AddMessage(&schema.Message{
		Role:    schema.Assistant,
		Content: content,
	})
}

// AddToolMessage adds a tool result message to the history.
func (c *Context) AddToolMessage(toolCallID, content string) {
	c.AddMessage(&schema.Message{
		Role:       schema.Tool,
		Content:    content,
		ToolCallID: toolCallID,
	})
}

// SetSystemPrompt sets the system prompt.
func (c *Context) SetSystemPrompt(prompt string) {
	c.SystemPrompt = prompt
	c.UpdatedAt = time.Now()
}

// AddSkill adds a skill description.
func (c *Context) AddSkill(skill string) {
	c.Skills = append(c.Skills, skill)
	c.UpdatedAt = time.Now()
}

// AddTool adds a tool definition.
func (c *Context) AddTool(tool *schema.ToolInfo) {
	c.Tools = append(c.Tools, tool)
	c.UpdatedAt = time.Now()
}

// IncrementIteration increments the iteration count.
func (c *Context) IncrementIteration() {
	c.CurrentIteration++
	c.UpdatedAt = time.Now()
}

// ResetIteration resets the iteration count.
func (c *Context) ResetIteration() {
	c.CurrentIteration = 0
	c.UpdatedAt = time.Now()
}

// IsOverIterationLimit checks if the iteration limit has been exceeded.
func (c *Context) IsOverIterationLimit() bool {
	return c.CurrentIteration >= c.MaxIterations
}

// GetMessagesForModel returns messages formatted for the model.
// This includes the system prompt if set.
func (c *Context) GetMessagesForModel() []*schema.Message {
	messages := make([]*schema.Message, 0, len(c.History)+1)

	// Add system prompt if set
	if c.SystemPrompt != "" {
		messages = append(messages, &schema.Message{
			Role:    schema.System,
			Content: c.SystemPrompt,
		})
	}

	// Add history
	messages = append(messages, c.History...)

	return messages
}

// TrimHistory trims the history to a maximum number of messages.
func (c *Context) TrimHistory(maxLen int) {
	if len(c.History) <= maxLen {
		return
	}

	// Keep the most recent messages
	c.History = c.History[len(c.History)-maxLen:]
	c.UpdatedAt = time.Now()
}

// Clear clears the context history.
func (c *Context) Clear() {
	c.History = make([]*schema.Message, 0)
	c.CurrentIteration = 0
	c.UpdatedAt = time.Now()
}

// Clone creates a copy of the context.
func (c *Context) Clone() *Context {
	newCtx := &Context{
		ConversationID:   c.ConversationID,
		SystemPrompt:     c.SystemPrompt,
		History:          make([]*schema.Message, len(c.History)),
		Skills:           make([]string, len(c.Skills)),
		Tools:            make([]*schema.ToolInfo, len(c.Tools)),
		CurrentIteration: c.CurrentIteration,
		MaxIterations:    c.MaxIterations,
		CreatedAt:        c.CreatedAt,
		UpdatedAt:        time.Now(),
	}

	copy(newCtx.History, c.History)
	copy(newCtx.Skills, c.Skills)
	copy(newCtx.Tools, c.Tools)

	return newCtx
}

// State returns a snapshot of the current agent state.
func (c *Context) State() *RunnerState {
	state := NewRunnerState()
	state.Iteration = c.CurrentIteration

	if c.IsOverIterationLimit() {
		state.SetPhase(PhaseError)
		state.Error = "max iterations exceeded"
	}

	return state
}
