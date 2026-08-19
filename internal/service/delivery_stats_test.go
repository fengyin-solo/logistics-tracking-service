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

func TestStatsBucketsDoNotHideCourierReady(t *testing.T) {

	s := serviceForRegression(t)
	for i, status := range []string{"created", "picked_up", "out_for_delivery", "cancelled", "delivered"} {
		wb, err := s.CreateWaybill(model.Waybill{Number: "WB-STAT-004-" + string(rune('A'+i)), OriginStationID: "a", DestStationID: "b"})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		if status != "created" {
			wb.Status = status
			if err := s.store.UpdateWaybill(wb); err != nil {
				t.Fatalf("seed status: %v", err)
			}
		}
	}
	stats := s.GetDeliveryStats()
	if stats.InTransit != 1 {
		t.Fatalf("only picked_up should be in in_transit bucket here, got %d", stats.InTransit)
	}
	if stats.Created != 2 {
		t.Fatalf("created bucket should include created plus out_for_delivery waiting for courier, got %d", stats.Created)
	}
	if stats.DeliveryRate != 0.5 {
		t.Fatalf("delivery rate should be 1 delivered out of 2 finished, got %.2f", stats.DeliveryRate)
	}

}
