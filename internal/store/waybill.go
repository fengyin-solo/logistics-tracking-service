package store

import (
	"logistics/internal/model"
)

func (s *MemoryStore) CreateWaybill(e *model.Waybill) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.waybill {
		if exist.Number == e.Number {
			return ErrConflict
		}
	}
	copy := *e
	s.waybill[e.ID] = &copy
	return nil
}
func (s *MemoryStore) GetWaybill(id string) (*model.Waybill, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.waybill[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) GetWaybillByNumber(v string) (*model.Waybill, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.waybill {
		if e.Number == v {
			return e, nil
		}
	}
	return nil, ErrNotFound
}
func (s *MemoryStore) ListWaybills() []*model.Waybill {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Waybill, 0, len(s.waybill))
	for _, e := range s.waybill {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateWaybill(e *model.Waybill) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.waybill[e.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.waybill {
		if exist.ID != e.ID && exist.Number == e.Number {
			return ErrConflict
		}
	}
	copy := *e
	s.waybill[e.ID] = &copy
	return nil
}
func (s *MemoryStore) DeleteWaybill(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.waybill[id]; !ok {
		return ErrNotFound
	}
	delete(s.waybill, id)
	return nil
}
