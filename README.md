# HelloClaw 🦀

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)

一个基于 [Eino](https://github.com/cloudwego/eino) 框架构建的超轻量级个人 AI 助手，实现了 ReAct (Reasoning + Acting) 循环。

## ✨ 特性

- 🔄 **ReAct 循环** - 推理 + 行动的智能决策循环
- 🖥️ **Shell 工具** - 安全执行 Shell 命令
- 💬 **多渠道支持** - CLI 交互和 HTTP API
- 🧠 **记忆管理** - 对话历史持久化和长期记忆
- 🔒 **安全防护** - 危险命令阻止、沙箱模式

## 🚀 快速开始

### 安装

```bash
# 克隆仓库
git clone https://github.com/cornjosh/helloclaw.git
cd helloclaw

# 构建
make build
```

### 配置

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
    "base_url": "",
    "temperature": 0.7
  },
  "shell": {
    "timeout": 30,
    "restrict_to_workspace": false,
    "sandbox": false
  }
}
```

设置环境变量：

```bash
export OPENAI_API_KEY="your-api-key"
```

### 运行

```bash
# 交互模式
./helloclaw

# 单次查询
./helloclaw -m "列出当前目录文件"

# 查看帮助
./helloclaw -h
```

## 📖 使用示例

### 基本对话

```
$ ./helloclaw
HelloClaw 🦀 v0.1.0
输入 'exit' 或 'quit' 退出

You: 列出当前目录的文件

Agent: 我将执行 ls 命令来查看当前目录的文件列表。

[exec] ls -la
total 32
drwxr-xr-x  5 user user 4096 Mar 12 10:00 .
-rw-r--r--  1 user user  220 Mar 12 09:00 README.md
drwxr-xr-x  2 user user 4096 Mar 12 10:00 src

当前目录包含一个 README.md 文件和一个 src 目录。

You: exit
再见！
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
...
```

### 安全保护

```
You: 删除所有文件

Agent: 抱歉，这个请求包含危险操作（批量删除文件），被安全策略阻止。

如果您确实需要删除特定文件，请告诉我具体的文件名。
```

## 🏗️ 项目结构

```
cmd/
├── helloclaw/        # 主入口 (CLI)
└── gateway/          # Gateway 独立服务

internal/
├── agent/            # Agent Runner (ReAct 循环)
├── channel/          # 消息渠道 (CLI/HTTP)
├── gateway/          # 消息网关
├── memory/           # 记忆管理
├── tool/             # Shell 工具
├── config/           # 配置管理
└── version/          # 版本信息

workspace/            # 运行时工作目录
├── sessions/         # 对话历史 (JSONL)
├── memory/           # 长期记忆
├── AGENTS.md         # Agent 指令
├── IDENTITY.md       # 身份定义
├── USER.md           # 用户偏好
└── SOUL.md           # 性格设定
```

## ⚙️ 命令行参数

| 参数 | 说明 |
|------|------|
| `-v` | 显示版本信息 |
| `-c <path>` | 指定配置文件路径 |
| `-w <path>` | 指定工作目录 |
| `-m <message>` | 单次查询模式 |
| `-conversation <id>` | 指定会话 ID |

## 🔧 开发

```bash
# 运行测试
make test

# 代码检查
make lint

# 格式化
go fmt ./...

# 热重载开发
make dev
```

## 🔐 安全机制

- **危险命令阻止**: 自动阻止 `rm -rf`、`mkfs`、`dd` 等危险命令
- **沙箱模式**: 可限制命令执行范围
- **超时控制**: 防止长时间运行的命令
- **路径限制**: 可限制文件访问范围

## 📝 配置说明

| 配置项 | 说明 | 默认值 |
|--------|------|--------|
| `agent.model_name` | LLM 模型名称 | `gpt-4o` |
| `agent.max_iterations` | ReAct 最大迭代次数 | `20` |
| `model.provider` | 模型提供商 | `openai` |
| `model.api_key` | API 密钥 | - |
| `model.base_url` | API 基础 URL | - |
| `shell.timeout` | 命令超时时间 (秒) | `30` |
| `shell.sandbox` | 启用沙箱模式 | `false` |

## 🤝 支持的 LLM 提供商

| 提供商 | `provider` 值 | 环境变量 |
|--------|---------------|----------|
| OpenAI | `openai` | `OPENAI_API_KEY` |
| Claude | `anthropic` | `ANTHROPIC_API_KEY` |
| 通义千问 | `openai` (兼容) | `OPENAI_API_KEY` |
| 其他 OpenAI 兼容 API | `openai` | - |

## 📄 许可证

[Apache License 2.0](LICENSE)

## 🙏 致谢

- [Eino](https://github.com/cloudwego/eino) - CloudWeGo 的 LLM 应用框架
- [OpenAI](https://openai.com/) - GPT 模型 API