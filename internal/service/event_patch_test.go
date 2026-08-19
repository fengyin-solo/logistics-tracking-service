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

func TestTrackingEventUpdateKeepsWaybillWhenPatchOmitsID(t *testing.T) {

	s := serviceForRegression(t)
	wb, err := s.CreateWaybill(model.Waybill{Number: "WB-EVENT-009", OriginStationID: "a", DestStationID: "b"})
	if err != nil {
		t.Fatalf("create waybill: %v", err)
	}
	ev, err := s.CreateTrackingEvent(model.TrackingEvent{WaybillID: wb.ID, Station: "a", EventType: "picked_up"})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}
	got, err := s.UpdateTrackingEvent(ev.ID, model.TrackingEvent{Station: "b", EventType: "in_transit", Description: "moved"})
	if err != nil {
		t.Fatalf("update event: %v", err)
	}
	if got.WaybillID != wb.ID {
		t.Fatalf("event update should keep waybill id, got %q", got.WaybillID)
	}

}
