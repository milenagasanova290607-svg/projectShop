package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type Money = int
type ID = int
type Role = string

type Product struct {
	ID       ID
	Name     string
	Category string
	Price    Money
	Size     string
	Quantity int
}

var db *gorm.DB

type User struct {
	ID    int
	Name  string
	Login string
	Role  Role
}

type Informer interface {
	showInfo()
}

func printInfo(inf Informer) {
	inf.showInfo()
}

func (p Product) showInfo() {
	fmt.Println("ID товара:", p.ID)
	fmt.Println("Название товара:", p.Name)
	fmt.Println("Категория товара:", p.Category)
	fmt.Println("Цена:", p.Price)
	fmt.Println("Размер:", p.Size)
	fmt.Println("Количество:", p.Quantity)
}

func (u User) showInfo() {
	fmt.Println("ID покупателя:", u.ID)
	fmt.Println("Имя покупателя:", u.Name)
	fmt.Println("Логин:", u.Login)
	fmt.Println("Роль:", u.Role)
}

func (p *Product) changePrice(newPrice int) {
	p.Price = newPrice
}

func (p *Product) changeQuantity(newQuantity int) {
	p.Quantity = newQuantity
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)
	http.ServeFile(w, r, "templates/home.html")
}

func productsHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)
	items, err := getProducts()
	if err != nil {
		http.Error(w, "Ошибка получения товаров", http.StatusInternalServerError)
		return
	}
	tmpl, err := template.ParseFiles("templates/products.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, items)
	if err != nil {
		log.Println("Ошибка выполнения шаблона", err)
		return
	}

}

func productsAPIHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)
	items, err := getProducts()
	if err != nil {
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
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
		log.Println("Ошибка", err)
		return
	}
}

func cartHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)
	http.ServeFile(w, r, "templates/cart.html")
}

func adminHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)
	items, err := getProducts()
	if err != nil {
		http.Error(w, "Ошибка получения товаров", http.StatusInternalServerError)
		return
	}
	tmpl, err := template.ParseFiles("templates/admin.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, items)
	if err != nil {
		log.Println("Ошибка выполнения шаблона", err)
		return
	}
}

func addProductHandler(w http.ResponseWriter, r *http.Request) {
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
	product := Product{
		Name:     name,
		Category: category,
		Price:    price,
		Size:     size,
		Quantity: quantity,
	}
	err = addProduct(&product)
	if err != nil {
		log.Println("Ошибка добавления товара:", err)
		http.Error(w, "Ошибка добавления товара", http.StatusInternalServerError)
		return
	}
	log.Println("Добавлен новый товар:", product.ID, product.Name)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)

}

func deleteProductHandler(w http.ResponseWriter, r *http.Request) {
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

	err = deleteProduct(id)
	if err != nil {
		log.Println("Ошибка удаления товара", err)
		http.Error(w, "Ошибка удаления товара", http.StatusInternalServerError)
		return
	}

	log.Println("Удалён товар с ID:", id)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func editProductHandler(w http.ResponseWriter, r *http.Request) {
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

	product, err := getProductByID(id)
	if err != nil {
		http.Error(w, "Ошибка редактирвоания товара", http.StatusInternalServerError)
		return
	}

	printInfo(product)
}
func connectDB() {
	var err error
	db, err = gorm.Open(sqlite.Open("shop.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Ошибка подключения к базе данных", err)
	} else {
		log.Println("База данных подключена")
	}
	err = db.AutoMigrate(&Product{})
	if err != nil {
		log.Fatal("Ошибка создания таблицы", err)
	} else {
		log.Println("Таблица товаров создана или обновлена")
	}
}

func beginProducts() {
	var count int64
	err := db.Model(&Product{}).Count(&count).Error
	if err != nil {
		log.Fatal("Ошибка подсчета товаров", err)
	}
	log.Println("Количество товаров в базе:", count)
	if count == 0 {
		product1 := Product{
			Name:     "Футболка белая",
			Category: "Футболки",
			Price:    600,
			Size:     "M",
			Quantity: 2000,
		}
		product2 := Product{
			Name:     "Джинсы серые",
			Category: "Джинсы",
			Price:    2000,
			Size:     "M",
			Quantity: 2500,
		}
		initialProducts := []Product{product1, product2}
		result := db.Create(&initialProducts)
		err = result.Error
		if err != nil {
			log.Fatal("Ошибка добавления товаров:", err)
		} else {
			log.Println("Начальные товары добавлены")
		}
	}
}

func getProducts() ([]Product, error) {
	var items []Product
	result := db.Find(&items)
	err := result.Error
	return items, err
}

func addProduct(product *Product) error {
	result := db.Create(product)
	return result.Error
}

func deleteProduct(id int) error {
	result := db.Delete(&Product{}, id)
	return result.Error
}

func getProductByID(id ID) (Product, error) {
	var product Product
	result := db.First(&product, id)
	return product, result.Error
}

func main() {
	connectDB()
	beginProducts()

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/products", productsHandler)
	http.HandleFunc("/cart", cartHandler)
	http.HandleFunc("/api/products", productsAPIHandler)
	http.HandleFunc("/admin", adminHandler)
	http.HandleFunc("/admin/products/add", addProductHandler)
	http.HandleFunc("/admin/products/delete", deleteProductHandler)
	http.HandleFunc("/admin/products/edit", editProductHandler)

	log.Println("Запуск сервера: http://localhost:8080")

	err := http.ListenAndServe("localhost:8080", nil)
	if err != nil {
		log.Fatal("Ошибка работы сервера", err)
	}
}
