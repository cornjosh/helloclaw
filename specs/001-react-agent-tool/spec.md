# Feature Specification: ReAct Agent Loop Personal Assistant

**Feature Branch**: `001-react-agent-tool`  
**Created**: 2026-03-12  
**Status**: Draft  
**Input**: 构建一个超轻量个人助手，能够运行ReAct的agent循环，其中tool有且仅有执行shell的能力。通过channel收集消息，gateway分组转发，agent runner管理上下文并执行ReAct循环。

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 基本对话交互 (Priority: P1)

用户通过CLI或Web界面发送自然语言请求，助手理解意图并通过shell工具执行相应操作，返回结果给用户。

**Why this priority**: 这是系统的核心功能，没有它系统没有任何价值。用户必须能够与助手进行基本的对话交互。

**Independent Test**: 可以通过CLI发送简单命令（如"列出当前目录文件"）并验证助手正确执行shell命令并返回结果，无需依赖任何channel集成。

**Acceptance Scenarios**:

1. **Given** 助手系统已启动，**When** 用户发送"查看当前目录文件列表"，**Then** 助手执行`ls`命令并返回格式化的文件列表
2. **Given** 助手系统已启动，**When** 用户发送"创建一个名为test的目录"，**Then** 助手执行`mkdir test`并确认创建成功
3. **Given** 助手系统已启动，**When** 用户发送一个需要多步操作的请求，**Then** 助手执行多次shell命令并汇总结果

---

### User Story 2 - 多Channel消息接入 (Priority: P2)

用户可以从不同的消息渠道（如CLI、HTTP API、WebSocket）发送消息给助手，系统统一处理并返回响应。

**Why this priority**: 在核心对话功能稳定后，提供多渠道接入能力，让用户能够通过多种方式使用助手。

**Independent Test**: 启动多个channel（如CLI和HTTP），分别发送相同请求，验证两个渠道都能正确接收响应。

**Acceptance Scenarios**:

1. **Given** CLI channel和HTTP API channel都已配置启用，**When** 用户通过CLI发送消息，**Then** 助手处理并通过CLI返回响应
2. **Given** CLI channel和HTTP API channel都已配置启用，**When** 用户通过HTTP API发送消息，**Then** 助手处理并通过HTTP响应返回结果
3. **Given** 某个channel连接中断，**When** 用户通过其他channel发送消息，**Then** 系统继续正常工作，不受中断channel影响

---

### User Story 3 - 上下文管理与对话记忆 (Priority: P2)

助手能够在多轮对话中保持上下文，理解之前对话内容，并根据对话历史做出连贯响应。

**Why this priority**: 上下文管理是实现自然对话体验的关键，用户期望助手能够"记住"之前的对话内容。

**Independent Test**: 连续发送多轮相关对话（如"列出文件"->"打开第一个文件"），验证助手能够理解上下文关联。

**Acceptance Scenarios**:

1. **Given** 用户之前询问了某个目录的内容，**When** 用户说"打开第一个文件"，**Then** 助手理解上下文并执行正确的文件读取操作
2. **Given** 对话历史超过上下文窗口限制，**When** 用户发送新消息，**Then** 系统智能截断或总结早期对话，保留关键信息
3. **Given** 用户明确表示"忽略之前的对话"，**When** 用户发送新消息，**Then** 助手从新开始处理，不引用旧上下文

---

### User Story 4 - ReAct循环与工具调用 (Priority: P1)

助手能够执行ReAct（Reasoning + Acting）循环：分析用户意图、决定是否需要调用工具、执行工具、观察结果、继续推理或返回答案。

**Why this priority**: ReAct循环是系统的核心智能机制，决定了助手解决问题的能力。

**Independent Test**: 发送一个需要推理和工具调用的复合请求（如"找出最大的日志文件并显示前10行"），验证助手正确执行多步推理和工具调用。

**Acceptance Scenarios**:

1. **Given** 用户请求需要执行shell命令，**When** 助手分析请求，**Then** 助手生成Thought-Action-Observation序列并执行
2. **Given** 工具执行失败，**When** 助手观察到错误，**Then** 助手尝试修正操作或向用户解释问题
3. **Given** 用户请求不需要工具调用，**When** 助手分析请求，**Then** 助手直接返回回答，不执行任何shell命令
4. **Given** ReAct循环达到最大迭代次数，**When** 助手尚未得出最终答案，**Then** 系统返回当前最佳结果并提示可能不完整

---

### User Story 5 - Gateway消息路由 (Priority: P3)

Gateway组件负责接收来自不同channel的消息，进行分组和优先级排序，然后发送给agent runner处理。

**Why this priority**: Gateway提供消息调度能力，在单用户场景下优先级较低，但在未来扩展时很重要。

**Independent Test**: 快速连续发送多条消息，验证Gateway正确按顺序处理且不丢失消息。

**Acceptance Scenarios**:

