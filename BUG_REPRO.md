# Bug

请求取消后 advisory unlock 与后台幂等清理继续使用 canceled context，解锁失败还会覆盖业务错误。

## 触发方式

```bash
go test -count=1 -race ./unlockjuliet -run '^TestUnlockUsesCleanupContextAfterCancellation$'
```

## 错误信息

```text
--- FAIL: TestUnlockUsesCleanupContextAfterCancellation (0.00s)
    unlock_test.go:18: unlock context inherited cancellation: context canceled
```
