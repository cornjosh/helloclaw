# Tasks: ReAct Agent Loop Personal Assistant

**Input**: Design documents from `/specs/001-react-agent-tool/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/internal-api.md

**Tests**: 未在 spec 中显式要求测试，本清单不包含测试任务。如需 TDD 开发，可后续添加。

**Organization**: 任务按用户故事组织，支持独立实现和测试。

## Format: `[ID] [P?] [Story] Description`
- **[P]**: 可并行执行（不同文件，无依赖）
- **[Story]**: 所属用户故事（US1, US2, US3, US4, US5, SETUP）
- 包含精确文件路径

## Path Conventions
- 单项目结构：`cmd/`, `internal/`, `pkg/` 位于仓库根目录
- 配置和运行时数据：`~/.helloclaw/`

---

## Phase 1: Setup (项目初始化)

**Purpose**: 创建项目结构和基础配置

- [x] T001 [SETUP] 创建项目目录结构（cmd/, internal/, pkg/, workspace/）
- [x] T002 [SETUP] 初始化 Go 模块 `go.mod`，添加 Eino 框架依赖
- [x] T003 [P] [SETUP] 创建 `internal/version/version.go` 版本信息
- [x] T004 [P] [SETUP] 创建 `.gitignore` 文件
- [x] T005 [P] [SETUP] 创建 Makefile（build, test, lint 目标）

---

## Phase 2: Foundational (核心基础设施)

**Purpose**: 所有用户故事依赖的基础组件，必须在任何故事开始前完成

**⚠️ CRITICAL**: 此阶段必须完成后才能开始任何用户故事实现

- [x] T006 [P] [SETUP] 创建 `pkg/errors/errors.go` - 定义所有错误类型
- [x] T007 [P] [SETUP] 创建 `pkg/types/message.go` - Message 类型定义
- [x] T008 [SETUP] 创建 `internal/config/config.go` - 配置管理器实现
- [x] T009 [P] [SETUP] 创建 `workspace/` 目录结构和默认记忆文件模板
  - AGENTS.md, IDENTITY.md, USER.md, SOUL.md, memory/MEMORY.md

**Checkpoint**: 基础设施就绪 - 可以开始 MVP 核心开发

---

## Phase 3: MVP Core - US1+US4 (Priority: P1) 🎯

**Goal**: 实现基本的 CLI 对话交互和 ReAct 循环，用户可以通过 CLI 发送命令并获得执行结果

**Independent Test**: 
- 运行 `./helloclaw`，发送 "列出当前目录文件"
- 验证助手执行 `ls` 并返回结果
- 验证多步任务（如"找出最大文件并显示前10行"）

### Shell Tool (US4 依赖)

- [x] T010 [US4] 创建 `internal/tool/shell.go` - Shell 工具实现
  - 实现 `InvokableTool` 接口
  - 危险命令阻止逻辑
  - 超时控制
  - 沙箱模式（可选启用）

### Memory Manager (US1+US4 依赖)

- [x] T011 [US3] 创建 `internal/memory/conversation.go` - Conversation 实体和 JSONL 存储
- [x] T012 [US3] 创建 `internal/memory/markdown.go` - Markdown 记忆文件读写
- [x] T013 [US3] 创建 `internal/memory/manager.go` - MemoryManager 实现
  - 依赖 T011, T012
  - 实现 GetSystemPrompt, GetRecentMessages 等接口

### Agent Runner (US4 核心)

- [x] T014 [US4] 创建 `internal/agent/config.go` - Agent 配置结构
- [x] T015 [US4] 创建 `internal/agent/context.go` - Context 和 AgentState 管理
- [x] T016 [US4] 创建 `internal/agent/runner.go` - Agent Runner 实现
  - 依赖 T010, T013, T014, T015
  - 封装 Eino ChatModelAgent
  - 实现 ReAct 循环
  - 集成 Shell 工具

### CLI Channel (US1 核心)

- [x] T017 [US1] 创建 `internal/channel/base.go` - Channel 接口和 Message 类型
- [x] T018 [US1] 创建 `internal/channel/cli/channel.go` - CLI Channel 实现
  - 依赖 T017
  - 交互式命令行界面
  - 消息输入/输出处理

### Main Entry (US1 入口)

- [x] T019 [US1] 创建 `cmd/helloclaw/main.go` - 主程序入口
  - 依赖 T008, T016, T018
  - 初始化配置
  - 创建 Agent Runner
  - 启动 CLI Channel
  - 消息循环

**Checkpoint**: MVP 完成 - CLI 对话 + ReAct 循环 + Shell 工具全部可用 ✅

---

## Phase 4: User Story 3 - 上下文管理 (Priority: P2)

**Goal**: 增强多轮对话能力，支持上下文窗口管理和对话历史持久化

**Independent Test**:
- 连续发送 "列出文件" -> "打开第一个文件"
- 验证助手理解上下文并正确执行
- 重启程序后验证对话历史保留

### Context Management 增强

- [x] T020 [US3] 增强 `internal/memory/manager.go` - 添加上下文窗口裁剪逻辑
- [x] T021 [US3] 增强 `internal/agent/runner.go` - 集成上下文管理
  - 对话历史加载
  - 窗口大小限制
  - Reset 命令支持

### CLI 命令扩展

- [x] T022 [US1] 增强 `internal/channel/cli/channel.go` - 添加对话管理命令
  - `/reset` - 重置对话
  - `/history` - 显示历史
  - `/clear` - 清空屏幕

**Checkpoint**: 上下文管理完成 - 多轮对话流畅，历史持久化 ✅

---

## Phase 5: User Story 5 - Gateway 消息路由 (Priority: P3)

**Goal**: 实现消息队列和路由，为多 Channel 支持提供基础

**Independent Test**:
- 连续快速发送多条消息
- 验证消息按顺序处理，不丢失

### Gateway 实现

- [x] T023 [US5] 创建 `internal/gateway/queue.go` - 消息队列实现
- [x] T024 [US5] 创建 `internal/gateway/gateway.go` - Gateway 实现
  - 依赖 T023
  - 实现 Gateway 接口
  - 消息路由逻辑

**Checkpoint**: Gateway 完成 - 消息队列和路由就绪 ✅

---

## Phase 6: User Story 2 - 多 Channel 支持 (Priority: P2)

**Goal**: 支持多种消息渠道（HTTP API），统一消息处理

**Independent Test**:
- 同时启动 CLI 和 HTTP API
- 分别发送相同请求，验证两个渠道都正确响应

### Channel Registry

- [x] T025 [US2] 增强 `internal/channel/base.go` - 添加 Channel Registry 实现

### HTTP Channel

- [x] T026 [US2] 创建 `internal/channel/http/channel.go` - HTTP API Channel 实现
  - 依赖 T025
  - RESTful 消息接口
  - 健康检查端点

### Gateway 集成

- [x] T027 [US2] 增强 `cmd/helloclaw/main.go` - 集成 Gateway 和多 Channel
  - 依赖 T024, T025, T026
  - 配置驱动的 Channel 启用/禁用

- [x] T028 [US2] 创建 `cmd/gateway/main.go` - Gateway 独立服务入口（可选）
  - HTTP API 服务
  - 不带 CLI 交互

**Checkpoint**: 多 Channel 支持 - HTTP API 可用 ✅

---

## Phase 7: Polish & Cross-Cutting

**Purpose**: 跨故事的改进和优化

- [x] T029 [P] 创建 `README.md` - 项目文档和使用说明 (skipped per user request)
- [x] T030 [P] 代码质量检查 - golangci-lint 修复
- [x] T031 性能优化 - 启动时间和内存占用优化
- [x] T032 安全加固 - Shell 工具安全审计
- [x] T033 运行 quickstart.md 验证 - 确保文档可用

---

## Dependencies & Execution Order

### Phase Dependencies

```
Phase 1 (Setup)
     ↓
