# Internal API Contracts: ReAct Agent Loop Personal Assistant

**Feature**: 001-react-agent-tool  
**Date**: 2026-03-12

## Overview

本文档定义了系统内部模块间的 Go 接口契约。这些接口确保模块间的松耦合，便于测试和扩展。

---

## 1. Channel 接口

### 1.1 Channel (消息渠道)

**路径**: `internal/channel/base.go`

```go
package channel

import "context"

// Channel 定义消息渠道的接口
// 实现: CLI, HTTP, WebSocket 等
type Channel interface {
    // Name 返回 channel 的唯一标识
    Name() string
    
    // Start 启动 channel，开始监听消息
    Start(ctx context.Context) error
    
    // Stop 停止 channel
    Stop(ctx context.Context) error
    
    // SetHandler 设置消息处理回调
    // 当 channel 收到消息时，调用 handler 进行处理
    SetHandler(handler MessageHandler)
}

// MessageHandler 处理来自 channel 的消息
type MessageHandler func(ctx context.Context, msg *Message) (*Message, error)

// Message 是 channel 层的消息格式
type Message struct {
    ID        string
    Content   string
    ChannelID string
    Metadata  map[string]any // channel 特定的元数据
}
```

### 1.2 Channel Registry

```go
// Registry 管理 channel 的注册和查找
type Registry interface {
    Register(channel Channel) error
    Unregister(name string) error
    Get(name string) (Channel, bool)
    List() []Channel
    StartAll(ctx context.Context) error
    StopAll(ctx context.Context) error
}
```

---

## 2. Gateway 接口

### 2.1 Gateway (消息网关)

**路径**: `internal/gateway/gateway.go`

```go
package gateway

import (
    "context"
    "github.com/cloudwego/eino/schema"
)

// Gateway 接收来自 channel 的消息，路由到 agent runner
type Gateway interface {
    // Submit 提交消息到处理队列
    // 返回响应通道，调用者可从中获取处理结果
    Submit(ctx context.Context, req *Request) (<-chan *Response, error)
    
    // Start 启动 gateway 的消息处理循环
    Start(ctx context.Context) error
    
    // Stop 停止 gateway
    Stop(ctx context.Context) error
    
    // SetAgentRunner 设置消息处理器
    SetAgentRunner(runner AgentRunner)
}

// Request 是 gateway 接收的请求
type Request struct {
    ID        string
    ChannelID string
    Message   *schema.Message
}

// Response 是 gateway 返回的响应
type Response struct {
    ID      string
    Message *schema.Message
    Error   error
}
```

### 2.2 AgentRunner (Agent 运行器)

```go
// AgentRunner 定义 agent 运行器的接口
// Gateway 依赖此接口，不直接依赖具体实现
type AgentRunner interface {
    // Process 处理消息并返回响应
    Process(ctx context.Context, msg *schema.Message) (*schema.Message, error)
    
    // Reset 重置 agent 状态（开始新对话）
    Reset(ctx context.Context) error
}
```

---

## 3. Agent Runner 接口

### 3.1 AgentRunner 实现

**路径**: `internal/agent/runner.go`

```go
package agent

import (
    "context"
    "github.com/cloudwego/eino/schema"
    "github.com/cloudwego/eino/adk"
)

// RunnerConfig agent 运行器配置
type RunnerConfig struct {
    Model         ChatModel
    Tools         []tool.BaseTool
    Memory        MemoryManager
    MaxIterations int
    SystemPrompt  string
}

// Runner 封装 Eino 的 ChatModelAgent
type Runner struct {
    agent    *adk.ChatModelAgent
    runner   *adk.Runner
    memory   MemoryManager
    config   *RunnerConfig
}

// NewRunner 创建 agent runner
func NewRunner(ctx context.Context, cfg *RunnerConfig) (*Runner, error)

// Process 实现 AgentRunner 接口
func (r *Runner) Process(ctx context.Context, msg *schema.Message) (*schema.Message, error)

// Reset 重置对话状态
func (r *Runner) Reset(ctx context.Context) error
```

### 3.2 MemoryManager (记忆管理器)

**路径**: `internal/memory/manager.go`

