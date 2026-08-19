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

func TestUpdateWaybillKeepsStatusWhenPatchOmitsStatus(t *testing.T) {

	s := serviceForRegression(t)
	wb, err := s.CreateWaybill(model.Waybill{Number: "WB-PATCH-003", OriginStationID: "a", DestStationID: "b"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.TransitionWaybill(wb.ID, "picked_up"); err != nil {
		t.Fatalf("transition: %v", err)
	}
	got, err := s.UpdateWaybill(wb.ID, model.Waybill{Number: "WB-PATCH-003-A", OriginStationID: "a", DestStationID: "b"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if got.Status != "picked_up" {
		t.Fatalf("status should stay picked_up when update body omits status, got %q", got.Status)
	}

}
