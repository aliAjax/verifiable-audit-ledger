# Bug

指标快照暴露内部 map，追加路径会把外部修改、过期序列和失败请求写回当前指标。

## 触发方式

```bash
go test ./metrichotel -race -run '^TestConcurrentMetricSnapshotsAreDetached$' -count=1
```

## 错误信息

```text
--- FAIL: TestConcurrentMetricSnapshotsAreDetached (0.00s)
    metric_test.go:18: snapshot escaped
```
