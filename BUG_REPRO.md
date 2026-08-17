# Bug 是什么

夹具实际命中数与 Expected 不一致时，领域、批量服务、仓储和 HTTP 发布链路仍接受规则并持久化。

# 如何触发

在 Bug 分支运行 `go test ./internal/... -run '^TestFixturePublicationPipeline' -count=20`。

# 错误信息

`publish err=<nil> state=published version=1`；HTTP 返回 `status=200 body={"published":1}`，并出现 `repository persisted a rule set with mismatched fixtures`。
