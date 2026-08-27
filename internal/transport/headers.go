package transport

import "net/http"

func RequestID(r *http.Request) string { return r.Header.Get("X-Request-ID") }
func AllowJSON(w http.ResponseWriter)  { w.Header().Set("Accept", "application/json") }
func NoCache(w http.ResponseWriter)    { w.Header().Set("Cache-Control", "no-store") }
