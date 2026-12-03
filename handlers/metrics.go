package handlers

import (
	"fmt"
	"net/http"

	"projectShop/middleware"
)

func MetricsHandler(w http.ResponseWriter, r *http.Request) {
	count := middleware.GetRequestCount()

	fmt.Fprintf(w, "Количество HTTP-запросов: %d", count)
}
