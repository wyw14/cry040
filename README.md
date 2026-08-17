# 代码质量规则配置与离线执行平台

平台允许维护者在不修改检测引擎源码的前提下管理正则、结构标记和文本窗口规则，完成草稿验证、模拟命中、审批发布、依赖冲突、版本回滚、受控样例扫描、命中处置及回归差异。扫描器只读本地解包文件，不执行上传代码，也不访问网络。

复制 `.env.example`，执行 `migrations/001_rules.sql` 和 `scripts/seed.sql`，随后运行 `go run ./cmd/server`；或使用 `docker compose up --build`。规则发布接口是 `POST /api/v1/rule-sets/publish`。只有 approved 规则在语法和所有夹具预期均通过时才能变为 published，依赖环会被拒绝。

`internal/domain` 定义规则、任务状态和多重命中回归；`internal/application` 实现不可越界、不可跟随符号链接的纯读取扫描；`internal/repository` 提供乐观版本与 pgx 入口；`internal/platform` 对压缩包路径、链接和解压总量进行校验。Vue 页面包括规则库、编辑器、扫描、命中、回归、历史和审计。

实际执行过 `go test ./...`、`go test -race ./...`、`go vet ./...`。前端验证为 `cd web && npm ci && npm test && npm run build`。服务提供 `/healthz` 和 `/readyz`，错误响应含稳定 code、message 与 request_id。
