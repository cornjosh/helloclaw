// Package tool provides tools for the agent.
package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/cornjosh/helloclaw/pkg/errors"
)

// ShellConfig holds shell tool configuration.
type ShellConfig struct {
	// Timeout in seconds for command execution.
	Timeout int
	// RestrictToWorkspace limits command execution to workspace directory.
	RestrictToWorkspace bool
	// WorkDir is the default working directory.
	WorkDir string
	// BlockedPatterns are additional dangerous command patterns.
	BlockedPatterns []string
}

// DefaultShellConfig returns the default shell configuration.
func DefaultShellConfig() *ShellConfig {
	return &ShellConfig{
		Timeout:             30,
		RestrictToWorkspace: true,
		WorkDir:             ".",
	}
}

// ShellInput is the input for the shell tool.
type ShellInput struct {
	Command string `json:"command" jsonschema_description:"The shell command to execute"`
	WorkDir string `json:"work_dir,omitempty" jsonschema_description:"Working directory, defaults to workspace"`
	Timeout int    `json:"timeout,omitempty" jsonschema_description:"Timeout in seconds, default 30"`
}

// ShellOutput is the output from the shell tool.
type ShellOutput struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exit_code"`
	Duration int64  `json:"duration_ms"`
	Error    string `json:"error,omitempty"`
	Blocked  bool   `json:"blocked,omitempty"`
}

// dangerousPatterns are patterns that are always blocked.
var dangerousPatterns = []string{
	`rm\s+-rf\s+/`,
	`rm\s+-rf\s+~`,
	`rm\s+-fr\s+/`,
	`rm\s+-fr\s+~`,
	`mkfs`,
	`dd\s+if=`,
	`format\s+[a-z]:`,
	`diskpart`,
	`shutdown`,
	`reboot`,
	`poweroff`,
	`init\s+0`,
	`init\s+6`,
	`:(){ :|:& };:`, // fork bomb
	`>\s*/dev/sd`,
	`>\s*/dev/hd`,
	`chmod\s+-R\s+777\s+/`,
	`chown\s+-R\s+.*\s+/`,
}

// ShellTool is a tool for executing shell commands.
type ShellTool struct {
	config         *ShellConfig
	blockedRegexps []*regexp.Regexp
	sandboxWorkDir string
}

// NewShellTool creates a new shell tool.
func NewShellTool(cfg *ShellConfig) (tool.InvokableTool, error) {
	if cfg == nil {
		cfg = DefaultShellConfig()
	}

	// Compile blocked patterns
	blockedRegexps := make([]*regexp.Regexp, 0, len(dangerousPatterns)+len(cfg.BlockedPatterns))
	for _, pattern := range dangerousPatterns {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("failed to compile blocked pattern %q: %w", pattern, err)
		}
		blockedRegexps = append(blockedRegexps, re)
	}
	for _, pattern := range cfg.BlockedPatterns {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("failed to compile custom blocked pattern %q: %w", pattern, err)
		}
		blockedRegexps = append(blockedRegexps, re)
	}

	// Get absolute path for work directory
	workDir := cfg.WorkDir
	if workDir != "" {
		absPath, err := filepath.Abs(workDir)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve work directory: %w", err)
		}
		workDir = absPath
	}

	return &ShellTool{
		config:         cfg,
		blockedRegexps: blockedRegexps,
		sandboxWorkDir: workDir,
	}, nil
}

// Info returns the tool information.
func (t *ShellTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "exec",
		Desc: "Execute a shell command and return the output. Use this tool to run system commands.",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"command": {
				Type:     schema.String,
				Desc:     "The shell command to execute",
				Required: true,
			},
			"work_dir": {
				Type: schema.String,
				Desc: "Working directory, defaults to workspace",
			},
			"timeout": {
				Type: schema.Integer,
				Desc: "Timeout in seconds, default 30",
			},
		}),
	}, nil
}

// InvokableRun executes the shell command.
func (t *ShellTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	var input ShellInput
	if err := json.Unmarshal([]byte(argumentsInJSON), &input); err != nil {
		return "", fmt.Errorf("failed to parse arguments: %w", err)
	}

	output := t.execute(ctx, &input)
	result, err := json.Marshal(output)
	if err != nil {
		return "", fmt.Errorf("failed to encode output: %w", err)
	}
	return string(result), nil
}

// execute runs the shell command.
func (t *ShellTool) execute(ctx context.Context, input *ShellInput) *ShellOutput {
	output := &ShellOutput{}

	// Validate command
	if strings.TrimSpace(input.Command) == "" {
		output.Error = errors.ErrEmptyCommand.Error()
		output.Blocked = true
		return output
	}

	// Check for dangerous patterns
	for _, re := range t.blockedRegexps {
		if re.MatchString(input.Command) {
			output.Error = errors.NewShellBlockedError(input.Command, "dangerous command pattern detected").Error()
			output.Blocked = true
			return output
		}
	}

	// Check for explicit dangerous commands
	if t.isDangerousCommand(input.Command) {
		output.Error = errors.NewShellBlockedError(input.Command, "dangerous command blocked").Error()
		output.Blocked = true
		return output
	}

	// Determine work directory
	workDir := input.WorkDir
	if workDir == "" {
		workDir = t.config.WorkDir
	}

	// Check workspace restriction
	if t.config.RestrictToWorkspace && t.sandboxWorkDir != "" {
		absWorkDir, err := filepath.Abs(workDir)
		if err != nil {
			output.Error = fmt.Sprintf("failed to resolve work directory: %v", err)
			return output
		}

		// Check if work directory is within sandbox
		if !isSubDir(absWorkDir, t.sandboxWorkDir) {
			output.Error = errors.ErrWorkDirRestricted.Error()
			output.Blocked = true
			return output
		}
	}

	// Determine timeout
	timeout := input.Timeout
	if timeout <= 0 {
		timeout = t.config.Timeout
	}

	// Execute command
	startTime := time.Now()
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "sh", "-c", input.Command)
	cmd.Dir = workDir

	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output.Duration = time.Since(startTime).Milliseconds()
	output.Stdout = stdout.String()
	output.Stderr = stderr.String()

	if ctx.Err() == context.DeadlineExceeded {
		output.Error = errors.ErrCommandTimeout.Error()
		return output
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			output.ExitCode = exitErr.ExitCode()
		}
		output.Error = err.Error()
	}

	return output
}

// isDangerousCommand checks if the command is explicitly dangerous.
func (t *ShellTool) isDangerousCommand(cmd string) bool {
	// Check for rm -rf / style commands
	lowerCmd := strings.ToLower(cmd)
	dangerousPrefixes := []string{
		"rm -rf /",
		"rm -rf /*",
		"rm -fr /",
		"rm -fr /*",
		"rm -rf ~",
		"rm -rf ~/",
	}

	for _, prefix := range dangerousPrefixes {
		if strings.HasPrefix(lowerCmd, prefix) {
			return true
		}
	}

	return false
}

// isSubDir checks if sub is a subdirectory of parent.
func isSubDir(sub, parent string) bool {
	rel, err := filepath.Rel(parent, sub)
	if err != nil {
		return false
	}
	return !strings.HasPrefix(rel, "..") && rel != "."
}

// compile-time check
var _ tool.InvokableTool = (*ShellTool)(nil)
