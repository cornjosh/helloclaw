# Data Model: ReAct Agent Loop Personal Assistant

**Feature**: 001-react-agent-tool  
**Date**: 2026-03-12

## Entity Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                         External Layer                          │
├─────────────────────────────────────────────────────────────────┤
│  User ─────► Channel ─────► Gateway ─────► AgentRunner          │
│                    │             │              │               │
│                    ▼             ▼              ▼               │
│               Message      QueuedMessage   Context              │
└─────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────┐
│                         Core Layer                              │
├─────────────────────────────────────────────────────────────────┤
│            AgentRunner ─────► ShellTool ─────► ToolResult       │
│                  │                                              │
│                  ▼                                              │
│            MemoryManager                                        │
│                  │                                              │
│         ┌───────┼───────┐                                      │
│         ▼       ▼       ▼                                       │
│   Conversation  MDFile  AgentInstructions                       │
└─────────────────────────────────────────────────────────────────┘
```

## Core Entities

### 1. Message

用户发送或系统生成的消息，是系统中最基本的数据单元。

**定义**:
```go
// Message 封装 Eino 的 schema.Message，添加 channel 元数据
type Message struct {
    // 核心 Eino 消息
    *schema.Message
    
    // 元数据
    ID        string    `json:"id"`         // 消息唯一标识
    ChannelID string    `json:"channel_id"` // 来源 channel
    Timestamp time.Time `json:"timestamp"`  // 接收/生成时间
}
```

**字段说明**:
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| ID | string | 是 | UUID 格式的唯一标识 |
| ChannelID | string | 是 | 消息来源的 channel 标识 |
| Timestamp | time.Time | 是 | 消息创建时间 |
| schema.Message | embedded | 是 | Eino 消息，包含 Role、Content、ToolCalls 等 |

**验证规则**:
- ID 不能为空，格式为 UUID
- ChannelID 必须是已注册的 channel 名称
- schema.Message.Role 必须是有效的 RoleType

---

### 2. Conversation

对话会话，管理一次完整对话的所有消息。

**定义**:
```go
type Conversation struct {
    ID            string             `json:"id"`
    Messages      []*Message         `json:"messages"`
    CreatedAt     time.Time          `json:"created_at"`
    UpdatedAt     time.Time          `json:"updated_at"`
    
    // 内部字段
    filePath      string             // JSONL 文件路径
    maxWindowSize int                // 最大窗口大小
}
```

**字段说明**:
| 字段 | 类型 | 说明 |
|------|------|------|
| ID | string | 会话唯一标识 |
| Messages | []*Message | 消息列表，按时间顺序 |
| CreatedAt | time.Time | 会话创建时间 |
| UpdatedAt | time.Time | 最后更新时间 |

**状态转换**:
```
[New] ──Append()──► [Active] ──Clear()──► [Cleared]
                            │
                            └──Trim()──► [Trimmed]
```

**方法**:
| 方法 | 说明 |
|------|------|
| `Append(msg *Message)` | 追加消息，自动保存到 JSONL |
| `GetMessages() []*Message` | 获取窗口内的消息（受 maxWindowSize 限制） |
| `GetFullMessages() []*Message` | 获取所有历史消息 |
| `Trim(maxLen int)` | 截断消息列表，保留最新 N 条 |
| `Save() error` | 保存所有消息到文件 |

---

### 3. Context

Agent 的运行时上下文，包含对话历史、系统提示等。

**定义**:
```go
type Context struct {
    ConversationID string           `json:"conversation_id"`
    SystemPrompt   string           `json:"system_prompt"`
    History        []*schema.Message `json:"history"`
    
    // 动态注入
    Skills         []string         `json:"skills,omitempty"`   // 技能描述
    Tools          []*schema.ToolInfo `json:"tools,omitempty"`   // 工具定义
    
    // 运行时状态
    CurrentIteration int            `json:"current_iteration"`
    MaxIterations    int            `json:"max_iterations"`
}
```

**字段说明**:
| 字段 | 类型 | 说明 |
|------|------|------|
| ConversationID | string | 关联的会话 ID |
| SystemPrompt | string | 从 AGENTS.md 加载的系统提示 |
| History | []*schema.Message | Eino 格式的对话历史 |
| Skills | []string | 可选的技能描述列表 |
| Tools | []*schema.ToolInfo | 可用工具的定义 |
| CurrentIteration | int | 当前 ReAct 迭代次数 |
| MaxIterations | int | 最大迭代限制 |

---

### 4. ToolResult (ShellToolOutput)

Shell 工具执行的结果。

**定义**:
```go
type ShellToolInput struct {
    Command string `json:"command" jsonschema_description:"The shell command to execute"`
    WorkDir string `json:"work_dir,omitempty" jsonschema_description:"Working directory, defaults to workspace"`
    Timeout int    `json:"timeout,omitempty" jsonschema_description:"Timeout in seconds, default 30"`
}

