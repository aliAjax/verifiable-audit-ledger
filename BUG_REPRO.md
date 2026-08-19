# Bug

HTTP 请求进入追加服务后丢失父 context 的值、取消和 deadline，请求 ID 也无法跨层读取。

## 触发方式

```bash
go test ./requestbravo -run '^TestRequestAndAppendContextLifecycle$' -count=1
```

## 错误信息

```text
--- FAIL: TestRequestAndAppendContextLifecycle (0.00s)
    context_test.go:57: request id lost: ""
```
