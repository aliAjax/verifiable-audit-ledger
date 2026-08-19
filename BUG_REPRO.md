# Bug

健康检查复用旧 context 和旧状态，公开 ready 探针还会脱离请求取消并用空队列遮住数据库故障。

## 触发方式

```bash
go test ./healthindia -run '^TestHealthRunsUseFreshContextAndEvidence$' -count=1
```

## 错误信息

```text
--- FAIL: TestHealthRunsUseFreshContextAndEvidence (0.00s)
    health_test.go:43: cancelled=[{Name:database Healthy:true Message: Duration:42ns}]
```
