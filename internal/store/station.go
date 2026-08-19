package store

import (
	"logistics/internal/model"
)

func (s *MemoryStore) CreateStation(e *model.Station) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.station {
		if exist.Name == e.Name {
			return ErrConflict
		}
	}
	s.station[e.ID] = e
	return nil
}
func (s *MemoryStore) GetStation(id string) (*model.Station, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.station[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) GetStationByName(v string) (*model.Station, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.station {
		if e.Name == v {
			return e, nil
		}
	}
	return nil, ErrNotFound
}
func (s *MemoryStore) ListStations() []*model.Station {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Station, 0, len(s.station))
	for _, e := range s.station {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateStation(e *model.Station) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.station[e.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.station {
		if exist.ID != e.ID && exist.Name == e.Name {
			return ErrConflict
		}
	}
	s.station[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteStation(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.station[id]; !ok {
		return ErrNotFound
	}
	delete(s.station, id)
	return nil
}