```go
package memory

import (
    "context"
    "github.com/cloudwego/eino/schema"
)

// MemoryManager 管理对话历史和长期记忆
type MemoryManager interface {
    // Conversation 操作
    
    // GetOrCreateConversation 获取或创建对话
    GetOrCreateConversation(id string) (*Conversation, error)
    
    // AppendMessage 追加消息到当前对话
    AppendMessage(convID string, msg *schema.Message) error
    
    // GetRecentMessages 获取最近的 N 条消息（用于上下文窗口）
    GetRecentMessages(convID string, limit int) ([]*schema.Message, error)
    
    // ClearConversation 清空对话历史
    ClearConversation(convID string) error
    
    // Agent 指令
    
    // GetSystemPrompt 获取系统提示（从 AGENTS.md）
    GetSystemPrompt() (string, error)
    
    // GetIdentity 获取身份定义（从 IDENTITY.md）
    GetIdentity() (string, error)
    
    // GetLongTermMemory 获取长期记忆（从 MEMORY.md）
    GetLongTermMemory() (string, error)
    
    // UpdateLongTermMemory 更新长期记忆
    UpdateLongTermMemory(content string) error
}
```

---

## 4. Tool 接口

### 4.1 Shell Tool

**路径**: `internal/tool/shell.go`

```go
package tool

import (
    "context"
    "github.com/cloudwego/eino/components/tool"
)

// ShellConfig shell 工具配置
type ShellConfig struct {
    // Timeout 命令执行超时（秒）
    Timeout int
    
    // RestrictToWorkspace 是否限制在工作目录内
    RestrictToWorkspace bool
    
    // WorkDir 默认工作目录
    WorkDir string
    
    // BlockedPatterns 额外的危险命令模式
    BlockedPatterns []string
}

// NewShellTool 创建 shell 执行工具
func NewShellTool(cfg *ShellConfig) (tool.InvokableTool, error)

// ShellInput shell 工具输入参数
type ShellInput struct {
    Command string `json:"command" jsonschema_description:"The shell command to execute"`
    WorkDir string `json:"work_dir,omitempty" jsonschema_description:"Working directory, defaults to workspace"`
    Timeout int    `json:"timeout,omitempty" jsonschema_description:"Timeout in seconds, default 30"`
}

// ShellOutput shell 工具输出
type ShellOutput struct {
    Stdout   string `json:"stdout"`
    Stderr   string `json:"stderr"`
    ExitCode int    `json:"exit_code"`
    Duration int64  `json:"duration_ms"`
    Error    string `json:"error,omitempty"`
    Blocked  bool   `json:"blocked,omitempty"`
}
```

---

## 5. Config 接口

### 5.1 Config Manager

**路径**: `internal/config/config.go`

```go
package config

import "context"

// Manager 配置管理器
type Manager interface {
    // Load 加载配置文件
    Load(path string) error
    
    // Get 获取完整配置
    Get() *Config
    
    // Save 保存配置
    Save() error
    
    // GetModelConfig 获取模型配置
    GetModelConfig() *ModelConfig
    
    // GetAgentConfig 获取 agent 配置
    GetAgentConfig() *AgentConfig
    
    // GetShellConfig 获取 shell 配置
    GetShellConfig() *ShellConfig
}

// Config 完整配置结构
type Config struct {
    Agent    AgentConfig              `json:"agent"`
    Model    ModelConfig              `json:"model"`
    Shell    ShellConfig              `json:"shell"`
    Gateway  GatewayConfig            `json:"gateway"`
    Channels map[string]ChannelConfig `json:"channels"`
}

// AgentConfig agent 配置
type AgentConfig struct {
    ModelName     string `json:"model_name"`
    MaxIterations int    `json:"max_iterations"`
    Workspace     string `json:"workspace"`
}

// ModelConfig 模型配置
type ModelConfig struct {
    Provider    string  `json:"provider"`
    APIKey      string  `json:"api_key"`
    BaseURL     string  `json:"base_url,omitempty"`
    Temperature float32 `json:"temperature,omitempty"`
    MaxTokens   int     `json:"max_tokens,omitempty"`
}

// ShellConfig shell 配置
type ShellConfig struct {
    Timeout             int  `json:"timeout"`
    RestrictToWorkspace bool `json:"restrict_to_workspace"`
    Sandbox             bool `json:"sandbox"`
}

// GatewayConfig gateway 配置
type GatewayConfig struct {
    Enabled   bool `json:"enabled"`
    Port      int  `json:"port"`
    QueueSize int  `json:"queue_size"`
}

// ChannelConfig channel 通用配置
type ChannelConfig struct {
    Enabled bool `json:"enabled"`
}
```