Phase 2 (Foundational) ← BLOCKS ALL USER STORIES
     ↓
     ├─→ Phase 3 (MVP: US1+US4) 🎯 FIRST DELIVERABLE
     │        ↓
     │   Phase 4 (US3: Context) ← ENHANCES MVP
     │        ↓
     │   Phase 5 (US5: Gateway)
     │        ↓
     │   Phase 6 (US2: Multi-Channel)
     │
     └────────────────────────────────→ Phase 7 (Polish)
```

### User Story Dependencies

| Story | Depends On | Blocks |
|-------|------------|--------|
| US1+US4 (MVP) | Phase 2 | US3, US5, US2 |
| US3 (Context) | US1+US4 | None |
| US5 (Gateway) | US1+US4 | US2 |
| US2 (Multi-Channel) | US5 | None |

### Within MVP (Phase 3)

```
T010 (Shell Tool) ──┐
T011,T012,T013 ────┼──→ T016 (Agent Runner) ──→ T019 (Main)
T014,T015 ─────────┘           ↑
                               │
T017 ──→ T018 (CLI Channel) ───┘
```

### Parallel Opportunities

**Phase 1 Setup**:
```
T001 → T002 → T003, T004, T005 (parallel)
```

**Phase 2 Foundational**:
```
T006, T007 (parallel)
T008
T009 (parallel with T006-T008)
```

**Phase 3 MVP Core**:
```
T010 (Shell Tool) || T011,T012 (Memory basics) || T014,T015 (Agent config/context)
                           ↓
                       T013 (MemoryManager)
                           ↓
                       T016 (Agent Runner)
                           
