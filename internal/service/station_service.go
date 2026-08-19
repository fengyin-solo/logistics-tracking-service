package service

import (
	"sort"
	"time"

	"logistics/internal/model"
	"logistics/pkg/idgen"
)

// CreateStation 创建网点。
func (s *Service) CreateStation(input model.Station) (*model.Station, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Station{
		Name:    input.Name,
		City:    input.City,
		Address: input.Address,
		Status:  input.Status,
	}
	if err := s.store.CreateStation(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListStations 分页查询网点。
func (s *Service) ListStations(filter model.StationFilter, page, size int) ([]*model.Station, int, error) {
	all := s.store.ListStations()
	matched := make([]*model.Station, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Station{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetStation 按 ID 查询网点。
func (s *Service) GetStation(id string) (*model.Station, error) {
	return s.store.GetStation(id)
}

// UpdateStation 更新网点可编辑字段。
func (s *Service) UpdateStation(id string, patch model.Station) (*model.Station, error) {
	exist, err := s.store.GetStation(id)
	if err != nil {
		return nil, err
	}
	exist.Name = patch.Name
	exist.City = patch.City
	exist.Address = patch.Address
	exist.Status = patch.Status
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateStation(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteStation 删除网点。
func (s *Service) DeleteStation(id string) error {
	return s.store.DeleteStation(id)
}