1. **Given** 多条消息同时到达Gateway，**When** Gateway处理消息，**Then** 消息按到达顺序排队处理
2. **Given** 一条消息正在处理中，**When** 新消息到达，**Then** 新消息进入队列等待，不中断当前处理
3. **Given** 消息队列已满，**When** 新消息到达，**Then** 系统返回队列已满提示或丢弃最旧消息（可配置）

---

### Edge Cases

- 当shell命令执行超时时，系统如何处理？系统等待可配置的超时时间后终止命令，返回超时错误信息给用户。
- 当LLM API调用失败时，系统如何响应？系统返回友好的错误提示，建议用户稍后重试。
- 当用户输入为空或仅包含空白字符时，系统忽略或提示用户输入有效内容。
- 当shell命令包含潜在危险操作（如`rm -rf /`）时，系统拒绝执行并提示安全警告。
- 当上下文窗口即将耗尽时，系统如何管理？按策略移除最早的对话轮次或总结压缩历史。

## Requirements *(mandatory)*

### Functional Requirements

**Channel模块**
- **FR-001**: 系统必须支持至少一种channel（CLI）用于接收用户消息和返回响应
- **FR-002**: 系统必须支持可扩展的channel架构，便于添加新的消息来源
- **FR-003**: 每个channel必须能够独立启用/禁用
- **FR-004**: Channel必须能够将接收到的消息标准化为统一的消息格式传递给Gateway

**Gateway模块**
- **FR-005**: Gateway必须能够接收来自多个Channel的消息
- **FR-006**: Gateway必须能够将消息按顺序排队，避免并发冲突
- **FR-007**: Gateway必须能够将消息转发给Agent Runner处理
- **FR-008**: Gateway必须能够将Agent Runner的响应路由回正确的Channel

**Agent Runner模块**
- **FR-009**: Agent Runner必须能够管理对话上下文（conversation history）
- **FR-010**: Agent Runner必须能够注入系统prompt、skills描述和tool描述
- **FR-011**: Agent Runner必须能够进行上下文大小管理，确保不超出LLM的token限制
- **FR-012**: Agent Runner必须能够调用LLM API进行推理
- **FR-013**: Agent Runner必须实现ReAct循环：Thought → Action → Observation → 循环或Final Answer
- **FR-014**: Agent Runner必须支持设置最大迭代次数限制，防止无限循环
- **FR-015**: 系统必须只提供一种工具：Shell命令执行（exec）

**Shell工具**
- **FR-016**: Shell工具必须能够执行任意合法的shell命令
- **FR-017**: Shell工具必须返回命令的标准输出、标准错误和退出码
- **FR-018**: Shell工具必须支持命令执行超时设置
- **FR-019**: Shell工具必须能够限制执行目录范围（沙箱模式，可选启用）
- **FR-020**: Shell工具必须能够阻止执行预定义的危险命令

**主Agent管理**
- **FR-021**: 系统必须只维护一个主Agent上下文
- **FR-022**: 系统必须支持创建临时subagent或co-agent（不受主agent数量限制）
- **FR-023**: 临时agent必须能够独立运行，完成后销毁

### Key Entities

- **Message**: 用户发送或系统生成的消息，包含来源channel标识、内容、时间戳、消息ID
- **Conversation**: 一次完整的对话会话，包含多条消息和上下文状态
- **Context**: Agent的当前上下文，包含对话历史、系统prompt、skills、tools定义
- **ToolResult**: 工具执行结果，包含stdout、stderr、exit code、执行时间
- **AgentState**: Agent的运行状态，包含当前ReAct阶段、迭代次数、中间结果

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 用户发送简单shell命令请求后，能够在5秒内收到执行结果
- **SC-002**: 系统能够正确处理至少10轮连续对话而不丢失上下文
- **SC-003**: ReAct循环能够正确处理需要3步以上工具调用的复合任务
- **SC-004**: 单个主Agent的内存占用保持在合理范围（参考目标：运行时内存<100MB）
- **SC-005**: 系统能够在LLM响应后的1秒内开始执行shell命令
- **SC-006**: 上下文管理能够在不丢失关键信息的情况下压缩对话历史
- **SC-007**: 95%的工具调用能够正确执行并返回有效结果
- **SC-008**: 系统能够在启动后3秒内准备好接收用户消息

## Assumptions

- 用户已配置好可用的LLM API（如OpenAI、Claude等）
- 系统运行在Unix-like操作系统上（Linux/macOS），shell命令兼容性基于bash
- 用户对shell命令有一定了解，能够理解助手返回的命令执行结果
- 单用户场景，不需要考虑多用户并发访问的复杂性
- 网络连接稳定，LLM API调用延迟在可接受范围内

## Out of Scope

- 多主Agent上下文管理
- 用户认证和权限管理
- 持久化存储（对话历史保存到数据库）
- 分布式部署
- Web UI界面（仅提供API和CLI）
- 多语言国际化
- 语音输入/输出