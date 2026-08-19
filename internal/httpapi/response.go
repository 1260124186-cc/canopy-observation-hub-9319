package httpapi

import (
	"example.com/canopy-observation-hub/internal/codec"
	"fmt"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	data, err := codec.Encode(value)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if !IsJSONResponse(w) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	}
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n'))
}
func writeError(w http.ResponseWriter, status int, message string) {
	data, _ := codec.Encode(map[string]string{"error": message})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n'))
}
func writeServiceError(w http.ResponseWriter, err error) {
	writeError(w, http.StatusBadRequest, fmt.Sprint(err))
}
func parseBody(r *http.Request, target any) error { return codec.Decode(r.Body, target) }
