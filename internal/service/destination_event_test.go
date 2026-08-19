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

func TestDeliveredTransitionRecordsDestinationStation(t *testing.T) {

	s := serviceForRegression(t)
	wb, err := s.CreateWaybill(model.Waybill{Number: "WB-DST-001", OriginStationID: "hub-a", DestStationID: "hub-b"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	for _, status := range []string{"picked_up", "in_transit", "out_for_delivery", "delivered"} {
		if _, err := s.TransitionWaybill(wb.ID, status); err != nil {
			t.Fatalf("transition %s: %v", status, err)
		}
	}
	items, total, err := s.ListTrackingEvents(model.TrackingEventFilter{WaybillID: wb.ID}, 1, 10)
	if err != nil {
		t.Fatalf("list events: %v", err)
	}
	if total != 4 {
		t.Fatalf("expected 4 events, got %d", total)
	}
	if got := items[0].Station; got != "hub-b" {
		t.Fatalf("delivered event should be recorded at destination hub-b, got %q", got)
	}

}
