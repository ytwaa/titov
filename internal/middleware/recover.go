package middleware

import (
	"log"
	"net/http"
)

func Recover(render func(http.ResponseWriter, *http.Request), next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			log.Printf("паника: %v", rec)
			render(w, r)
		}()
		next.ServeHTTP(w, r)
	})
}
