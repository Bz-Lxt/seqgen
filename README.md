# seqgen

进程内单调序号发生器。第一个 Next 返回起始值，Reset 不得把序号往回调。

```go
g := seqgen.New(10)
n := g.Next()
_ = g.Peek()
```

演示命令：

```bash
go run ./cmd/seqgen 5
```
