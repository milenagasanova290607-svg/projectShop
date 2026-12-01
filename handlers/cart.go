package handlers

import (
	"log"
	"net/http"
	"projectShop/auth"
	"strconv"

	"projectShop/database"
	"projectShop/models"

	"errors"

	"gorm.io/gorm"
)

func AddToCartHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}
	user, err := auth.GetCurrentUser(r)

	if errors.Is(err, http.ErrNoCookie) || errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Необходимо войти в аккаунт", http.StatusUnauthorized)
		return
	}

	if err != nil {
		log.Println("Ошибка получения пользователя:", err)
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}

	err = r.ParseForm()
	if err != nil {
		http.Error(w, "Ошибка обработки формы", http.StatusBadRequest)
		return
	}

	productID, err := strconv.Atoi(r.PostFormValue("product_id"))

	if err != nil || productID <= 0 {
		http.Error(w, "Некорректный ID товара", http.StatusBadRequest)
		return
	}

	quantity, err := strconv.Atoi(r.PostFormValue("quantity"))

	if err != nil || quantity <= 0 {
		http.Error(w, "Некорректное количество товара", http.StatusBadRequest)
		return
	}

	product, err := database.GetProductByID(productID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Товар не найден", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "Не удалось получить товар", http.StatusInternalServerError)
		return
	}

	if quantity > product.Quantity {
		http.Error(w, "Недостаточно товара на складе", http.StatusBadRequest)
		return
	}

	purchase := models.Purchase{
		UserID:    user.ID,
		ProductID: product.ID,
		Quantity:  quantity,
		Price:     product.Price,
		Status:    "cart",
	}

	err = database.AddPurchase(&purchase)

	if err != nil {
		log.Println("Ошибка добавления товара в корзину:", err)
		http.Error(w, "Ошибка добавления товара в корзину", http.StatusInternalServerError)
		return
	}

	log.Println("Товар добавлен в корзину")

	http.Redirect(w, r, "/products", http.StatusSeeOther)
}
