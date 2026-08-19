package httpapi

import (
	"example.com/canopy-observation-hub/internal/domain"
	"net/http"
	"strings"
)

func (s *Server) listStations(w http.ResponseWriter, r *http.Request) {
	items := s.stations.List()
	total := len(items)
	page := ReadPage(r)
	WritePageHeaders(w, page, total)
	start, end := PageWindow(page, total)
	items = items[start:end]
	writeJSON(w, http.StatusOK, map[string]any{"stations": items, "page_count": PageCount(total, page.Limit)})
}
func (s *Server) createStation(w http.ResponseWriter, r *http.Request) {
	var input domain.Station
	if err := parseBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Region = strings.ToLower(strings.TrimSpace(input.Region))
	input.Status = domain.StationActive
	created, err := s.stations.Register(input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}
