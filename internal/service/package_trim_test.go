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

func TestPackageRecipientFilterTrimsStoredName(t *testing.T) {

	s := serviceForRegression(t)
	if _, err := s.CreatePackage(model.Package{Code: "PKG-008", Recipient: "  Chen Wei  ", Phone: "10010", Weight: 1}); err != nil {
		t.Fatalf("create: %v", err)
	}
	items, total, err := s.ListPackages(model.PackageFilter{Recipient: "chen"}, 1, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 1 || items[0].Recipient != "Chen Wei" {
		t.Fatalf("recipient filter should match trimmed stored name, total=%d items=%#v", total, items)
	}

}
