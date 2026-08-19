package store

import (
	"logistics/internal/model"
)

func (s *MemoryStore) CreateTrackingEvent(e *model.TrackingEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	copy := *e
	s.trackingevent[e.ID] = &copy
	return nil
}
func (s *MemoryStore) GetTrackingEvent(id string) (*model.TrackingEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.trackingevent[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListTrackingEvents() []*model.TrackingEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.TrackingEvent, 0, len(s.trackingevent))
	for _, e := range s.trackingevent {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateTrackingEvent(e *model.TrackingEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.trackingevent[e.ID]; !ok {
		return ErrNotFound
	}
	copy := *e
	s.trackingevent[e.ID] = &copy
	return nil
}
func (s *MemoryStore) DeleteTrackingEvent(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.trackingevent[id]; !ok {
		return ErrNotFound
	}
	delete(s.trackingevent, id)
	return nil
}
