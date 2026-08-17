# Bug 是什么

运行中扫描的取消信号在 runner 和扫描器之间断开，任务的 cancelling 状态会被 Complete 覆盖成 succeeded。

# 如何触发

在 Bug 分支运行 `go test ./internal/... -run '^TestCancellationTerminalPipeline' -count=20`。

# 错误信息

扫描器和 runner 都返回 `err=<nil>`，领域断言报告 `cancelled job became succeeded`。
