package middleware

import (
	"fmt"
	"net/http"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if value := recover(); value != nil {
				http.Error(w, fmt.Sprint(value), 500)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
func Chain(handler http.Handler) http.Handler { return Access(JSON(Recover(handler))) }
