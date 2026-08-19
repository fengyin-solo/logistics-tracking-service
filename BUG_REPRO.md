# BUG_REPRO

## Bug
不存在的运单做状态流转时，返回像参数错了，不像找不到记录。先别改代码，帮我查一下这个错误类型为什么变了。

## Trigger
Run `go test ./internal/service -run '^TestUnknownWaybillTransitionReturnsNotFound$' -count=1` from the repository root.

## Error
missing transition should return store.ErrNotFound
