package middleware

import "net/http"

func Security(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}
func WithRequestLog(next http.Handler) http.Handler { return Access(next) }
func Wrap(next http.Handler) http.Handler           { return Security(JSON(Recover(next))) }
