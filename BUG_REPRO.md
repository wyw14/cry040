# Bug 是什么

重复命中从扫描、差异比较、汇总到导出均被按集合去重，多重夹具的缺失数量被低报。

# 如何触发

在 Bug 分支运行 `go test ./internal/... -run '^TestRegressionMultiplicityPipeline' -count=20`。

# 错误信息

领域差异得到 `missing=[] unexpected=[]`，扫描仅保留一条 Finding，汇总显示 `MissingCount:0`，导出报告 `duplicate report rows lost`。
