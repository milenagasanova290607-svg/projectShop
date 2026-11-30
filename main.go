package main

import (
	"log"
	"net/http"

	"projectShop/database"
	"projectShop/handlers"
)

func main() {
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
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/login", handlers.LoginHandler)

	log.Println("Запуск сервера: http://localhost:8080")

	err := http.ListenAndServe("localhost:8080", nil)

	if err != nil {
		log.Fatal("Ошибка работы сервера", err)
	}
}
