package model

import (
	"strings"
	"time"
)

// Station 网点领域模型。
type Station struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	City      string    `json:"city"`
	Address   string    `json:"address"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Station) Validate() error {
	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" {
		return NewValidationError("name", "网点名称不能为空")
	}
	e.City = strings.TrimSpace(e.City)
	if e.City == "" {
		return NewValidationError("city", "城市不能为空")
	}
	e.Address = strings.TrimSpace(e.Address)
	e.Status = strings.TrimSpace(e.Status)
	if e.Status == "" {
		e.Status = "active"
	}
	if e.Status != "active" && e.Status != "inactive" {
		return NewValidationError("status", "状态取值不合法")
	}
	return nil
}

// StationFilter 查询过滤条件。
type StationFilter struct {
	Name   string
	City   string
	Status string
}

// Match 判断实体是否命中过滤条件。
func (f StationFilter) Match(e *Station) bool {
	if f.Name != "" {
		k := strings.ToLower(strings.TrimSpace(f.Name))
		if k != "" && !strings.Contains(strings.ToLower(e.Name), k) {
			return false
		}
	}
	if f.City != "" && e.City != f.City {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
