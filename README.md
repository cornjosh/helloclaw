# HelloClaw 🦀

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)

一个基于 [Eino](https://github.com/cloudwego/eino) 框架构建的超轻量级个人 AI 助手，实现了 ReAct (Reasoning + Acting) 循环。

## 💡 核心理念

> **以 Shell 为核，复刻极客精神，渐进式能力加载，极致降本增效**

90年代，图形化操作浪潮席卷全球，臃肿的专用软件成为主流，而顶级极客们早已用行动证明：仅凭纯 Shell 命令行，就能串联起系统全部能力，用一行复合指令，完成从数据拉取清洗、统计分析、可视化生成到批量分发的全链路复杂任务。他们信奉最朴素的极客哲学：**给我一个可执行的终端，就能完成所有操作，永远不被冗余的工具束缚。**

三十年后，我们将这份极客信仰注入了 HelloClaw。当下 AI Agent 开发普遍陷入"预堆砌工具"的误区：提前接入海量 MCP 服务、预置上百个专用工具，不仅永远无法覆盖所有个性化场景，更让 Agent 被繁杂的工具定义困住手脚。

而 HelloClaw **仅保留 `exec(shell)` 这一个核心执行入口**，完美复刻了极客们用终端掌控全局的能力——无论是数据处理、云资源管理、音视频编辑、自动化办公，还是全链路代码开发部署，都能通过 Shell 指令高效完成。更核心的是，我们实现了 **Skills 渐进式加载**：无需预加载全量工具定义与参数说明，需要什么能力，就通过 Shell 动态调用、按需加载对应技能，用完即走，不占用冗余上下文窗口，彻底打破预置工具的能力边界。

### 极致的 Token 成本控制

| 方案 | 初始上下文消耗 | 典型复杂任务消耗 |
|------|----------------|------------------|
| 传统 MCP 全量工具 | 数万 ~ 十万级 Token | 指数级上涨 |
| **HelloClaw 纯 Shell 方案** | **数百 Token** | **降低 90%+** |

传统方案仅预加载工具定义就会消耗高额成本，未处理核心任务就已产生大量 Token 开销。而我们的纯 Shell + 渐进式加载方案，初始上下文仅需数百 Token，无任何冗余的预置工具开销，在保留无限能力边界的同时，实现了极致的降本增效。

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