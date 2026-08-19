# Bug

账本仓储包装领域错误后 sentinel 身份丢失，平台层无法把包装错误映射为对应 HTTP 状态。

## 触发方式

```bash
go test ./sentinelcharlie -run '^TestLedgerSentinelCrossLayerMapping$' -count=1
```

## 错误信息

```text
--- FAIL: TestLedgerSentinelCrossLayerMapping (0.00s)
    error_test.go:15: sentinel lost: postgres ledger operation: not found
```
