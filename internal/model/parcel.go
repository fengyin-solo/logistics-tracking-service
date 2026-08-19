package model

import (
	"strings"
	"time"
)

// Package 包裹领域模型。
type Package struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Recipient string    `json:"recipient"`
	Phone     string    `json:"phone"`
	Weight    float64   `json:"weight"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Package) Validate() error {
	e.Code = strings.TrimSpace(e.Code)
	if e.Code == "" {
		return NewValidationError("code", "包裹编号不能为空")
	}
	e.Recipient = strings.TrimSpace(e.Recipient)
	if e.Recipient == "" {
		return NewValidationError("recipient", "收件人不能为空")
	}
	e.Phone = strings.TrimSpace(e.Phone)
	if e.Phone == "" {
		return NewValidationError("phone", "联系电话不能为空")
	}
	if e.Weight < 0 {
		return NewValidationError("weight", "重量(kg)不能为负")
	}
	e.Status = strings.TrimSpace(e.Status)
	if e.Status == "" {
		e.Status = "pending"
	}
	if e.Status != "pending" && e.Status != "shipped" && e.Status != "delivered" {
		return NewValidationError("status", "状态取值不合法")
	}
	return nil
}

// PackageFilter 查询过滤条件。
type PackageFilter struct {
	Code      string
	Recipient string
	Status    string
}

// Match 判断实体是否命中过滤条件。
func (f PackageFilter) Match(e *Package) bool {
	if f.Code != "" && e.Code != f.Code {
		return false
	}
	if f.Recipient != "" {
		k := strings.ToLower(strings.TrimSpace(f.Recipient))
		if k != "" && !strings.Contains(strings.ToLower(e.Recipient), k) {
			return false
		}
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
