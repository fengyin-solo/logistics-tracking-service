package model

import (
	"strings"
	"time"
)

// TrackingEvent 轨迹节点领域模型。
type TrackingEvent struct {
	ID          string    `json:"id"`
	WaybillID   string    `json:"waybill_id"`
	Station     string    `json:"station"`
	EventType   string    `json:"event_type"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *TrackingEvent) Validate() error {
	e.WaybillID = strings.TrimSpace(e.WaybillID)
	if e.WaybillID == "" {
		return NewValidationError("waybill_id", "运单ID不能为空")
	}
	e.Station = strings.TrimSpace(e.Station)
	e.EventType = strings.TrimSpace(e.EventType)
	if e.EventType != "picked_up" && e.EventType != "in_transit" && e.EventType != "out_for_delivery" && e.EventType != "delivered" && e.EventType != "cancelled" {
		return NewValidationError("event_type", "事件类型取值不合法")
	}
	e.Description = strings.TrimSpace(e.Description)
	return nil
}

// TrackingEventFilter 查询过滤条件。
type TrackingEventFilter struct {
	WaybillID   string
	OldestFirst bool
}

// Match 判断实体是否命中过滤条件。
func TrackingEventLess(a, b *TrackingEvent, oldestFirst bool) bool {
	if oldestFirst {
		if a.CreatedAt.Equal(b.CreatedAt) {
			return a.EventType < b.EventType
		}
		return a.CreatedAt.Before(b.CreatedAt)
	}
	if a.CreatedAt.Equal(b.CreatedAt) {
		return a.EventType > b.EventType
	}
	return a.CreatedAt.After(b.CreatedAt)
}

func (f TrackingEventFilter) Match(e *TrackingEvent) bool {
	if f.WaybillID != "" && e.WaybillID != f.WaybillID {
		return false
	}
	return true
}
