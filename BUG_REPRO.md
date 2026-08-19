# BUG_REPRO

## Bug
包裹列表查出来后，我这边只是改了返回数组里的收件人，再查详情居然也变了。文件先不要改，代码就在当前目录，帮我查清楚为啥列表会把数据串进去。

## Trigger
Run `go test ./internal/service -run '^TestPackageListDoesNotLeakReturnedPointers$' -count=1` from the repository root.

## Error
list result leaked a store pointer
