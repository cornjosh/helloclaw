<!--
  SYNC IMPACT REPORT
  ==================
  Version change: 1.0.0 → 1.1.0
  Modified principles: 
    - "CLI优先 (CLI-First)" → "渠道与交互 (Channels & Interaction)"
  Added sections: None
  Removed sections: None
  
  Templates requiring updates:
  ✅ plan-template.md - Constitution Check section compatible
  ✅ spec-template.md - Requirements align with principles
  ✅ tasks-template.md - Task categorization aligns with testing principle
  ✅ checklist-template.md - Generic, no updates needed
  ✅ agent-file-template.md - Generic, no updates needed
  
  Follow-up TODOs: None
  
  Rationale for MINOR bump:
  - Material redefinition of the "CLI优先" principle to reflect that helloclaw
    is a personal AI assistant (类OpenClaw个人助手) with multiple interaction
    channels, not just a CLI tool
-->

# helloclaw Constitution

## Core Principles

### I. 正确性 (Correctness)

代码必须实现其声称的功能，所有边界情况必须被识别和处理。

- 每个功能必须有明确的输入输出契约
- 边界条件必须被显式测试（空值、极限值、异常输入）
- 错误路径必须与正常路径同等重视
- 所有公开API必须有文档说明其行为和限制

**理由**: 作为个人AI助手，正确性是信任的基石。用户依赖系统完成关键操作，任何未处理的边界情况都可能导致数据丢失或状态不一致。

### II. 安全性 (Security)

对AI生成代码、工具实现和渠道处理器必须进行严格的安全审查。

- AI生成的代码必须经过人工审查后才能合并
- 所有外部输入必须验证和清理
- 敏感数据（密钥、凭据）不得出现在日志或输出中
- 渠道处理器必须正确处理关闭和错误传播
- 文件操作必须检查路径遍历和权限
- 工具执行必须在沙箱环境中受限运行

**理由**: AI辅助开发提高了效率，但引入了新的风险维度。作为个人AI助手，系统需要访问用户的文件、执行命令、连接外部服务，安全边界必须清晰可控。

### III. 架构 (Architecture)

实现方式必须与现有设计保持一致。

- 遵循Go语言惯用法和项目约定
- 新功能必须复用现有组件，避免重复实现
- 接口设计优先于具体实现
- 依赖关系必须单向，避免循环依赖
- 每个包必须有单一明确的职责

**理由**: 一致的架构确保代码库的可维护性和可预测性。超轻量级目标要求避免过度抽象，但必须保持足够的结构清晰度。

### IV. 简洁性 (Simplicity)

追求最简单的可行方案，拒绝不必要的复杂度。

- 优先选择标准库而非第三方依赖
- 代码行数是成本指标，每增加一行都需理由
- 避免过早抽象：三次重复后再考虑提取
- 配置优于代码，约定优于配置
- 删除代码比添加代码更有价值

**理由**: 简洁是实现"超轻量级"目标的核心手段。每增加一个概念都增加认知负担和维护成本。作为个人AI助手，系统需要在资源受限的环境下稳定运行。

### V. 测试 (Testing)

改动必须有测试覆盖，现有测试必须保持意义。

- 新功能必须伴随测试用例
- Bug修复必须先有失败的测试
- 测试名称必须描述被验证的行为
- 测试必须可独立运行，无外部依赖
- 破坏现有测试的改动需要明确理由和更新

**理由**: 测试是重构和演进的安全网。没有测试的代码是遗留代码。测试文档化了预期行为，防止回归。

## 渠道与交互 (Channels & Interaction)

helloclaw 是一个**类 OpenClaw 的个人 AI 助手**，支持多种交互渠道和工具能力。

### 交互渠道

用户可以通过以下渠道与助手交互：

- **CLI**: 命令行界面，支持单次查询和交互模式
- **Gateway**: 网关服务，支持 Telegram、Discord、WhatsApp、QQ、钉钉、企业微信、飞书、LINE 等渠道
- **API**: 可编程接口，供第三方集成

**设计原则**:

- 所有渠道共享相同的 Agent 核心逻辑
- 渠道适配器负责协议转换，不包含业务逻辑
- 消息格式在渠道层标准化后传递给核心

### 工具能力

助手具备以下核心工具能力：

- **命令执行**: 执行 shell 命令
- **定时任务**: 支持一次性提醒和周期性任务
- **子代理 (SubAgent)**: 创建独立的子代理处理异步任务
- **记忆管理**: 长期记忆和会话管理

### 安全沙箱

工具执行默认受限：

- 文件操作限制在工作区内
- 危险命令被阻止（rm -rf、磁盘操作等）
- 可通过配置放宽限制，但需明确风险

**理由**: 个人AI助手的核心价值在于多渠道可达性和工具能力。用户应该能够随时随地通过最方便的渠道获取帮助，同时工具能力必须在安全边界内运行。

## Governance

本宪法优先于所有其他实践文档。修订必须：

1. 在 `.specify/memory/constitution.md` 中记录变更
2. 更新版本号遵循语义化版本规则
3. 评估对现有代码和模板的影响
4. 在Sync Impact Report中记录所有受影响的文件

合规检查：

- 所有PR/代码审查必须验证是否符合原则
- 引入复杂度必须在plan.md的Complexity Tracking表中说明理由
- 使用 `docs/agent-context.md` 获取运行时开发指导

**Version**: 1.1.0 | **Ratified**: 2026-03-12 | **Last Amended**: 2026-03-13