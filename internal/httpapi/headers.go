package httpapi

import "net/http"

type RequestInfo struct {
	RequestID string `json:"request_id"`
	Client    string `json:"client"`
	Accept    string `json:"accept"`
}

func ReadRequestInfo(r *http.Request) RequestInfo {
	return RequestInfo{RequestID: r.Header.Get("X-Request-ID"), Client: r.Header.Get("User-Agent"), Accept: r.Header.Get("Accept")}
}
func SetResponseHeaders(w http.ResponseWriter, requestID string) {
	if requestID != "" {
		w.Header().Set("X-Request-ID", requestID)
	}
	w.Header().Set("Cache-Control", "no-store")
}
func IsJSONRequest(r *http.Request) bool { return r.Header.Get("Content-Type") == "application/json" }
func IsJSONResponse(w http.ResponseWriter) bool {
	return w.Header().Get("Content-Type") == "application/json"
}
func RequireRequestID(r *http.Request) string {
	value := r.Header.Get("X-Request-ID")
	if value == "" {
		return "generated-local-request"
	}
	return value
}
func RequestCanceled(r *http.Request) bool    { return r.Context().Err() != nil }
func HasCanceledContext(r *http.Request) bool { return RequestCanceled(r) }
