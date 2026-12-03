package handlers

import (
	"log"
	"net/http"
	"projectShop/auth"
	"projectShop/templates"
	"strconv"

	"projectShop/database"
	"projectShop/models"

	"errors"

	"gorm.io/gorm"

	"html/template"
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

func CartHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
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

	purchases, err := database.GetCart(user.ID)
	if err != nil {
		log.Println("Ошибка получения корзины", err)
		http.Error(w, "Ошибка получения корзины", http.StatusInternalServerError)
		return
	}

	var total models.Money

	for _, purchase := range purchases {
		total += purchase.Total()
	}

	data := struct {
		Purchases []models.Purchase
		Total     models.Money
	}{
		Purchases: purchases,
		Total:     total,
	}

	tmpl, err := template.ParseFS(templates.Files, "cart.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, data)
	if err != nil {
		log.Println("Ошибка выполнения шаблона:", err)
	}
}

func DeleteFromCartHandler(w http.ResponseWriter, r *http.Request) {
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

	purchaseID, err := strconv.Atoi(r.PostFormValue("purchase_id"))
	if err != nil || purchaseID <= 0 {
		http.Error(w, "Некорректный ID записи корзины", http.StatusBadRequest)
		return
	}

	err = database.DeletePurchase(purchaseID, user.ID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Запись корзины не найдена", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println("Ошибка удаления товара из корзины:", err)
		http.Error(w, "Ошибка удаления товара", http.StatusInternalServerError)
		return
	}

	log.Println("Товар удален из корзины")

	http.Redirect(w, r, "/cart", http.StatusSeeOther)
}

func UpdateCartHandler(w http.ResponseWriter, r *http.Request) {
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

	purchaseID, err := strconv.Atoi(r.PostFormValue("purchase_id"))
	if err != nil || purchaseID <= 0 {
		http.Error(w, "Некорректный ID записи корзины", http.StatusBadRequest)
		return
	}

	quantity, err := strconv.Atoi(r.PostFormValue("purchase_quantity"))
	if err != nil || quantity <= 0 {
		http.Error(w, "Некорректное количество товара", http.StatusBadRequest)
		return
	}
	purchase, err := database.GetPurchaseByID(purchaseID, user.ID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Запись корзины не найдена", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Println("Ошибка получения записи корзины:", err)
		http.Error(w, "Ошибка получения записи корзины", http.StatusInternalServerError)
		return
	}

	if quantity > purchase.Product.Quantity {
		http.Error(w, "Недостаточно товара на складе", http.StatusBadRequest)
		return
	}

	err = database.UpdatePurchaseQuantity(purchaseID, user.ID, quantity)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Запись корзины не найдена", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Println("Ошибка изменения количества товара:", err)
		http.Error(w, "Ошибка изменения количества товара", http.StatusInternalServerError)
		return
	}

	log.Println("Количество товара в корзине изменено")

	http.Redirect(w, r, "/cart", http.StatusSeeOther)
}

func CheckoutHandler(w http.ResponseWriter, r *http.Request) {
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

	err = database.Checkout(user.ID)

	if errors.Is(err, database.ErrEmptyCart) {
		http.Error(w, "Корзина пуста", http.StatusBadRequest)
		return
	}

	if errors.Is(err, database.ErrNotEnoughStock) {
		http.Error(w, "Недостаточно товара на складе или остаток изменился", http.StatusConflict)
		return
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Товар или запись корзины не найдены", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Println("Ошибка оформления покупки:", err)
		http.Error(w, "Ошибка оформления покупки", http.StatusInternalServerError)
		return
	}

	log.Println("Покупка успешно оформлена")

	http.Redirect(w, r, "/cart", http.StatusSeeOther)
}
