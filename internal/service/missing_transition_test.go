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

func TestUnknownWaybillTransitionReturnsNotFound(t *testing.T) {

	s := serviceForRegression(t)
	_, err := s.TransitionWaybill("missing-waybill", model.WaybillStatusPickedUp)
	if err == nil {
		t.Fatal("expected missing waybill error")
	}
	if err != store.ErrNotFound {
		t.Fatalf("missing transition should return store.ErrNotFound, got %v", err)
	}

}
