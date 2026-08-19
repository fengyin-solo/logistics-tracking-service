# BUG_REPRO

## Bug
客服那边按运单查轨迹时顺序是倒着的，先看到派送再看到揽收，很容易误会。项目能直接跑，你帮我把单个运单的轨迹顺序修一下。

## Trigger
Run `cd internal && go test -count=1 -run=^TestTrackingEventsStayInTravelOrder$ ./service` from the repository root.

## Error
events should keep travel order
