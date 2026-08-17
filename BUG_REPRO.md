# Bug 是什么

受控样例扫描和 ZIP 校验会接受父目录逃逸、反斜杠逃逸及符号链接，并按压缩体积而非未压缩体积判断上限。

# 如何触发

在 Bug 分支运行 `go test ./internal/... -run '^TestSamplePathSafetyPipeline' -count=20`。

# 错误信息

扫描器对 symlink 和 parent escape 返回 `err=<nil>`；归档校验报告 `unsafe archive entry accepted: "../escape.go"`，路径策略报告 `filesystem symlink accepted`。
