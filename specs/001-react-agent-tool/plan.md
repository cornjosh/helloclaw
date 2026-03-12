# Implementation Plan: ReAct Agent Loop Personal Assistant

**Branch**: `001-react-agent-tool` | **Date**: 2026-03-12 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-react-agent-tool/spec.md`

## Summary

构建一个超轻量级个人AI助手，使用 Eino 框架实现 ReAct 循环。系统通过 Channel 收集用户消息，经 Gateway 路由至 Agent Runner 执行推理和工具调用（仅支持 Shell 执行）。采用类似 picoclaw 的 markdown 文件进行记忆管理。

## Technical Context

**Language/Version**: Go 1.21+  
**Primary Dependencies**: 
- `github.com/cloudwego/eino` - LLM 应用框架（Agent、Tool、Schema、Compose）
- `github.com/cloudwego/eino-ext/components/model/openai` - OpenAI 模型实现
- `github.com/cloudwego/eino-ext/components/model/anthropic` - Claude 模型实现（可选）

**Storage**: 
- 文件系统：对话历史（JSONL）、记忆管理（Markdown）
- 无数据库依赖

**Testing**: `go test` + 内置 testing 包

**Target Platform**: Linux/macOS (Unix-like)

**Project Type**: 单项目（CLI + Library）

**Performance Goals**: 
- 启动时间 < 3秒
- 内存占用 < 100MB
- 简单命令响应 < 5秒

**Constraints**: 
- 单主 Agent 上下文
- 仅支持 Shell 工具
- 单用户场景

**Scale/Scope**: 个人使用，无并发要求

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| **I. 正确性 (Correctness)** | ✅ PASS | 功能需求已明确定义输入输出契约；边界情况已在 spec 中识别 |
| **II. 安全性 (Security)** | ✅ PASS | Shell 工具将实现沙箱模式和危险命令阻止；参考 picoclaw 的安全机制 |
| **III. 架构 (Architecture)** | ✅ PASS | 采用 Eino 框架的标准组件模式；遵循 Go 语言惯用法 |
| **IV. 简洁性 (Simplicity)** | ✅ PASS | 优先使用 Eino 内置组件；避免重复实现；单项目结构 |
| **V. 测试 (Testing)** | ✅ PASS | 计划包含单元测试和集成测试；每个模块可独立测试 |

**Gate Result**: ✅ 所有原则通过，可进入 Phase 0

## Project Structure

### Documentation (this feature)

```
specs/001-react-agent-tool/
├── plan.md              # 本文件
├── research.md          # Phase 0 输出
├── data-model.md        # Phase 1 输出
├── quickstart.md        # Phase 1 输出
├── contracts/           # Phase 1 输出
│   └── internal-api.md  # 内部模块接口契约
└── tasks.md             # Phase 2 输出（/speckit.tasks 命令）
```

### Source Code (repository root)

```
cmd/
├── helloclaw/           # 主入口
│   └── main.go
└── gateway/             # Gateway 服务入口（可选）
    └── main.go

internal/
├── channel/             # Channel 模块
│   ├── base.go          # Channel 基础接口
│   ├── cli/             # CLI Channel
│   │   └── channel.go
│   └── http/            # HTTP Channel（可选）
│       └── channel.go
├── gateway/             # Gateway 模块
│   ├── gateway.go       # 消息路由与队列
│   └── queue.go         # 消息队列实现
├── agent/               # Agent Runner 模块
│   ├── runner.go        # Agent 运行器
│   ├── context.go       # 上下文管理
│   └── config.go        # Agent 配置
├── tool/                # Shell 工具
│   └── shell.go         # Shell 执行工具
├── memory/              # 记忆管理
│   ├── manager.go       # 记忆管理器
│   ├── markdown.go      # Markdown 文件处理
│   └── conversation.go  # 对话历史管理
├── config/              # 配置管理
│   └── config.go
└── version/             # 版本信息
    └── version.go

workspace/               # 工作目录（运行时）
├── sessions/            # 对话会话
├── memory/              # 长期记忆
│   └── MEMORY.md
├── AGENTS.md            # Agent 指令
├── IDENTITY.md          # 身份定义
├── USER.md              # 用户偏好
└── SOUL.md              # 性格设定

pkg/                     # 可导出的公共包（可选）
├── types/               # 公共类型定义
│   └── message.go
└── errors/              # 错误定义
    └── errors.go

tests/
├── integration/         # 集成测试
│   └── agent_test.go
└── unit/                # 单元测试（与源码同目录）
```

**Structure Decision**: 采用单项目结构，内部模块使用 `internal/` 目录隔离。CLI 为主入口，Gateway 作为独立命令可选启动。参考 eino-examples/quickstart/eino_assistant 的结构模式。

## Complexity Tracking

*无违反宪法原则的情况，此表留空*

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| - | - | - |