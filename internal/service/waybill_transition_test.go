package service

import (
	"testing"

	"logistics/internal/config"
	"logistics/internal/model"
	"logistics/internal/store"
	"logistics/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestService_Waybill_TransitionCreatesEvent(t *testing.T) {
	s := newTestService()
	wb, err := s.CreateWaybill(model.Waybill{Number: "WB001", OriginStationID: "A", DestStationID: "B"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.TransitionWaybill(wb.ID, "picked_up"); err != nil {
		t.Fatalf("transition: %v", err)
	}
	items, total, _ := s.ListTrackingEvents(model.TrackingEventFilter{WaybillID: wb.ID}, 1, 10)
	if total != 1 || items[0].EventType != "picked_up" {
		t.Fatalf("expect 1 tracking event, got total=%d", total)
	}
	if _, err := s.TransitionWaybill(wb.ID, "delivered"); err == nil {
		t.Fatal("expect invalid transition error")
	}
}
