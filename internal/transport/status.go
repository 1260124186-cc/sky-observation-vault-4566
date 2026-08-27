package transport

import "net/http"

func StatusFor(err error) int {
	if err == nil {
		return http.StatusOK
	}
	return http.StatusBadRequest
}
func IsJSON(r *http.Request) bool {
	value := r.Header.Get("Content-Type")
	return value == "" || value == "application/json"
}
func SetLocation(w http.ResponseWriter, id string) {
	if id != "" {
		w.Header().Set("Location", "/v1/observations/"+id)
	}
}
