# BUG_REPRO

## Bug
包裹收件人带空格保存后，用小写名字搜不到，我以为接口会自己规整。文件先别改，帮我看看过滤这块哪里不对。

## Trigger
Run `go test ./internal/service -run '^TestPackageRecipientFilterTrimsStoredName$' -count=1` from the repository root.

## Error
recipient filter should match trimmed stored name
