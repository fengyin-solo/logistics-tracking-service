package handler

import (
	"net/http"

	"logistics/pkg/httpx"
)

// registerStatsRoutes 注册统计报表路由。
func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/overview", s.statsOverview)
	mux.HandleFunc("GET /api/stats/stations", s.stationWorkloads)
	mux.HandleFunc("GET /api/stats/delivery", s.deliveryStats)
	mux.HandleFunc("GET /api/stats/events", s.eventTypeStats)
}

func (s *Server) statsOverview(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.GetStatsOverview())
}

func (s *Server) stationWorkloads(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.GetStationWorkloads())
}

func (s *Server) deliveryStats(w http.ResponseWriter, r *http.Request) {
	result := s.svc.GetDeliveryStats()
	httpx.OK(w, result)
}

func (s *Server) eventTypeStats(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.GetEventTypeStats())
}
