package service

import (
	"testing"

	"logistics/internal/config"
	"logistics/internal/model"
	"logistics/internal/store"
	"logistics/pkg/logger"
)

func serviceForRegression(t *testing.T) *Service {
	t.Helper()
	return New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
}

func TestTrackingEventsStayInTravelOrder(t *testing.T) {

	s := serviceForRegression(t)
	wb, err := s.CreateWaybill(model.Waybill{Number: "WB-ORDER-002", OriginStationID: "start", DestStationID: "end"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	for _, status := range []string{"picked_up", "in_transit", "out_for_delivery"} {
		if _, err := s.TransitionWaybill(wb.ID, status); err != nil {
			t.Fatalf("transition %s: %v", status, err)
		}
	}
	items, total, err := s.ListTrackingEvents(model.TrackingEventFilter{WaybillID: wb.ID}, 1, 10)
	if err != nil {
		t.Fatalf("list events: %v", err)
	}
	if total != 3 {
		t.Fatalf("expected 3 events, got %d", total)
	}
	want := []string{"picked_up", "in_transit", "out_for_delivery"}
	for i, w := range want {
		if items[i].EventType != w {
			t.Fatalf("events should keep travel order %v, got index %d=%s", want, i, items[i].EventType)
		}
	}

}
