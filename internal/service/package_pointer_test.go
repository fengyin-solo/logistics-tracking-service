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

func TestPackageListDoesNotLeakReturnedPointers(t *testing.T) {

	s := serviceForRegression(t)
	p, err := s.CreatePackage(model.Package{Code: "PKG-005", Recipient: "Li", Phone: "10086", Weight: 2})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	items, _, err := s.ListPackages(model.PackageFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	items[0].Recipient = "changed outside store"
	again, err := s.GetPackage(p.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if again.Recipient != "Li" {
		t.Fatalf("list result leaked a store pointer, recipient became %q", again.Recipient)
	}

}
