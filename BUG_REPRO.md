# Bug

缺省或残缺签名材料进入 checkpoint 签名流程时会触发 nil 解引用或无效密钥 panic。

## 触发方式

```bash
go test ./signerdelta -run '^TestSignerAbsenceAndInvalidMaterialAreSafe$' -count=1
```

## 错误信息

```text
--- FAIL: TestSignerAbsenceAndInvalidMaterialAreSafe (0.00s)
    signer_test.go:15: panic: runtime error: invalid memory address or nil pointer dereference
```
