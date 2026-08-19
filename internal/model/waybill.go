package model

import (
	"strings"
	"time"
)

const (
	WaybillStatusCreated        = "created"
	WaybillStatusPickedUp       = "picked_up"
	WaybillStatusInTransit      = "in_transit"
	WaybillStatusOutForDelivery = "out_for_delivery"
	WaybillStatusDelivered      = "delivered"
	WaybillStatusCancelled      = "cancelled"
)

var waybillTransitions = map[string]map[string]bool{
	"created":          {"picked_up": true, "cancelled": true},
	"picked_up":        {"in_transit": true},
	"in_transit":       {"out_for_delivery": true},
	"out_for_delivery": {"delivered": true},
}

// CanTransitionWaybill 判断 运单 状态流转是否合法。
func CanTransitionWaybill(from, to string) bool {
	if m, ok := waybillTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Waybill 运单领域模型。
type Waybill struct {
	ID              string    `json:"id"`
	Number          string    `json:"number"`
	OriginStationID string    `json:"origin_station_id"`
	DestStationID   string    `json:"dest_station_id"`
	PackageID       string    `json:"package_id"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Waybill) ApplyPatch(patch Waybill) {
	if strings.TrimSpace(patch.Number) != "" {
		e.Number = patch.Number
	}
	if strings.TrimSpace(patch.OriginStationID) != "" {
		e.OriginStationID = patch.OriginStationID
	}
	if strings.TrimSpace(patch.DestStationID) != "" {
		e.DestStationID = patch.DestStationID
	}
	if strings.TrimSpace(patch.PackageID) != "" {
		e.PackageID = patch.PackageID
	}
	if strings.TrimSpace(patch.Status) != "" {
		e.Status = patch.Status
	}
}

func NewWaybillPatch(number, originStationID, destStationID, packageID, status string) Waybill {
	return Waybill{
		Number:          number,
		OriginStationID: originStationID,
		DestStationID:   destStationID,
		PackageID:       packageID,
		Status:          status,
	}
}

func (e *Waybill) Validate() error {
	e.Number = strings.TrimSpace(e.Number)
	if e.Number == "" {
		return NewValidationError("number", "运单号不能为空")
	}
	e.OriginStationID = strings.TrimSpace(e.OriginStationID)
	if e.OriginStationID == "" {
		return NewValidationError("origin_station_id", "始发网点不能为空")
	}
	e.DestStationID = strings.TrimSpace(e.DestStationID)
	if e.DestStationID == "" {
		return NewValidationError("dest_station_id", "目的网点不能为空")
	}
	e.PackageID = strings.TrimSpace(e.PackageID)
	e.Status = strings.TrimSpace(e.Status)
	if e.Status == "" {
		e.Status = "created"
	}
	if e.Status != "created" && e.Status != "picked_up" && e.Status != "in_transit" && e.Status != "out_for_delivery" && e.Status != "delivered" && e.Status != "cancelled" {
		return NewValidationError("status", "状态取值不合法")
	}
	return nil
}

// WaybillFilter 查询过滤条件。
type WaybillFilter struct {
	Number string
	Status string
}

// Match 判断实体是否命中过滤条件。
func (f WaybillFilter) Match(e *Waybill) bool {
	if f.Number != "" && e.Number != f.Number {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
