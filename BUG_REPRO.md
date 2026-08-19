# BUG_REPRO

## Bug
线上看签收轨迹有点怪，运单到 delivered 以后，最后一条轨迹还挂在始发网点。代码就在当前目录，测试一跑就能看到。麻烦把这个签收网点记错的问题修好。

## Trigger
Run `go test -run '^TestDeliveredTransitionRecordsDestinationStation$' -count=1 ./internal/service` from the repository root.

## Error
delivered event should be recorded at destination hub-b
