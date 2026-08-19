# BUG_REPRO

## Bug
网点工作量报表少了一行，刚建好的空闲网点完全不显示。先别动文件，项目能直接跑，帮我定位下这个统计漏行是怎么来的。

## Trigger
Run `go test ./internal/service -run '^TestStationWorkloadsIncludeIdleStation$' -count=1` from the repository root.

## Error
idle station should still appear
