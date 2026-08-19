package handler

import (
	"net/http"

	"logistics/internal/model"
	"logistics/pkg/httpx"
)

// registerWaybillRoutes 注册运单路由。
func (s *Server) registerWaybillRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/waybills", s.createWaybill)
	mux.HandleFunc("GET /api/waybills", s.listWaybills)
	mux.HandleFunc("GET /api/waybills/{id}", s.getWaybill)
	mux.HandleFunc("PUT /api/waybills/{id}", s.updateWaybill)
	mux.HandleFunc("DELETE /api/waybills/{id}", s.deleteWaybill)

}

type createWaybillRequest struct {
	Number          string `json:"number"`
	OriginStationID string `json:"origin_station_id"`
	DestStationID   string `json:"dest_station_id"`
	PackageID       string `json:"package_id"`
	Status          string `json:"status"`
}

func (s *Server) createWaybill(w http.ResponseWriter, r *http.Request) {
	var req createWaybillRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateWaybill(model.Waybill{
		Number:          req.Number,
		OriginStationID: req.OriginStationID,
		DestStationID:   req.DestStationID,
		PackageID:       req.PackageID,
		Status:          req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listWaybills(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.WaybillFilter{
		Number: r.URL.Query().Get("number"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListWaybills(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getWaybill(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetWaybill(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateWaybillRequest struct {
	Number          string `json:"number"`
	OriginStationID string `json:"origin_station_id"`
	DestStationID   string `json:"dest_station_id"`
	PackageID       string `json:"package_id"`
	Status          string `json:"status"`
}

func (s *Server) updateWaybill(w http.ResponseWriter, r *http.Request) {
	var req updateWaybillRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateWaybill(r.PathValue("id"), model.Waybill{
		Number:          req.Number,
		OriginStationID: req.OriginStationID,
		DestStationID:   req.DestStationID,
		PackageID:       req.PackageID,
		Status:          req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteWaybill(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteWaybill(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
