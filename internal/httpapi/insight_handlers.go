package httpapi

import "net/http"

func (s *Server) insightsReport(w http.ResponseWriter, r *http.Request) {
	if s.insights == nil {
		writeError(w, http.StatusServiceUnavailable, "insights service is unavailable")
		return
	}
	report, err := s.insights.Build(r.URL.Query().Get("station_code"), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"report": report, "explanation": s.insights.Explain(report)})
}
