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
// 采用部分更新语义：仅合并本次提交的非空字段，未提供的字段保持原值，
// 避免只改运单号等场景下把已揽收等状态退回 created。
func (s *Service) UpdateWaybill(id string, patch model.Waybill) (*model.Waybill, error) {
	exist, err := s.store.GetWaybill(id)
	if err != nil {
		return nil, err
	}
	if patch.Number != "" {
		exist.Number = patch.Number
	}
	if patch.OriginStationID != "" {
		exist.OriginStationID = patch.OriginStationID
	}
	if patch.DestStationID != "" {
		exist.DestStationID = patch.DestStationID
	}
	if patch.PackageID != "" {
		exist.PackageID = patch.PackageID
	}
	if patch.Status != "" {
		exist.Status = patch.Status
	}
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
