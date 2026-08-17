# Bug

规则冲突预览无法识别适用语言仅大小写不同的重复 Regex 规则，首版规则集发布也不会拒绝这组重复规则。

# 触发方式

在两个不同 ID 的规则中使用相同 Regex Pattern（例如 `TODO\\(`），把适用语言分别填写为 `Go` 与 `go`，调用冲突预览接口，再提交首版规则集发布。

# 错误信息

验收命令 `go test ./internal/... -run '^TestRuleConflictPipeline' -count=20` 在初始环境失败：预览返回 `{"conflicts":[]}`，发布返回 HTTP 200 `{"published":2}`，而不是冲突提示。