---

## 6. Error Types

**路径**: `pkg/errors/errors.go`

```go
package errors

import "errors"

var (
    // Channel errors
    ErrChannelNotFound     = errors.New("channel not found")
    ErrChannelAlreadyExist = errors.New("channel already exists")
    ErrChannelStartFailed  = errors.New("failed to start channel")
    
    // Gateway errors
    ErrQueueFull      = errors.New("message queue is full")
    ErrGatewayStopped = errors.New("gateway is stopped")
    
    // Agent errors
    ErrMaxIterationsExceeded = errors.New("max iterations exceeded")
    ErrModelNotConfigured    = errors.New("model not configured")
    
    // Shell errors
    ErrCommandBlocked    = errors.New("command blocked by security policy")
    ErrCommandTimeout    = errors.New("command execution timeout")
    ErrWorkDirRestricted = errors.New("working directory restricted")
    
    // Memory errors
    ErrConversationNotFound = errors.New("conversation not found")
    ErrMemoryFileNotFound   = errors.New("memory file not found")
)

// ShellBlockedError 包含被阻止命令的详细信息
type ShellBlockedError struct {
    Command string
    Reason  string
}

func (e *ShellBlockedError) Error() string {
    return "command blocked: " + e.Reason
}
```

---

## 7. Interface Dependencies Graph

```
┌───────────────────────────────────────────────────────────────┐
│                        CLI / Main                             │
└───────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌───────────────────────────────────────────────────────────────┐
│                       Channel (CLI)                           │
│  implements: channel.Channel                                  │
└───────────────────────────────────────────────────────────────┘
                              │
                              │ MessageHandler
                              ▼
┌───────────────────────────────────────────────────────────────┐
│                         Gateway                               │
│  implements: gateway.Gateway                                  │
│  depends on: gateway.AgentRunner                              │
└───────────────────────────────────────────────────────────────┘
                              │
                              │ AgentRunner
                              ▼
┌───────────────────────────────────────────────────────────────┐
│                       Agent Runner                            │
│  implements: gateway.AgentRunner                              │
│  depends on: memory.MemoryManager, tool.InvokableTool         │
└───────────────────────────────────────────────────────────────┘
          │                                       │
          │ MemoryManager                         │ InvokableTool
          ▼                                       ▼
┌─────────────────────────┐         ┌─────────────────────────┐
│    Memory Manager       │         │      Shell Tool         │
│ implements:             │         │ implements:             │
│ memory.MemoryManager    │         │ tool.InvokableTool      │
└─────────────────────────┘         └─────────────────────────┘
```

---

## 8. Testing Interfaces

每个接口都设计为可通过 mock 进行测试：

```go
// MockChannel 用于测试
type MockChannel struct {
    NameFunc    func() string
    StartFunc   func(ctx context.Context) error
    StopFunc    func(ctx context.Context) error
    SetHandlerFunc func(handler MessageHandler)
}

func (m *MockChannel) Name() string { return m.NameFunc() }
func (m *MockChannel) Start(ctx context.Context) error { return m.StartFunc(ctx) }
func (m *MockChannel) Stop(ctx context.Context) error { return m.StopFunc(ctx) }
func (m *MockChannel) SetHandler(handler MessageHandler) { m.SetHandlerFunc(handler) }

// MockMemoryManager 用于测试
type MockMemoryManager struct {
    GetOrCreateConversationFunc func(id string) (*Conversation, error)
    AppendMessageFunc           func(convID string, msg *schema.Message) error
    GetRecentMessagesFunc       func(convID string, limit int) ([]*schema.Message, error)
    GetSystemPromptFunc         func() (string, error)
}

// MockAgentRunner 用于测试 gateway
type MockAgentRunner struct {
    ProcessFunc func(ctx context.Context, msg *schema.Message) (*schema.Message, error)
    ResetFunc   func(ctx context.Context) error
}
```
