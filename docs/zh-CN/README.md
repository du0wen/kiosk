# Kiosk v2 文档索引

[English](../README.md)

本目录维护 Kiosk v2 的**唯一权威活文档（Living Docs）**。所有设计演进直接原地更新对应编号文档，避免堆叠过期的历史设计稿与计划文件。

## 顺序导航

| 编号 | 文档 | 核心内容 |
|---|---|---|
| **00** | [00-架构总览.md](00-架构总览.md) | 重构目标、四组件边界、目录与包依赖规则、双源安全隔离、CLI 平滑过渡 |
| **01** | [01-认证与权限.md](01-认证与权限.md) | `__Host-` Session、OAuth2/OIDC、CLI 授权码+PKCE 登录流、`kiosk_api_` Token 与 RBAC |
| **02** | [02-数据模型与存储.md](02-数据模型与存储.md) | PostgreSQL 20 表基线、UUIDv7 与 `timestamptz` 规范、`page_content` 寻址与多存储后端 |
| **03** | [03-API与MCP契约.md](03-API与MCP契约.md) | OpenAPI `3.0.3` 全量端点分组、统一错误码、`/v` 与 `/p` 边界、`POST /mcp` 协议 |
| **04** | [04-配置与部署运维.md](04-配置与部署运维.md) | 环境变量、`kiosk.config.json`、Docker Compose 与可选 `render` 容器 |
| **05** | [05-测试与验证.md](05-测试与验证.md) | TDD 规范、包边界校验、OpenAPI 契约测试、Postgres 迁移集成测试与 CLI 黑盒回归 |
| **06** | [06-发布与版本维护.md](06-发布与版本维护.md) | GoReleaser 双二进制构建、Docker 镜像、语义化版本与未来按组件拆仓策略 |
| **07** | [07-架构决策记录.md](07-架构决策记录.md) | 轻量 ADR：记录关键技术取舍的背景、结论与原因 |
| **08** | [08-路线图与任务看板.md](08-路线图与任务看板.md) | Phase 0–4 里程碑与 `TODO` / `IN PROGRESS` / `DONE` 进度看板 |
| **09** | [09-UI与样式规范.md](09-UI与样式规范.md) | Claude 风格温润编辑系色彩、衬线排印、组件收敛与零中英混排规范 |

## 仓库根目录协同文档

- [CHANGELOG.md](../../CHANGELOG.md) — 版本发布与阶段变更记录
- [CONTRIBUTING.md](../../CONTRIBUTING.zh-CN.md) — 开发环境、工作流与提交规范
- [AGENTS.md](../../AGENTS.md) — 自动化 Agent 与协作者硬性工程约束
