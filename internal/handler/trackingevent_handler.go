package handler

import (
	"net/http"

	"logistics/internal/model"
	"logistics/pkg/httpx"
)

// registerTrackingEventRoutes 注册轨迹节点路由。
func (s *Server) registerTrackingEventRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/tracking-events", s.createTrackingEvent)
	mux.HandleFunc("GET /api/tracking-events", s.listTrackingEvents)
	mux.HandleFunc("GET /api/tracking-events/{id}", s.getTrackingEvent)
	mux.HandleFunc("PUT /api/tracking-events/{id}", s.updateTrackingEvent)
	mux.HandleFunc("DELETE /api/tracking-events/{id}", s.deleteTrackingEvent)

}

type createTrackingEventRequest struct {
	WaybillID   string `json:"waybill_id"`
	Station     string `json:"station"`
	EventType   string `json:"event_type"`
	Description string `json:"description"`
}

func (s *Server) createTrackingEvent(w http.ResponseWriter, r *http.Request) {
	var req createTrackingEventRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateTrackingEvent(model.TrackingEvent{
		WaybillID:   req.WaybillID,
		Station:     req.Station,
		EventType:   req.EventType,
		Description: req.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listTrackingEvents(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.TrackingEventFilter{
		WaybillID: r.URL.Query().Get("waybill_id"),
	}
	items, total, err := s.svc.ListTrackingEvents(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getTrackingEvent(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetTrackingEvent(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateTrackingEventRequest struct {
	WaybillID   string `json:"waybill_id"`
	Station     string `json:"station"`
	EventType   string `json:"event_type"`
	Description string `json:"description"`
}

func (s *Server) updateTrackingEvent(w http.ResponseWriter, r *http.Request) {
	var req updateTrackingEventRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateTrackingEvent(r.PathValue("id"), model.TrackingEvent{
		WaybillID:   req.WaybillID,
		Station:     req.Station,
		EventType:   req.EventType,
		Description: req.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteTrackingEvent(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteTrackingEvent(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
