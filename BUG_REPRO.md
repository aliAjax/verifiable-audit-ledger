# Bug

事务失败后的 commit、rollback 和业务错误顺序失真，完整性扫描加载错误也无法保留原始错误链。

## 触发方式

```bash
go test ./rollbackfoxtrot -run '^TestRollbackKeepsScanFailure$' -count=1
```

## 错误信息

```text
--- FAIL: TestRollbackKeepsScanFailure (0.00s)
    cleanup_test.go:17: transaction errors not joined: rollback failed
    cleanup_test.go:24: cleanup inherited cancellation: context canceled
    cleanup_test.go:38: err=context canceled c=1 r=1
```
