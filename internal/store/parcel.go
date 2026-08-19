package store

import (
	"logistics/internal/model"
)

func (s *MemoryStore) CreatePackage(e *model.Package) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.parcel {
		if exist.Code == e.Code {
			return ErrConflict
		}
	}
	s.parcel[e.ID] = e
	return nil
}
func (s *MemoryStore) GetPackage(id string) (*model.Package, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.parcel[id]
	if !ok {
		return nil, ErrNotFound
	}
	copy := *e
	return &copy, nil
}
func (s *MemoryStore) GetPackageByCode(v string) (*model.Package, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.parcel {
		if e.Code == v {
			copy := *e
			return &copy, nil
		}
	}
	return nil, ErrNotFound
}
func (s *MemoryStore) ListPackages() []*model.Package {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Package, 0, len(s.parcel))
	for _, e := range s.parcel {
		copy := *e
		list = append(list, &copy)
	}
	return list
}
func (s *MemoryStore) UpdatePackage(e *model.Package) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.parcel[e.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.parcel {
		if exist.ID != e.ID && exist.Code == e.Code {
			return ErrConflict
		}
	}
	s.parcel[e.ID] = e
	return nil
}
func (s *MemoryStore) DeletePackage(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.parcel[id]; !ok {
		return ErrNotFound
	}
	delete(s.parcel, id)
	return nil
}
