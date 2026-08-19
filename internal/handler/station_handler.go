package handler

import (
	"net/http"

	"logistics/internal/model"
	"logistics/pkg/httpx"
)

// registerStationRoutes 注册网点路由。
func (s *Server) registerStationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/stations", s.createStation)
	mux.HandleFunc("GET /api/stations", s.listStations)
	mux.HandleFunc("GET /api/stations/{id}", s.getStation)
	mux.HandleFunc("PUT /api/stations/{id}", s.updateStation)
	mux.HandleFunc("DELETE /api/stations/{id}", s.deleteStation)

}

type createStationRequest struct {
	Name    string `json:"name"`
	City    string `json:"city"`
	Address string `json:"address"`
	Status  string `json:"status"`
}

func (s *Server) createStation(w http.ResponseWriter, r *http.Request) {
	var req createStationRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateStation(model.Station{
		Name:    req.Name,
		City:    req.City,
		Address: req.Address,
		Status:  req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listStations(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.StationFilter{
		Name:   r.URL.Query().Get("name"),
		City:   r.URL.Query().Get("city"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListStations(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getStation(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetStation(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateStationRequest struct {
	Name    string `json:"name"`
	City    string `json:"city"`
	Address string `json:"address"`
	Status  string `json:"status"`
}

func (s *Server) updateStation(w http.ResponseWriter, r *http.Request) {
	var req updateStationRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateStation(r.PathValue("id"), model.Station{
		Name:    req.Name,
		City:    req.City,
		Address: req.Address,
		Status:  req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteStation(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteStation(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
