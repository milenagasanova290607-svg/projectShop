package handlers

import (
	"errors"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"projectShop/database"
	"projectShop/templates"

	"gorm.io/gorm"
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

func AdminUpdatePurchaseHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID покупки", http.StatusBadRequest)
		return
	}

	quantity, err := strconv.Atoi(r.FormValue("quantity"))
	if err != nil || quantity <= 0 {
		http.Error(w, "Некорректное количество товара", http.StatusBadRequest)
		return
	}

	err = database.AdminUpdatePurchase(id, quantity)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Покупка не найдена или уже оформлена", http.StatusNotFound)
		return
	}

	if errors.Is(err, database.ErrNotEnoughStock) {
		http.Error(w, "Недостаточно товара на складе", http.StatusConflict)
		return
	}

	if err != nil {
		log.Println("Ошибка изменения покупки:", err)
		http.Error(w, "Ошибка изменения покупки", http.StatusInternalServerError)
		return
	}

	log.Println("Изменена покупка с ID:", id)
	http.Redirect(w, r, "/admin/purchases", http.StatusSeeOther)
}

func AdminAddPurchaseHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	userID, err := strconv.Atoi(r.FormValue("user_id"))
	if err != nil || userID <= 0 {
		http.Error(w, "Некорректный ID покупателя", http.StatusBadRequest)
		return
	}

	productID, err := strconv.Atoi(r.FormValue("product_id"))
	if err != nil || productID <= 0 {
		http.Error(w, "Некорректный ID товара", http.StatusBadRequest)
		return
	}

	quantity, err := strconv.Atoi(r.FormValue("quantity"))
	if err != nil || quantity <= 0 {
		http.Error(w, "Некорректное количество", http.StatusBadRequest)
		return
	}

	err = database.AdminAddPurchase(userID, productID, quantity)
	if err != nil {
		log.Println("Ошибка добавления покупки:", err)
		http.Error(w, "Не удалось добавить покупку", http.StatusBadRequest)
		return
	}

	log.Println("Администратор добавил покупку")
	http.Redirect(w, r, "/admin/purchases", http.StatusSeeOther)
}

func AdminDeletePurchaseHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID покупки", http.StatusBadRequest)
		return
	}

	err = database.AdminDeletePurchase(id)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Покупка не найдена или уже оформлена", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Println("Ошибка удаления покупки:", err)
		http.Error(w, "Ошибка удаления покупки", http.StatusInternalServerError)
		return
	}

	log.Println("Удалена покупка с ID:", id)
	http.Redirect(w, r, "/admin/purchases", http.StatusSeeOther)
}
