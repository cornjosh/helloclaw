# Research: ReAct Agent Loop Personal Assistant

**Feature**: 001-react-agent-tool  
**Date**: 2026-03-12  
**Status**: Complete

## 1. Eino 框架核心概念研究

### 1.1 Agent 实现模式

**Decision**: 使用 `adk.ChatModelAgent` 作为核心 Agent 实现

**Rationale**: 
- `ChatModelAgent` 内置 ReAct 循环实现，自动处理 Thought-Action-Observation 流程
- 支持工具绑定和自动工具调用决策
- 提供 `adk.Runner` 进行运行时管理
- 源码位于 `eino/adk/react.go`，实现了完整的图结构

**Alternatives Considered**:
| 方案 | 优点 | 缺点 | 结论 |
|------|------|------|------|
| `compose.Chain` | 更底层控制 | 需手动实现 ReAct 循环 | ❌ 重复造轮子 |
| `adk.DeepAgent` | 支持多 Agent 协调 | 过于复杂，不符合单主 Agent 需求 | ❌ 过度设计 |
| `adk.ChatModelAgent` | 内置 ReAct、简洁 | 足够灵活可扩展 | ✅ 采用 |

**Implementation Pattern**:
```go
// 创建 ChatModel
chatModel, _ := openai.NewChatModel(ctx, &openai.ChatModelConfig{
    Model:  "gpt-4o",
    APIKey: os.Getenv("OPENAI_API_KEY"),
})

// 创建 Agent
agent, _ := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
    Model: chatModel,
    ToolsConfig: adk.ToolsConfig{
        ToolsNodeConfig: compose.ToolsNodeConfig{
            Tools: []tool.BaseTool{shellTool},
        },
    },
    MaxIterations: 20,
})

// 运行
runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent})
iter := runner.Query(ctx, userMessage)
```

---

### 1.2 Tool 定义方式

**Decision**: 使用 `utils.InferTool` 或 `utils.NewTool` 创建 Shell 工具

**Rationale**:
- `InferTool` 从 Go 结构体自动推断 JSON Schema，简化工具定义
- `NewTool` 提供更灵活的 Schema 定义
- Eino 框架自动处理 JSON 编解码

**Shell 工具参数结构**:
```go
type ShellToolInput struct {
    Command string `json:"command" jsonschema_description:"The shell command to execute"`
    Timeout int    `json:"timeout,omitempty" jsonschema_description:"Timeout in seconds, default 30"`
}

type ShellToolOutput struct {
    Stdout   string `json:"stdout"`
    Stderr   string `json:"stderr"`
    ExitCode int    `json:"exit_code"`
    Error    string `json:"error,omitempty"`
}

// 使用 InferTool 创建
shellTool, _ := utils.InferTool("exec", 
    "Execute a shell command and return the output",
    ExecuteShell)
```

**Alternatives Considered**:
| 方案 | 优点 | 缺点 | 结论 |
|------|------|------|------|
| 实现 `InvokableTool` 接口 | 完全控制 | 需手动处理 JSON | ❌ 过于繁琐 |
| `utils.InferTool` | 自动 Schema | 需定义结构体 | ✅ 采用 |
| `utils.NewTool` | 灵活 Schema | 需手动定义 Schema | ✅ 备选 |

---

### 1.3 Schema 消息结构

**Decision**: 使用 `schema.Message` 作为统一消息格式

**Rationale**:
- Eino 的核心消息类型，支持多模态内容
- 包含 Role、Content、ToolCalls 等完整字段
- Channel 层只需将外部消息转换为此格式

**Key Types**:
```go
// 消息角色
type RoleType string
const (
    Assistant RoleType = "assistant"
    User      RoleType = "user"
    System    RoleType = "system"
    Tool      RoleType = "tool"
)

// 核心消息结构
type Message struct {
    Role    RoleType   `json:"role"`
    Content string     `json:"content"`
    ToolCalls []ToolCall `json:"tool_calls,omitempty"`
    ToolCallID string  `json:"tool_call_id,omitempty"`  // for Tool messages
    // ... 其他字段
}
```

