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
	ev := &model.TrackingEvent{
		ID:          idgen.Hex(),
		WaybillID:   e.ID,
		Station:     model.WaybillEventStation(to, e.OriginStationID, e.DestStationID),
		EventType:   to,
		Description: model.WaybillStatusLabel(to),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.store.CreateTrackingEvent(ev); err != nil {
		return nil, err
	}
	return e, nil
}
