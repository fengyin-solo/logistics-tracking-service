package service

import (
	"sort"
	"time"

	"logistics/internal/model"
	"logistics/pkg/idgen"
)

// CreateWaybill 创建运单。
func (s *Service) CreateWaybill(input model.Waybill) (*model.Waybill, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Waybill{
		ID:              input.ID,
		Number:          input.Number,
		OriginStationID: input.OriginStationID,
		DestStationID:   input.DestStationID,
		PackageID:       input.PackageID,
		Status:          input.Status,
		CreatedAt:       input.CreatedAt,
		UpdatedAt:       input.UpdatedAt,
	}
	if err := s.store.CreateWaybill(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListWaybills 分页查询运单。
func (s *Service) ListWaybills(filter model.WaybillFilter, page, size int) ([]*model.Waybill, int, error) {
	if page < 1 {
		page = 1
	}
	all := s.store.ListWaybills()
	matched := make([]*model.Waybill, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	if size <= 0 || size > total {
		size = total
	}
	start := (page - 1) * size
	if start >= total {
		return []*model.Waybill{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetWaybill 按 ID 查询运单。
func (s *Service) GetWaybill(id string) (*model.Waybill, error) {
	return s.store.GetWaybill(id)
}

// UpdateWaybill 更新运单可编辑字段。
func (s *Service) UpdateWaybill(id string, patch model.Waybill) (*model.Waybill, error) {
	exist, err := s.store.GetWaybill(id)
	if err != nil {
		return nil, err
	}
	exist.Number = patch.Number
	exist.OriginStationID = patch.OriginStationID
	exist.DestStationID = patch.DestStationID
	exist.PackageID = patch.PackageID
	exist.Status = patch.Status
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateWaybill(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteWaybill 删除运单。
func (s *Service) DeleteWaybill(id string) error {
	return s.store.DeleteWaybill(id)
}
