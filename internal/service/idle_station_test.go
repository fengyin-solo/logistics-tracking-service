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

func TestStationWorkloadsIncludeIdleStation(t *testing.T) {

	s := serviceForRegression(t)
	idle, err := s.CreateStation(model.Station{Name: "idle-hub", City: "Shanghai", Address: "road 1"})
	if err != nil {
		t.Fatalf("create station: %v", err)
	}
	result := s.GetStationWorkloads()
	for _, row := range result {
		if row.StationID == idle.ID && row.Outgoing == 0 && row.Incoming == 0 {
			return
		}
	}
	t.Fatalf("idle station should still appear in workload report: %#v", result)

}
