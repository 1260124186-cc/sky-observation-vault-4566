package httpapi

import (
	"example.com/skyobservationvault/internal/transport"
	"net/http"
)

func WriteMethodError(w http.ResponseWriter) {
	transport.Error(w, http.StatusMethodNotAllowed, "method not allowed")
}
func PathID(path string) string {
	if len(path) == 0 {
		return ""
	}
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			return path[i+1:]
		}
	}
	return path
}
func AcceptsJSON(r *http.Request) bool {
	return r.Header.Get("Accept") == "" || r.Header.Get("Accept") == "application/json"
}
