package handler

import (
	"net/http"

	"logistics/internal/model"
	"logistics/pkg/httpx"
)

// registerPackageRoutes 注册包裹路由。
func (s *Server) registerPackageRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/packages", s.createPackage)
	mux.HandleFunc("GET /api/packages", s.listPackages)
	mux.HandleFunc("GET /api/packages/{id}", s.getPackage)
	mux.HandleFunc("PUT /api/packages/{id}", s.updatePackage)
	mux.HandleFunc("DELETE /api/packages/{id}", s.deletePackage)

}

type createPackageRequest struct {
	Code      string  `json:"code"`
	Recipient string  `json:"recipient"`
	Phone     string  `json:"phone"`
	Weight    float64 `json:"weight"`
	Status    string  `json:"status"`
}

func (s *Server) createPackage(w http.ResponseWriter, r *http.Request) {
	var req createPackageRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreatePackage(model.Package{
		Code:      req.Code,
		Recipient: req.Recipient,
		Phone:     req.Phone,
		Weight:    req.Weight,
		Status:    req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listPackages(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PackageFilter{
		Code:      r.URL.Query().Get("code"),
		Recipient: r.URL.Query().Get("recipient"),
		Status:    r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListPackages(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPackage(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetPackage(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updatePackageRequest struct {
	Code      string  `json:"code"`
	Recipient string  `json:"recipient"`
	Phone     string  `json:"phone"`
	Weight    float64 `json:"weight"`
	Status    string  `json:"status"`
}

func (s *Server) updatePackage(w http.ResponseWriter, r *http.Request) {
	var req updatePackageRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdatePackage(r.PathValue("id"), model.Package{
		Code:      req.Code,
		Recipient: req.Recipient,
		Phone:     req.Phone,
		Weight:    req.Weight,
		Status:    req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deletePackage(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeletePackage(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
