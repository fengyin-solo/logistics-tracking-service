package handler

import (
	"net/http"

	"logistics/internal/model"
	"logistics/pkg/httpx"
)

func (s *Server) registerWaybillTransitionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/waybills/{id}/transition", s.transitionWaybill)
	mux.HandleFunc("GET /api/waybills/{id}/events", s.listWaybillEvents)
}

type transitionWaybillRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionWaybill(w http.ResponseWriter, r *http.Request) {
	var req transitionWaybillRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.TransitionWaybill(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) listWaybillEvents(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	items, total, err := s.svc.ListTrackingEvents(model.TrackingEventFilter{WaybillID: r.PathValue("id"), OldestFirst: true}, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}
