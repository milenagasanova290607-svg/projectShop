package handlers

import (
	"html/template"
	"log"
	"net/http"
	"projectShop/auth"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)

	user, err := auth.GetCurrentUser(r)

	data := struct {
		LoggedIn bool
		Name     string
		Role     string
	}{
		LoggedIn: err == nil,
		Name:     user.Name,
		Role:     user.Role,
	}

	tmpl, err := template.ParseFiles("templates/home.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		log.Println("Ошибка выполнения шаблона:", err)
	}
}

func CartHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)
	http.ServeFile(w, r, "templates/cart.html")
}
