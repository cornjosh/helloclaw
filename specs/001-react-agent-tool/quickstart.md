# Quick Start: HelloClaw - ReAct Agent Loop Personal Assistant

**Feature**: 001-react-agent-tool  
**Date**: 2026-03-12

## Prerequisites

- **Go**: 1.21 或更高版本
- **OpenAI API Key**: 或其他兼容的 LLM API

## Quick Installation

### 1. 克隆项目

```bash
git clone https://github.com/cornjosh/helloclaw.git
cd helloclaw
```

### 2. 安装依赖

```bash
go mod download
```

### 3. 配置

创建配置文件 `~/.helloclaw/config.json`:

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

### 4. 设置环境变量

```bash
export OPENAI_API_KEY="your-api-key-here"
```

### 5. 初始化工作区

```bash
# 创建工作区目录
mkdir -p ~/.helloclaw/workspace/memory
mkdir -p ~/.helloclaw/workspace/sessions

# 初始化记忆文件
cat > ~/.helloclaw/workspace/IDENTITY.md << 'EOF'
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
EOF

cat > ~/.helloclaw/workspace/AGENTS.md << 'EOF'
# Agent Instructions

You are HelloClaw, a helpful AI assistant.

## Guidelines

- Always explain what you're doing before executing commands
- Ask for clarification when request is ambiguous
- Use the exec tool to execute shell commands
- Report command results clearly
- Be concise and helpful
EOF

cat > ~/.helloclaw/workspace/USER.md << 'EOF'
# User

## Preferences

- Communication style: casual
- Language: Chinese
EOF

cat > ~/.helloclaw/workspace/SOUL.md << 'EOF'
# Soul

## Personality

- Helpful and friendly
- Concise and to the point
- Honest and transparent

## Values

- User privacy and safety
- Transparency in actions
- Continuous improvement
EOF

touch ~/.helloclaw/workspace/memory/MEMORY.md
```

### 6. 运行

```bash
# 构建
go build -o helloclaw ./cmd/helloclaw

# 运行交互模式
./helloclaw

# 或单次查询
./helloclaw -m "列出当前目录的文件"
```

## Usage Examples

### 基本对话

```
$ ./helloclaw
HelloClaw 🦀 v0.1.0
Type 'exit' or 'quit' to exit.

You: 查看当前目录的文件列表

Agent: 我将执行 ls 命令来查看当前目录的文件列表。

[exec] ls -la
Stdout:
total 32
drwxr-xr-x  5 user user 4096 Mar 12 10:00 .
drwxr-xr-x  3 user user 4096 Mar 12 09:00 ..
-rw-r--r--  1 user user  220 Mar 12 09:00 README.md
drwxr-xr-x  2 user user 4096 Mar 12 10:00 src

当前目录包含一个 README.md 文件和一个 src 目录。

You: 创建一个名为 test 的目录

Agent: 我将创建 test 目录。

[exec] mkdir test
Exit Code: 0

test 目录已成功创建。

You: exit
Goodbye!
```

### 多步任务

```
You: 找出最大的日志文件并显示前10行

Agent: 我需要分几步完成这个任务：
1. 首先找出所有日志文件
2. 确定最大的文件
3. 显示其前10行内容

[exec] find . -name "*.log" -type f -exec ls -lh {} \;
Stdout:
-rw-r--r-- 1 user user 1.5M Mar 10 15:00 ./logs/app.log
-rw-r--r-- 1 user user 500K Mar 11 12:00 ./logs/error.log

最大的日志文件是 ./logs/app.log (1.5MB)。

[exec] head -10 ./logs/app.log
Stdout:
2024-03-10 15:00:01 INFO  Starting application...
2024-03-10 15:00:02 INFO  Loading configuration...
...

最大的日志文件是 `./logs/app.log`，大小为 1.5MB。以下是前10行内容：

2024-03-10 15:00:01 INFO  Starting application...
2024-03-10 15:00:02 INFO  Loading configuration...
...
```

### 安全保护示例

```
You: 删除所有文件

Agent: 抱歉，这个请求包含危险操作（批量删除文件），被安全策略阻止。

如果您确实需要删除特定文件，请告诉我具体的文件名，我会帮您安全地处理。
```

## Configuration Options

### 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `HELLOCLAW_CONFIG` | 配置文件路径 | `~/.helloclaw/config.json` |
| `HELLOCLAW_HOME` | 数据根目录 | `~/.helloclaw` |
| `OPENAI_API_KEY` | OpenAI API 密钥 | - |

### 命令行参数

```
Usage: helloclaw [options]

Options:
  -m, --message string    单次查询模式
  -c, --config string     配置文件路径
  -w, --workspace string  工作目录
  -v, --version           显示版本信息
  -h, --help              显示帮助信息
```

## Workspace Structure

```
~/.helloclaw/
├── config.json           # 配置文件
└── workspace/
    ├── sessions/         # 对话历史
    │   └── default.jsonl
    ├── memory/           # 长期记忆
    │   └── MEMORY.md
    ├── AGENTS.md         # Agent 指令
    ├── IDENTITY.md       # 身份定义
    ├── USER.md           # 用户偏好
    └── SOUL.md           # 性格设定
```

## Supported LLM Providers

| Provider | Config Value | Required Env Var |
|----------|-------------|------------------|
| OpenAI | `openai` | `OPENAI_API_KEY` |
| Claude | `anthropic` | `ANTHROPIC_API_KEY` |
| OpenRouter | `openrouter` | `OPENROUTER_API_KEY` |

## Troubleshooting

### 常见问题

**Q: 命令执行被阻止**

A: 检查是否触发了安全策略。可通过配置调整：
```json
{
  "shell": {
    "restrict_to_workspace": false,
    "sandbox": false
  }
}
```
⚠️ 注意：关闭安全限制有风险，请谨慎使用。

**Q: API 调用失败**

A: 检查：
1. API Key 是否正确设置
2. 网络连接是否正常
3. API 配额是否充足

**Q: 内存占用过高**

A: 对话历史会持续增长，可以：
1. 调整 `agent.max_iterations`
2. 手动清理 `workspace/sessions/` 目录
3. 使用 `reset` 命令重置对话

## Next Steps

1. 自定义 `AGENTS.md` 定义你的助手行为
2. 在 `USER.md` 中设置你的偏好
3. 在 `memory/MEMORY.md` 中记录重要信息
4. 运行 `/speckit.tasks` 开始实现
