# BUG_REPRO

## Bug
分页参数 size 传成 0 的时候，运单列表直接空了，但总数又是有的，看着很别扭。不要改代码，帮我把这个分页表现查明白。

## Trigger
Run `go test ./internal/service -run '^TestWaybillPaginationRejectsZeroSize$' -count=1` from the repository root.

## Error
zero page size should fall back
