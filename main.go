package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"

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

var products []Product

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

func main() {
	connectDB()
	beginProducts()

	items, err := getProducts()
	if err != nil {
		log.Fatal("Ошибка получения товаров:", err)
	} else {
		fmt.Println("Товары из базы данных:", items)
	}

	product1 := Product{
		ID:       1,
		Name:     "Футболка белая",
		Category: "Футболки",
		Price:    600,
		Size:     "M",
		Quantity: 2000,
	}

	product2 := Product{
		ID:       2,
		Name:     "Джинсы серые",
		Category: "Джинсы",
		Price:    2000,
		Size:     "M",
		Quantity: 2500,
	}

	user1 := User{
		ID:    1,
		Name:  "Милена",
		Login: "milena2906",
		Role:  "client",
	}

	user2 := User{
		ID:    2,
		Name:  "Александра",
		Login: "nalazet",
		Role:  "client",
	}

	printInfo(product1)

	printInfo(product2)

	printInfo(user1)

	printInfo(user2)

	product1.changePrice(800)

	product2.changeQuantity(1500)

	products = []Product{product1, product2}

	http.HandleFunc("/", homeHandler)

	http.HandleFunc("/products", productsHandler)

	http.HandleFunc("/cart", cartHandler)

	http.HandleFunc("/api/products", productsAPIHandler)

	log.Println("Запуск сервера: http://localhost:8080")

	err = http.ListenAndServe("localhost:8080", nil)
	if err != nil {
		log.Fatal("Ошибка работы сервера", err)
	}
}