T017 → T018 (CLI Channel) - parallel with T010-T016

All → T019 (Main Entry)
```

---

## Parallel Example: Phase 3 MVP

```bash
# 并行启动 Shell Tool 和 Memory 基础组件：
Task: "创建 internal/tool/shell.go - Shell 工具实现"
Task: "创建 internal/memory/conversation.go - Conversation 实体"
Task: "创建 internal/memory/markdown.go - Markdown 文件读写"
Task: "创建 internal/agent/config.go - Agent 配置结构"
Task: "创建 internal/agent/context.go - Context 管理"
Task: "创建 internal/channel/base.go - Channel 接口"

# 第一批完成后，启动依赖组件：
Task: "创建 internal/memory/manager.go - MemoryManager 实现"
Task: "创建 internal/channel/cli/channel.go - CLI Channel"

# 最后集成：
Task: "创建 internal/agent/runner.go - Agent Runner"
Task: "创建 cmd/helloclaw/main.go - 主程序入口"
```

---

## Implementation Strategy

### MVP First (Phase 1-3)

1. 完成 Phase 1: Setup
2. 完成 Phase 2: Foundational (阻塞点)
3. 完成 Phase 3: MVP Core (US1+US4)
4. **STOP and VALIDATE**: 
   - 编译并运行 `./helloclaw`
   - 测试基本对话和 Shell 命令执行
   - 验证 ReAct 循环工作正常
5. 部署/演示 MVP

### Incremental Delivery

| 阶段 | 交付物 | 价值 |
|------|--------|------|
| Phase 3 | MVP: CLI + ReAct + Shell | 核心可用功能 |
| Phase 4 | 上下文管理 | 更好的对话体验 |
| Phase 5+6 | Gateway + Multi-Channel | 多渠道支持 |
| Phase 7 | Polish | 生产就绪 |

### 任务统计

| 类别 | 任务数 |
|------|--------|
| Setup | 5 |
| Foundational | 4 |
| US1+US4 (MVP) | 10 |
| US3 | 3 |
| US5 | 2 |
| US2 | 4 |
| Polish | 5 |
| **Total** | **33** |

---

## Notes

- [P] 标记的任务可并行执行（不同文件，无依赖）
- [Story] 标签映射任务到用户故事
- MVP 阶段将 US1 和 US4 合并，因为它们密不可分
- 每个检查点后验证功能完整性
- 提交策略：每个任务或逻辑分组完成后提交
- 当前未包含测试任务，如需 TDD 可后续添加