---

## 2. 记忆管理研究

### 2.1 Markdown 记忆文件设计

**Decision**: 采用 picoclaw 风格的 Markdown 文件进行记忆管理

**Rationale**:
- 人类可读，便于调试和手动编辑
- 无需数据库依赖，符合轻量级目标
- 参考 picoclaw 的 workspace 目录结构

**文件结构**:
```
workspace/
├── AGENTS.md      # Agent 行为指导
├── IDENTITY.md    # 身份定义（名称、描述、版本）
├── SOUL.md        # 性格设定
├── USER.md        # 用户偏好
└── memory/
    └── MEMORY.md  # 长期记忆
```

**文件内容示例**:

`IDENTITY.md`:
```markdown
# Identity

## Name
HelloClaw 🦀

## Description
Ultra-lightweight personal AI assistant built with Eino framework.

## Version
0.1.0

## Purpose
- Execute shell commands safely
- Manage conversation context
- Provide intelligent assistance
```

`AGENTS.md`:
```markdown
# Agent Instructions

You are HelloClaw, a helpful AI assistant.

## Guidelines
- Always explain what you're doing before executing commands
- Ask for clarification when request is ambiguous
- Use the exec tool to execute shell commands
- Report command results clearly
```

---

### 2.2 对话历史存储

**Decision**: 使用 JSONL 格式存储对话历史，参考 eino-examples 的 SimpleMemory 实现

**Rationale**:
- JSONL 支持增量追加，无需重写整个文件
- 每行一条消息，便于解析和压缩
- Eino 的 `schema.Message` 直接 JSON 序列化

**Implementation Pattern** (参考 `eino-examples/quickstart/eino_assistant/pkg/mem/simple.go`):
```go
type Conversation struct {
    ID            string
    Messages      []*schema.Message
    filePath      string
    maxWindowSize int  // 上下文窗口大小限制
}

// 追加消息
func (c *Conversation) Append(msg *schema.Message) {
    c.Messages = append(c.Messages, msg)
    c.save(msg)  // 增量保存
}

// 保存到 JSONL
func (c *Conversation) save(msg *schema.Message) {
    data, _ := json.Marshal(msg)
    f, _ := os.OpenFile(c.filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    defer f.Close()
    f.Write(data)
    f.WriteString("\n")
}
```

---

## 3. 安全机制研究

### 3.1 Shell 命令安全

**Decision**: 实现多层安全防护

**Rationale**:
- 参考 picoclaw 的 `restrict_to_workspace` 机制
- 阻止危险命令模式
- 可配置的沙箱模式

**安全策略**:

| 层级 | 检查内容 | 行为 |
|------|----------|------|
| 危险命令模式 | `rm -rf`, `mkfs`, `dd if=`, `format` | 直接拒绝 |
| 路径限制 | 沙箱模式时检查路径 | 拒绝访问工作区外 |
| 超时控制 | 命令执行时间 | 超时终止 |
| 权限检查 | 文件读写权限 | 返回错误信息 |

**危险命令列表**:
```go
var dangerousPatterns = []string{
    "rm -rf",
    "rm -fr",
    "del /f",
    "rmdir /s",
    "format",
    "mkfs",
    "diskpart",
    "dd if=",
    "shutdown",
    "reboot",
    "poweroff",
    ":(){ :|:& };:",  // fork bomb
}
```

---

## 4. 架构模块设计

### 4.1 Channel 模块

**Decision**: 定义统一的 Channel 接口，CLI 作为首个实现

**Interface**:
```go
// Channel 接收用户消息并返回响应
type Channel interface {
    // Name 返回 channel 标识
    Name() string
    
    // Start 启动 channel
    Start(ctx context.Context) error
    
    // Stop 停止 channel
    Stop(ctx context.Context) error
    
    // SetHandler 设置消息处理器
    SetHandler(handler MessageHandler)
}

// MessageHandler 处理来自 channel 的消息
type MessageHandler func(ctx context.Context, msg *Message) (*Message, error)
```

