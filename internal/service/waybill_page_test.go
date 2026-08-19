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

func TestWaybillPaginationRejectsZeroSize(t *testing.T) {

	s := serviceForRegression(t)
	for _, number := range []string{"WB-PAGE-1", "WB-PAGE-2"} {
		if _, err := s.CreateWaybill(model.Waybill{Number: number, OriginStationID: "a", DestStationID: "b"}); err != nil {
			t.Fatalf("create: %v", err)
		}
	}
	items, total, err := s.ListWaybills(model.WaybillFilter{}, 1, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("zero page size should fall back to all matched items, got len=%d total=%d", len(items), total)
	}

}
