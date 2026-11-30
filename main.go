package main

import (
	"fmt"
	"log"
	"net/http"

	"projectShop/auth"
	"projectShop/database"
	"projectShop/handlers"
)

func main() {
	hash, err := auth.HashPassword("Test123")
	if err != nil {
		log.Fatal("Ошибка хэширования", err)
	}
	fmt.Println("Хеш пароля:", hash)

	result := auth.CheckPassword("Test123", hash)
	fmt.Println("Результат проверки:", result)

	result = auth.CheckPassword("Test1234", hash)
	fmt.Println("Результат проверки:", result)

	database.ConnectDB()
	database.BeginProducts()

	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/products", handlers.ProductsHandler)
	http.HandleFunc("/cart", handlers.CartHandler)
	http.HandleFunc("/api/products", handlers.ProductsAPIHandler)
	http.HandleFunc("/admin", handlers.AdminHandler)
	http.HandleFunc("/admin/products/add", handlers.AddProductHandler)
	http.HandleFunc("/admin/products/delete", handlers.DeleteProductHandler)
	http.HandleFunc("/admin/products/edit", handlers.EditProductHandler)
	http.HandleFunc("/admin/products/update", handlers.UpdateProductHandler)

	log.Println("Запуск сервера: http://localhost:8080")

	err = http.ListenAndServe("localhost:8080", nil)

	if err != nil {
		log.Fatal("Ошибка работы сервера", err)
	}
}
