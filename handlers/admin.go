package handlers

import (
	"html/template"
	"log"
	"net/http"
	"strconv"

	"projectShop/database"
	"projectShop/models"
	"projectShop/templates"
)

func AdminHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)

	items, err := database.GetProducts()
	if err != nil {
		http.Error(w, "Ошибка получения товаров", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFS(templates.Files, "edit.html")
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

func AddProductHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Ошибка обработки формы", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	category := r.FormValue("category")
	priceStr := r.FormValue("price")
	size := r.FormValue("size")
	quantityStr := r.FormValue("quantity")

	price, err := strconv.Atoi(priceStr)
	if err != nil || price < 1 {
		http.Error(w, "Некорректная цена товара", http.StatusBadRequest)
		return
	}

	quantity, err := strconv.Atoi(quantityStr)
	if err != nil || quantity < 0 {
		http.Error(w, "Некорректное количество товара", http.StatusBadRequest)
		return
	}

	if name == "" || category == "" || size == "" {
		http.Error(w, "Заполните все поля", http.StatusBadRequest)
		return
	}

	product := models.Product{
		Name:     name,
		Category: category,
		Price:    price,
		Size:     size,
		Quantity: quantity,
	}

	err = database.AddProduct(&product)
	if err != nil {
		log.Println("Ошибка добавления товара:", err)
		http.Error(w, "Ошибка добавления товара", http.StatusInternalServerError)
		return
	}

	log.Println("Добавлен новый товар:", product.ID, product.Name)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func DeleteProductHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Ошибка обработки формы", http.StatusBadRequest)
		return
	}

	idStr := r.FormValue("id")
	id, err := strconv.Atoi(idStr)

	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID товара", http.StatusBadRequest)
		return
	}

	err = database.DeleteProduct(id)
	if err != nil {
		log.Println("Ошибка удаления товара:", err)
		http.Error(w, "Ошибка удаления товара", http.StatusInternalServerError)
		return
	}

	log.Println("Удалён товар с ID:", id)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func EditProductHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)

	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID товара", http.StatusBadRequest)
		return
	}

	product, err := database.GetProductByID(id)
	if err != nil {
		log.Println("Ошибка получения товара:", err)
		http.Error(w, "Ошибка получения товара", http.StatusInternalServerError)
		return
	}

	models.PrintInfo(product)

	tmpl, err := template.ParseFiles("templates/edit.html")
	if err != nil {
		log.Println("Ошибка загрузки страницы", err)
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, product)
	if err != nil {
		log.Println("Ошибка выполнения шаблона:", err)
		return
	}
}

func UpdateProductHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Ошибка обработки формы", http.StatusBadRequest)
		return
	}
	idStr := r.FormValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID товара", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	category := r.FormValue("category")
	priceStr := r.FormValue("price")
	size := r.FormValue("size")
	quantityStr := r.FormValue("quantity")

	price, err := strconv.Atoi(priceStr)
	if err != nil || price < 1 {
		http.Error(w, "Некорректная цена товара", http.StatusBadRequest)
		return
	}

	quantity, err := strconv.Atoi(quantityStr)
	if err != nil || quantity < 0 {
		http.Error(w, "Некорректное количество товара", http.StatusBadRequest)
		return
	}

	if name == "" || category == "" || size == "" {
		http.Error(w, "Заполните все поля", http.StatusBadRequest)
		return
	}

	product, err := database.GetProductByID(id)
	if err != nil {
		log.Println("Ошибка редактирования товара:", err)
		http.Error(w, "Ошибка редактирования товара", http.StatusInternalServerError)
		return
	}

	product.Name = name
	product.Category = category
	product.Size = size

	product.ChangePrice(price)
	product.ChangeQuantity(quantity)

	models.PrintInfo(product)

	err = database.UpdateProduct(&product)
	if err != nil {
		log.Println("Ошибка редактирования товара:", err)
		http.Error(w, "Ошибка редактирования товара", http.StatusInternalServerError)
		return
	}

	log.Println("Товар обновлён:", product.ID, product.Name)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}
