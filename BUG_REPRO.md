# Bug

导出任务的 retrying、running、succeeded 与 failed 状态在恢复、查询和队列判断中不一致。

## 触发方式

```bash
go test ./stategolf -run '^TestExportRecoveryReachesTerminal$' -count=1
```

## 错误信息

```text
--- FAIL: TestExportRecoveryReachesTerminal (0.00s)
    state_test.go:12: retrying job vanished
```
