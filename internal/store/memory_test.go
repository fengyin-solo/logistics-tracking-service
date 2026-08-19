package store

import (
	"testing"

	"logistics/internal/model"
)

func TestMemoryStore_Station(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Station{ID: "id1", Name: "test", City: "test", Address: "test", Status: "active",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateStation(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetStation("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetStation("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListStations()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetStation("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateStation(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateStation(&model.Station{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteStation("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetStation("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Station_Unique(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Station{ID: "a", Name: "test", City: "test", Address: "test", Status: "active",}
	b := &model.Station{ID: "b", Name: "test", City: "test", Address: "test", Status: "active",}
	if err := s.CreateStation(a); err != nil {
		t.Fatalf("create a: %v", err)
	}
	if err := s.CreateStation(b); err != ErrConflict {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}
func TestMemoryStore_Package(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Package{ID: "id1", Code: "test", Recipient: "test", Phone: "test", Weight: 99.5, Status: "pending",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreatePackage(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetPackage("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetPackage("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListPackages()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetPackage("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdatePackage(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdatePackage(&model.Package{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeletePackage("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetPackage("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Package_Unique(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Package{ID: "a", Code: "test", Recipient: "test", Phone: "test", Weight: 99.5, Status: "pending",}
	b := &model.Package{ID: "b", Code: "test", Recipient: "test", Phone: "test", Weight: 99.5, Status: "pending",}
	if err := s.CreatePackage(a); err != nil {
		t.Fatalf("create a: %v", err)
	}
	if err := s.CreatePackage(b); err != ErrConflict {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}
func TestMemoryStore_Waybill(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Waybill{ID: "id1", Number: "test", OriginStationID: "test", DestStationID: "test", PackageID: "test", Status: "created",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateWaybill(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetWaybill("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetWaybill("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListWaybills()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetWaybill("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateWaybill(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateWaybill(&model.Waybill{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteWaybill("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetWaybill("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Waybill_Unique(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Waybill{ID: "a", Number: "test", OriginStationID: "test", DestStationID: "test", PackageID: "test", Status: "created",}
	b := &model.Waybill{ID: "b", Number: "test", OriginStationID: "test", DestStationID: "test", PackageID: "test", Status: "created",}
	if err := s.CreateWaybill(a); err != nil {
		t.Fatalf("create a: %v", err)
	}
	if err := s.CreateWaybill(b); err != ErrConflict {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}
func TestMemoryStore_TrackingEvent(t *testing.T) {
	s := NewMemoryStore()
	e := &model.TrackingEvent{ID: "id1", WaybillID: "test", Station: "test", EventType: "picked_up", Description: "test",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateTrackingEvent(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetTrackingEvent("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetTrackingEvent("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListTrackingEvents()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetTrackingEvent("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateTrackingEvent(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateTrackingEvent(&model.TrackingEvent{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteTrackingEvent("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetTrackingEvent("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