---

### 4.2 Gateway 模块

**Decision**: 简化的消息队列，顺序处理

**Rationale**:
- 单用户场景，无需复杂的并发控制
- 简单的 FIFO 队列足够

**Implementation**:
```go
type Gateway struct {
    channels  map[string]Channel
    agent     *AgentRunner
    queue     chan *QueuedMessage
    queueSize int
}

type QueuedMessage struct {
    ChannelID string
    Message   *Message
    Response  chan *Message
}
```

---

### 4.3 Agent Runner 模块

**Decision**: 封装 Eino 的 ChatModelAgent，添加记忆管理

**Core Structure**:
```go
type AgentRunner struct {
    agent    *adk.ChatModelAgent
    runner   *adk.Runner
    memory   *MemoryManager
    config   *Config
}

func (r *AgentRunner) Process(ctx context.Context, msg *Message) (*Message, error) {
    // 1. 加载上下文
    history := r.memory.GetRecentMessages()
    
    // 2. 注入系统 prompt（从 AGENTS.md 读取）
    systemPrompt := r.memory.GetAgentInstructions()
    
    // 3. 构建 Eino 消息
    messages := buildMessages(systemPrompt, history, msg)
    
    // 4. 执行 ReAct 循环
    iter := r.runner.Query(ctx, messages...)
    
    // 5. 收集响应
    response := collectResponse(iter)
    
    // 6. 保存到历史
    r.memory.Append(msg)
    r.memory.Append(response)
    
    return response, nil
}
```

---

## 5. 配置管理研究

### 5.1 配置文件格式

**Decision**: JSON 格式配置文件，参考 picoclaw

**Config Structure**:
```json
{
  "agent": {
    "model_name": "gpt-4o",
    "max_iterations": 20,
    "workspace": "~/.helloclaw/workspace"
  },
  "model": {
    "provider": "openai",
    "api_key": "${OPENAI_API_KEY}",
    "base_url": "",
    "temperature": 0.7
  },
  "shell": {
    "timeout": 30,
    "restrict_to_workspace": true,
    "sandbox": true
  },
  "channels": {
    "cli": {
      "enabled": true
    }
  }
}
```

**Environment Variables**:
- `HELLOCLAW_CONFIG`: 配置文件路径
- `HELLOCLAW_HOME`: 数据目录
- `OPENAI_API_KEY`: API 密钥

---

## 6. 依赖版本

| 依赖 | 版本 | 用途 |
|------|------|------|
| `github.com/cloudwego/eino` | latest | 核心框架 |
| `github.com/cloudwego/eino-ext/components/model/openai` | latest | OpenAI 模型 |
| `github.com/bytedance/sonic` | latest | JSON 编解码 |

---

## 7. 待解决问题

| 问题 | 解决方案 | 状态 |
|------|----------|------|
| LLM 提供商切换 | 通过配置指定 provider，运行时加载对应实现 | ✅ 已明确 |
| 上下文窗口溢出 | 设置 maxWindowSize，超出时截断早期对话 | ✅ 已明确 |
| 流式响应 | Eino 内置 StreamReader，可直接使用 | ✅ 已明确 |
| 多 Channel 并发 | 单用户场景暂不处理，后续扩展 | ⏸️ 延后 |

---

## 8. 风险与缓解

| 风险 | 影响 | 缓解措施 |
|------|------|----------|
| Shell 命令安全漏洞 | 高 | 多层安全检查、沙箱模式默认启用 |
| LLM API 限流 | 中 | 重试机制、用户友好错误提示 |
| 内存占用增长 | 中 | 对话窗口限制、定期清理 |
| Eino 框架变更 | 低 | 锁定版本、关注 Release Notes |
