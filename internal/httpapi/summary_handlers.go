package httpapi

import (
	"example.com/canopy-observation-hub/internal/validate"
	"net/http"
)

func (s *Server) summaryReport(w http.ResponseWriter, r *http.Request) {
	if HasCanceledContext(r) {
		writeError(w, http.StatusRequestTimeout, "context canceled")
		return
	}
	window, err := validate.ParseDateWindow(r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	from, to := window.From, window.To

	summary, err := s.summary.BuildContext(r.Context(), r.URL.Query().Get("station_code"), from, to)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, summary)
}
