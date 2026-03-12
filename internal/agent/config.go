// Package agent provides the agent runner implementation.
package agent

import "time"

// Config holds the agent configuration.
type Config struct {
	// ModelName is the name of the model to use.
	ModelName string `json:"model_name"`

	// MaxIterations is the maximum number of ReAct iterations.
	MaxIterations int `json:"max_iterations"`

	// Workspace is the working directory for the agent.
	Workspace string `json:"workspace"`

	// ConversationID is the ID of the current conversation.
	ConversationID string `json:"conversation_id"`

	// MaxContextWindow is the maximum number of messages to keep in context.
	MaxContextWindow int `json:"max_context_window"`

	// SystemPrompt is the system prompt for the agent.
	SystemPrompt string `json:"system_prompt"`

	// Temperature is the temperature for the model.
	Temperature float32 `json:"temperature"`

	// ModelProvider is the provider for the model (openai, anthropic, etc.).
	ModelProvider string `json:"model_provider"`

	// APIKey is the API key for the model provider.
	APIKey string `json:"api_key"`

	// BaseURL is the base URL for the model API (optional).
	BaseURL string `json:"base_url"`
}

// DefaultConfig returns the default agent configuration.
func DefaultConfig() *Config {
	return &Config{
		ModelName:        "gpt-4o",
		MaxIterations:    20,
		MaxContextWindow: 50,
		Temperature:      0.7,
		ModelProvider:    "openai",
	}
}

// RunnerState represents the state of the agent runner.
type RunnerState struct {
	// Phase is the current phase of the ReAct loop.
	Phase Phase `json:"phase"`

	// CurrentThought is the current thought being processed.
	CurrentThought string `json:"current_thought,omitempty"`

	// CurrentAction is the current action being executed.
	CurrentAction string `json:"current_action,omitempty"`

	// LastObservation is the last observation from tool execution.
	LastObservation string `json:"last_observation,omitempty"`

	// Iteration is the current iteration count.
	Iteration int `json:"iteration"`

	// FinalAnswer is the final answer from the agent.
	FinalAnswer string `json:"final_answer,omitempty"`

	// Error is any error that occurred.
	Error string `json:"error,omitempty"`

	// StartTime is when the current query started.
	StartTime time.Time `json:"start_time"`

	// EndTime is when the current query ended.
	EndTime time.Time `json:"end_time,omitempty"`
}

// Phase represents the phase of the ReAct loop.
type Phase string

const (
	// PhaseThinking is the phase where the agent is thinking.
	PhaseThinking Phase = "thinking"
	// PhaseActing is the phase where the agent is executing a tool.
	PhaseActing Phase = "acting"
	// PhaseObserving is the phase where the agent is observing the result.
	PhaseObserving Phase = "observing"
	// PhaseResponding is the phase where the agent is responding to the user.
	PhaseResponding Phase = "responding"
	// PhaseError is the phase where an error has occurred.
	PhaseError Phase = "error"
	// PhaseIdle is the phase where the agent is idle.
	PhaseIdle Phase = "idle"
)

// NewRunnerState creates a new runner state.
func NewRunnerState() *RunnerState {
	return &RunnerState{
		Phase:     PhaseIdle,
		Iteration: 0,
		StartTime: time.Now(),
	}
}

// SetPhase sets the current phase.
func (s *RunnerState) SetPhase(phase Phase) {
	s.Phase = phase
}

// SetError sets an error.
func (s *RunnerState) SetError(err string) {
	s.Phase = PhaseError
	s.Error = err
	s.EndTime = time.Now()
}

// Complete marks the state as complete with a final answer.
func (s *RunnerState) Complete(answer string) {
	s.Phase = PhaseResponding
	s.FinalAnswer = answer
	s.EndTime = time.Now()
}

// IncrementIteration increments the iteration count.
func (s *RunnerState) IncrementIteration() {
	s.Iteration++
}

// Duration returns the duration of the current query.
func (s *RunnerState) Duration() time.Duration {
	if s.EndTime.IsZero() {
		return time.Since(s.StartTime)
	}
	return s.EndTime.Sub(s.StartTime)
}
