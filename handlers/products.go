package handlers

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"

	"projectShop/database"
	"projectShop/templates"
)

func ProductsHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)

	items, err := database.GetProducts()
	if err != nil {
		http.Error(w, "Ошибка получения товаров", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFS(templates.Files, "admin.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, items)
	if err != nil {
		log.Println("Ошибка выполнения шаблона:", err)
		return
	}
}

func ProductsAPIHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)

	items, err := database.GetProducts()
	if err != nil {
		http.Error(w, "Ошибка получения товаров", http.StatusInternalServerError)
		return
	}

	data, err := json.Marshal(items)
	if err != nil {
		http.Error(w, "Ошибка преобразования", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	_, err = w.Write(data)
	if err != nil {
		log.Println("Ошибка:", err)
		return
	}
}
