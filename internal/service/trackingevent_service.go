package service

import (
	"sort"
	"time"

	"logistics/internal/model"
	"logistics/pkg/idgen"
)

// CreateTrackingEvent 创建轨迹节点。
func (s *Service) CreateTrackingEvent(input model.TrackingEvent) (*model.TrackingEvent, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.TrackingEvent{
		ID:          input.ID,
		WaybillID:   input.WaybillID,
		Station:     input.Station,
		EventType:   input.EventType,
		Description: input.Description,
		CreatedAt:   input.CreatedAt,
		UpdatedAt:   input.UpdatedAt,
	}
	if err := s.store.CreateTrackingEvent(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListTrackingEvents 分页查询轨迹节点。
func (s *Service) ListTrackingEvents(filter model.TrackingEventFilter, page, size int) ([]*model.TrackingEvent, int, error) {
	all := s.store.ListTrackingEvents()
	matched := make([]*model.TrackingEvent, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.SliceStable(matched, func(i, j int) bool {
		return model.TrackingEventLess(matched[i], matched[j], filter.OldestFirst || filter.WaybillID != "")
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.TrackingEvent{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetTrackingEvent 按 ID 查询轨迹节点。
func (s *Service) GetTrackingEvent(id string) (*model.TrackingEvent, error) {
	return s.store.GetTrackingEvent(id)
}

// UpdateTrackingEvent 更新轨迹节点可编辑字段。
func (s *Service) UpdateTrackingEvent(id string, patch model.TrackingEvent) (*model.TrackingEvent, error) {
	exist, err := s.store.GetTrackingEvent(id)
	if err != nil {
		return nil, err
	}
	exist.WaybillID = patch.WaybillID
	exist.Station = patch.Station
	exist.EventType = patch.EventType
	exist.Description = patch.Description
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateTrackingEvent(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteTrackingEvent 删除轨迹节点。
func (s *Service) DeleteTrackingEvent(id string) error {
	return s.store.DeleteTrackingEvent(id)
}
