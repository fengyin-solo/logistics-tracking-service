# BUG_REPRO

## Bug
轨迹备注更新时没带 waybill_id，接口就报运单ID不能为空了。先不要修改代码，帮我确认这个部分更新为什么会丢运单。

## Trigger
Run `go test ./internal/service -run '^TestTrackingEventUpdateKeepsWaybillWhenPatchOmitsID$' -count=1` from the repository root.

## Error
event update should keep waybill id
