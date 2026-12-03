package middleware

import (
	"net/http"
	"sync/atomic"
)

var requestCount atomic.Uint64

func Metrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount.Add(1)

		next.ServeHTTP(w, r)
	})
}

func GetRequestCount() uint64 {
	return requestCount.Load()
}
