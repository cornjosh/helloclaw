# HelloClaw - ReAct Agent Loop Personal Assistant

## Project Overview

HelloClaw 是一个基于 Eino 框架构建的超轻量级个人 AI 助手，实现了 ReAct (Reasoning + Acting) 循环。系统通过 Channel 收集用户消息，经 Gateway 路由至 Agent Runner 执行推理和工具调用（仅支持 Shell 执行），采用 Markdown 文件进行记忆管理。

**核心技术栈**:
- Go 1.21+
- Eino 框架 (CloudWeGo)
- OpenAI 兼容 API

**架构**:
```
User → Channel (CLI/HTTP) → Gateway → AgentRunner → LLM API
                                    ↓
                              Shell Tool
                                    ↓
                              Memory Manager
```

## Building and Running

```bash
# 构建
make build
# 或
go build -o helloclaw ./cmd/helloclaw

# 运行交互模式
./helloclaw

# 单次查询模式
./helloclaw -m "列出当前目录文件"

# 指定配置文件
./helloclaw -c /path/to/config.json

# 指定工作目录
./helloclaw -w /path/to/workspace

# 查看版本
./helloclaw -v
```

## Project Structure

```
cmd/
├── helloclaw/main.go    # 主入口 (CLI)
└── gateway/main.go      # Gateway 独立服务入口

internal/
├── agent/               # Agent Runner (ReAct 循环)
│   ├── runner.go        # 核心运行器
│   ├── context.go       # 上下文管理
│   └── config.go        # 配置结构
├── channel/             # 消息渠道
│   ├── base.go          # Channel 接口
│   ├── cli/             # CLI 实现
│   └── http/            # HTTP API 实现
├── gateway/             # 消息网关
│   ├── gateway.go       # 路由逻辑
│   └── queue.go         # 消息队列
├── memory/              # 记忆管理
│   ├── manager.go       # 记忆管理器
│   ├── conversation.go  # 对话历史 (JSONL)
│   └── markdown.go      # Markdown 文件处理
├── tool/                # 工具
│   └── shell.go         # Shell 执行工具
├── config/              # 配置管理
└── version/             # 版本信息

pkg/
├── types/message.go     # 公共消息类型
└── errors/errors.go     # 错误定义

workspace/               # 运行时工作目录
├── sessions/            # 对话历史 (JSONL)
├── memory/MEMORY.md     # 长期记忆
├── AGENTS.md            # Agent 指令
├── IDENTITY.md          # 身份定义
├── USER.md              # 用户偏好
└── SOUL.md              # 性格设定
```

## Configuration

配置文件位于 `~/.helloclaw/config.json`:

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
    "restrict_to_workspace": false,
    "sandbox": false
  },
  "gateway": {
    "enabled": false,
    "port": 8080
  }
}
```

**环境变量**:
- `OPENAI_API_KEY`: API 密钥
- `HELLOCLAW_CONFIG`: 配置文件路径
- `HELLOCLAW_HOME`: 数据根目录

## Development Conventions

### 代码风格
- 遵循 Go 标准代码规范
- 使用 `go fmt` 格式化代码
- 使用 `go vet` 进行静态检查

### 测试
```bash
make test
```

### 依赖管理
```bash
go mod tidy
```

### 架构原则
1. **Channel**: 消息渠道接口，实现 CLI、HTTP 等
2. **Gateway**: 消息队列和路由，协调多 Channel
3. **AgentRunner**: ReAct 循环执行器，管理上下文和工具调用
4. **Memory**: 对话历史和长期记忆管理

### 添加新 Channel
1. 在 `internal/channel/` 下创建新目录
2. 实现 `channel.Channel` 接口
3. 在 main.go 中注册并启动

### 安全机制
- Shell 工具包含危险命令阻止逻辑
- 支持沙箱模式和路径限制
- 超时控制防止长时间运行
