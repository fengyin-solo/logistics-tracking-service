package service

import (
	"time"

	"logistics/internal/model"
	"logistics/pkg/idgen"
)

// TransitionWaybill 执行运单状态流转，并在每次流转时自动写入一条轨迹节点。
func (s *Service) TransitionWaybill(id, to string) (*model.Waybill, error) {
	e, err := s.store.GetWaybill(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionWaybill(e.Status, to) {
		return nil, model.NewValidationError("status", "运单状态流转不合法")
	}
	e.Status = to
	e.UpdatedAt = time.Now()
	if err := s.store.UpdateWaybill(e); err != nil {
		return nil, err
	}
	// 签收发生在目的网点，其余轨迹节点挂在始发网点。
	station := e.OriginStationID
	if to == model.WaybillStatusDelivered {
		station = e.DestStationID
	}
	ev := &model.TrackingEvent{
		ID:          idgen.Hex(),
		WaybillID:   e.ID,
		Station:     station,
		EventType:   to,
		Description: "运单状态变更为 " + to,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.store.CreateTrackingEvent(ev); err != nil {
		return nil, err
	}
	return e, nil
}
