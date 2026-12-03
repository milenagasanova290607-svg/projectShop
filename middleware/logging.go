package middleware

import (
	"log"
	"net/http"
	"time"
)

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		log.Println(r.Method, r.URL.Path)

		next.ServeHTTP(w, r)

		log.Println("Время обработки запроса:", time.Since(start))
	})
}
