package handlers

import (
	"log"
	"net/http"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)
	http.ServeFile(w, r, "templates/home.html")
}

func CartHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)
	http.ServeFile(w, r, "templates/cart.html")
}
