# BUG_REPRO

## Bug
统计页的在途数不太对，派送中的单子也被塞进在途桶里了，运营看板会偏高。你直接在这个项目里处理下，把送达统计修准。

## Trigger
Run `cd ././internal/ && go test -run=^TestStatsBucketsDoNotHideCourierReady$ -count=1 ./service` from the repository root.

## Error
only picked_up should be in in_transit bucket
