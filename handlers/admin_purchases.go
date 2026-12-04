package handlers

import (
	"html/template"
	"log"
	"net/http"

	"projectShop/database"
	"projectShop/templates"
)

func AdminPurchasesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	purchases, err := database.GetPurchases()
	if err != nil {
		log.Println("Ошибка получения покупок:", err)
		http.Error(w, "Ошибка получения покупок", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFS(templates.Files, "purchases.html")
	if err != nil {
		log.Println("Ошибка загрузки шаблона:", err)
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, purchases)
	if err != nil {
		log.Println("Ошибка выполнения шаблона:", err)
	}
}
