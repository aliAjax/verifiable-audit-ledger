# Bug

Merkle root、proof 构建和验证会修改调用方提供的叶子、路径与根哈希缓冲区。

## 触发方式

```bash
go test ./proofecho -run '^TestProofBytesHoldStill$' -count=1
```

## 错误信息

```text
--- FAIL: TestProofBytesHoldStill (0.00s)
    proof_test.go:27: leaf 0 changed
```
