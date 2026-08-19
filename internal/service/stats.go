package service

import (
	"sort"
	"time"

	"logistics/internal/model"
)

// StatsOverview 全局统计汇总。
type StatsOverview struct {
	StationCount    int            `json:"station_count"`
	PackageCount    int            `json:"package_count"`
	WaybillCount    int            `json:"waybill_count"`
	EventCount      int            `json:"event_count"`
	WaybillByStatus map[string]int `json:"waybill_by_status"`
	PackageByStatus map[string]int `json:"package_by_status"`
	StationByStatus map[string]int `json:"station_by_status"`
}

// GetStatsOverview 计算全局统计汇总，返回各实体总量与状态分布。
func (s *Service) GetStatsOverview() *StatsOverview {
	ov := &StatsOverview{
		WaybillByStatus: make(map[string]int),
		PackageByStatus: make(map[string]int),
		StationByStatus: make(map[string]int),
	}
	for _, e := range s.store.ListStations() {
		ov.StationCount++
		ov.StationByStatus[e.Status]++
	}
	for _, e := range s.store.ListPackages() {
		ov.PackageCount++
		ov.PackageByStatus[e.Status]++
	}
	for _, e := range s.store.ListWaybills() {
		ov.WaybillCount++
		ov.WaybillByStatus[e.Status]++
	}
	ov.EventCount = len(s.store.ListTrackingEvents())
	return ov
}

// StationWorkload 单个网点的运单工作量。
type StationWorkload struct {
	StationID   string `json:"station_id"`
	StationName string `json:"station_name"`
	Outgoing    int    `json:"outgoing"`
	Incoming    int    `json:"incoming"`
}

// GetStationWorkloads 统计每个网点作为始发/目的网点的运单数量。
func (s *Service) GetStationWorkloads() []StationWorkload {
	nameByID := make(map[string]string)
	for _, st := range s.store.ListStations() {
		nameByID[st.ID] = st.Name
	}
	outgoing := make(map[string]int)
	incoming := make(map[string]int)
	seen := make(map[string]bool)
	for _, wb := range s.store.ListWaybills() {
		if wb.OriginStationID != "" {
			outgoing[wb.OriginStationID]++
			seen[wb.OriginStationID] = true
		}
		if wb.DestStationID != "" {
			incoming[wb.DestStationID]++
			seen[wb.DestStationID] = true
		}
	}
	result := make([]StationWorkload, 0, len(seen))
	for id := range seen {
		result = append(result, StationWorkload{
			StationID:   id,
			StationName: nameByID[id],
			Outgoing:    outgoing[id],
			Incoming:    incoming[id],
		})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Outgoing != result[j].Outgoing {
			return result[i].Outgoing > result[j].Outgoing
		}
		return result[i].StationID < result[j].StationID
	})
	return result
}

// DeliveryStats 运单送达统计。
type DeliveryStats struct {
	Delivered    int     `json:"delivered"`
	InTransit    int     `json:"in_transit"`
	Cancelled    int     `json:"cancelled"`
	Created      int     `json:"created"`
	DeliveryRate float64 `json:"delivery_rate"`
}

// GetDeliveryStats 统计运单的送达/在途/取消数量，并计算送达率。
func (s *Service) GetDeliveryStats() *DeliveryStats {
	ds := &DeliveryStats{}
	finished := 0
	for _, wb := range s.store.ListWaybills() {
		switch wb.Status {
		case model.WaybillStatusDelivered:
			ds.Delivered++
			finished++
		case model.WaybillStatusCancelled:
			ds.Cancelled++
			finished++
		case model.WaybillStatusCreated, model.WaybillStatusOutForDelivery:
			// created 与 out_for_delivery（待派送员揽派）归入创建桶，
			// 避免派送中的单子被塞进在途桶而虚增运营看板。
			ds.Created++
		case model.WaybillStatusPickedUp, model.WaybillStatusInTransit:
			ds.InTransit++
		}
	}
	if finished > 0 {
		ds.DeliveryRate = float64(ds.Delivered) / float64(finished)
	}
	return ds
}

// EventTypeStats 轨迹事件类型分布统计。
type EventTypeStats struct {
	Total         int            `json:"total"`
	ByType        map[string]int `json:"by_type"`
	ByStation     map[string]int `json:"by_station"`
	LatestEventAt string         `json:"latest_event_at"`
}

// GetEventTypeStats 统计轨迹节点的事件类型与网点分布，并返回最近一条轨迹时间。
func (s *Service) GetEventTypeStats() *EventTypeStats {
	es := &EventTypeStats{
		ByType:    make(map[string]int),
		ByStation: make(map[string]int),
	}
	latest := time.Time{}
	for _, ev := range s.store.ListTrackingEvents() {
		es.Total++
		es.ByType[ev.EventType]++
		if ev.Station != "" {
			es.ByStation[ev.Station]++
		}
		if ev.CreatedAt.After(latest) {
			latest = ev.CreatedAt
		}
	}
	if !latest.IsZero() {
		es.LatestEventAt = latest.Format(time.RFC3339)
	}
	return es
}