type ShellToolOutput struct {
    Stdout   string `json:"stdout"`
    Stderr   string `json:"stderr"`
    ExitCode int    `json:"exit_code"`
    Duration int64  `json:"duration_ms"`
    Error    string `json:"error,omitempty"`
    Blocked  bool   `json:"blocked,omitempty"` // 是否被安全策略阻止
}
```

**字段说明**:
| 字段 | 类型 | 说明 |
|------|------|------|
| Stdout | string | 标准输出内容 |
| Stderr | string | 标准错误内容 |
| ExitCode | int | 命令退出码（0 表示成功） |
| Duration | int64 | 执行耗时（毫秒） |
| Error | string | 执行错误信息（如有） |
| Blocked | bool | 是否被安全策略阻止 |

---

### 5. AgentState

Agent 的运行状态，用于跟踪 ReAct 循环。

**定义**:
```go
type AgentState struct {
    Phase           AgentPhase `json:"phase"`
    CurrentThought  string     `json:"current_thought,omitempty"`
    CurrentAction   string     `json:"current_action,omitempty"`
    LastObservation string     `json:"last_observation,omitempty"`
    Iteration       int        `json:"iteration"`
    FinalAnswer     string     `json:"final_answer,omitempty"`
    Error           string     `json:"error,omitempty"`
}

type AgentPhase string

const (
    PhaseThinking    AgentPhase = "thinking"
    PhaseActing      AgentPhase = "acting"
    PhaseObserving   AgentPhase = "observing"
    PhaseResponding  AgentPhase = "responding"
    PhaseError       AgentPhase = "error"
)
```

---

### 6. MemoryFile

Markdown 记忆文件的抽象。

**定义**:
```go
type MemoryFile struct {
    Name     string    `json:"name"`     // 文件名（不含扩展名）
    Path     string    `json:"path"`     // 完整路径
    Content  string    `json:"content"`  // 文件内容
    ModTime  time.Time `json:"mod_time"` // 最后修改时间
}

// 预定义的记忆文件
const (
    MemoryFileAgents    = "AGENTS"
    MemoryFileIdentity  = "IDENTITY"
    MemoryFileSoul      = "SOUL"
    MemoryFileUser      = "USER"
    MemoryFileMemory    = "MEMORY"
)
```

---

## Gateway Entities

### 7. QueuedMessage

Gateway 消息队列中的消息包装。

**定义**:
```go
type QueuedMessage struct {
    ID        string           `json:"id"`
    ChannelID string           `json:"channel_id"`
    Message   *Message         `json:"message"`
    Response  chan *Message    `json:"-"`        // 响应通道
    EnqueuedAt time.Time       `json:"enqueued_at"`
    Priority  int              `json:"priority"`  // 预留优先级字段
}
```

---

## Configuration Entities

### 8. Config

系统配置结构。

**定义**:
```go
type Config struct {
    Agent   AgentConfig   `json:"agent"`
    Model   ModelConfig   `json:"model"`
    Shell   ShellConfig   `json:"shell"`
    Gateway GatewayConfig `json:"gateway"`
    Channels map[string]json.RawMessage `json:"channels"`
}

type AgentConfig struct {
    ModelName     string `json:"model_name"`
    MaxIterations int    `json:"max_iterations"`
    Workspace     string `json:"workspace"`
}

type ModelConfig struct {
    Provider    string  `json:"provider"`
    APIKey      string  `json:"api_key"`
    BaseURL     string  `json:"base_url,omitempty"`
    Temperature float32 `json:"temperature,omitempty"`
    MaxTokens   int     `json:"max_tokens,omitempty"`
}

type ShellConfig struct {
    Timeout             int  `json:"timeout"`
    RestrictToWorkspace bool `json:"restrict_to_workspace"`
    Sandbox             bool `json:"sandbox"`
}

type GatewayConfig struct {
    Enabled   bool `json:"enabled"`
    Port      int  `json:"port"`
    QueueSize int  `json:"queue_size"`
}
```

---

## Entity Relationships

```
User
  │
  ▼
Channel ────────────────────────────────┐
  │ produces                              │
  ▼                                       │
Message ◄───────────────────────────────┤
  │ belongs to                            │
  ▼                                       │
Conversation ◄───────────────────────────┤
  │ contains                              │
  ▼                                       │
Context ◄────────────────────────────────┤
  │ used by                               │
  ▼                                       │
AgentRunner ─────────────────────────────┤
  │ invokes                               │
  ▼                                       │
ShellTool ──produces──► ToolResult        │
  │                                       │
  │ reads                                 │
  ▼                                       │
MemoryManager ───manages──► MemoryFile ───┘
```

## File Storage Layout

```
~/.helloclaw/
├── config.json              # 主配置文件
└── workspace/
    ├── sessions/
    │   └── {conversation-id}.jsonl   # 对话历史
    ├── memory/
    │   └── MEMORY.md                 # 长期记忆
    ├── AGENTS.md                     # Agent 指令
    ├── IDENTITY.md                   # 身份定义
    ├── USER.md                       # 用户偏好
    └── SOUL.md                       # 性格设定
```

## Validation Rules Summary

| Entity | 关键验证规则 |
|--------|-------------|
| Message | ID 非空、ChannelID 有效、Role 有效 |
| Conversation | ID 非空、Messages 有序 |
| ShellToolInput | Command 非空、不匹配危险模式 |
| ShellToolOutput | ExitCode 有效、Duration >= 0 |
| Config | Workspace 路径存在、APIKey 非空 |
