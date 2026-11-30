# 参与 Kiosk v2 开发

[English](CONTRIBUTING.md)

感谢参与 Kiosk v2 开发！提交代码前请先阅读本文档与 [docs/zh-CN/README.md](docs/zh-CN/README.md)。

## 1. 本地环境要求

- **Go**：`1.26+`
- **PostgreSQL**：`16+`（可通过 `docker compose -f deploy/docker-compose.yml up -d postgres` 启动）
- **Node.js / pnpm**（按需）：仅在开发 `apps/web/` SPA 或可选 `apps/render/` 服务时需要

## 2. 架构与包边界铁律

1. **禁止跨端内部引用**：`cmd/kiosk`、`internal/cli`、`pkg/client` **严禁**引用 `internal/server/...`。提交前必须通过 `make check-boundaries`。
2. **服务端单向分层**：`internal/server/service/` 承载无 HTTP 依赖的核心业务用例；`api/`、`mcp/`、`serving/` 仅做协议适配并单向依赖 `service/`，禁止三者互相 import。
3. **前端零私有通道**：`apps/web/` 只能调用 `api/openapi.yaml` 定义的公开接口与标准浏览器登录流。
4. **双源隔离与可选渲染**：严守 `APP_ORIGIN`（`__Host-` Cookie）与 `SERVE_ORIGIN`（0 Cookie、严格 CSP）隔离；无 `RENDER_SERVICE_URL` 时核心功能必须完整可用。

## 3. 开发工作流（轻量对齐 + TDD）

1. **先对齐方案**：非平凡改动先明确涉及模块、接口/表结构影响与测试点，不在仓库中堆积按日期命名的临时设计或计划文件。
2. **TDD 先行**：先编写失败测试（Red），再编写最小实现使其通过（Green），保持代码 DRY 与 YAGNI。
3. **同步活文档**：
   - 涉及架构、契约、表结构或配置变更时，直接原地更新 `docs/zh-CN/00~06-*.md`；
   - 关键技术取舍追加一条极简记录到 [docs/zh-CN/07-架构决策记录.md](docs/zh-CN/07-架构决策记录.md)；
   - 任务进度更新至 [docs/zh-CN/08-路线图与任务看板.md](docs/zh-CN/08-路线图与任务看板.md)，重要节点记入 [CHANGELOG.md](CHANGELOG.md)。

## 4. 提交前必跑检查

```bash
make test
make vet
make check-boundaries
make build
```

- 提交信息遵循简洁清晰的约定式说明（如 `feat(db): ...`、`fix(api): ...`），**严禁包含任何 AI 署名或生成标记**（如 `Co-Authored-By`、`Generated with...`）。
