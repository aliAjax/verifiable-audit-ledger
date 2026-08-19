# Bug

并发导出分片会在结果尚未全部返回时关闭通道，错误链和中断任务的领取状态也会丢失。

## 触发方式

```bash
go test -race ./shardalpha -run '^TestWorkerBarrierCompletion$' -count=1
```

## 错误信息

```text
WARNING: DATA RACE
--- FAIL: TestWorkerBarrierCompletion
    export_test.go:31: shard error chain lost: shard 1: storage
panic: send on closed channel
```
