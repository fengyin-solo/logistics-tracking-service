# BUG_REPRO

## Bug
我只想改运单号，结果已经揽收的单子状态又变回 created 了。当前目录就是服务代码，帮我修好这个部分更新会退状态的问题。

## Trigger
Run `go test ./internal/./service -run=^TestUpdateWaybillKeepsStatusWhenPatchOmitsStatus$ -count=1` from the repository root.

## Error
status should stay picked_up
