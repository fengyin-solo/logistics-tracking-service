package service

import (
	"sort"
	"time"

	"logistics/internal/model"
	"logistics/pkg/idgen"
)

// CreatePackage 创建包裹。
func (s *Service) CreatePackage(input model.Package) (*model.Package, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Package{
		ID:        input.ID,
		Code:      input.Code,
		Recipient: input.Recipient,
		Phone:     input.Phone,
		Weight:    input.Weight,
		Status:    input.Status,
		CreatedAt: input.CreatedAt,
		UpdatedAt: input.UpdatedAt,
	}
	if err := s.store.CreatePackage(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListPackages 分页查询包裹。
func (s *Service) ListPackages(filter model.PackageFilter, page, size int) ([]*model.Package, int, error) {
	all := s.store.ListPackages()
	matched := make([]*model.Package, 0, len(all))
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
		return []*model.Package{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetPackage 按 ID 查询包裹。
func (s *Service) GetPackage(id string) (*model.Package, error) {
	return s.store.GetPackage(id)
}

// UpdatePackage 更新包裹可编辑字段。
func (s *Service) UpdatePackage(id string, patch model.Package) (*model.Package, error) {
	exist, err := s.store.GetPackage(id)
	if err != nil {
		return nil, err
	}
	exist.Code = patch.Code
	exist.Recipient = patch.Recipient
	exist.Phone = patch.Phone
	exist.Weight = patch.Weight
	exist.Status = patch.Status
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdatePackage(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeletePackage 删除包裹。
func (s *Service) DeletePackage(id string) error {
	return s.store.DeletePackage(id)
}
