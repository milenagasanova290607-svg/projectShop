package main

import (
	"log"
	"net/http"

	"projectShop/database"
	"projectShop/handlers"

	"projectShop/middleware"

	"projectShop/services"
)

func main() {
	database.ConnectDB()
	database.BeginProducts()

	rate, err := services.GetCurrencyRate()
	if err != nil {
		log.Println("Ошибка получения курса:", err)
	} else {
		log.Println("Курс рубля к евро:", rate)
	}

	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/products", handlers.ProductsHandler)
	http.HandleFunc("/cart", middleware.RequireRole("client", handlers.CartHandler))
	http.HandleFunc("/cart/add", middleware.RequireRole("client", handlers.AddToCartHandler))
	http.HandleFunc("/cart/delete", middleware.RequireRole("client", handlers.DeleteFromCartHandler))
	http.HandleFunc("/cart/update", middleware.RequireRole("client", handlers.UpdateCartHandler))
	http.HandleFunc("/cart/checkout", middleware.RequireRole("client", handlers.CheckoutHandler))
	http.HandleFunc("/api/products", handlers.ProductsAPIHandler)
	http.HandleFunc("/admin", middleware.RequireRole("admin", handlers.AdminHandler))
	http.HandleFunc("/admin/products/add", middleware.RequireRole("admin", handlers.AddProductHandler))
	http.HandleFunc("/admin/products/delete", middleware.RequireRole("admin", handlers.DeleteProductHandler))
	http.HandleFunc("/admin/products/edit", middleware.RequireRole("admin", handlers.EditProductHandler))
	http.HandleFunc("/admin/products/update", middleware.RequireRole("admin", handlers.UpdateProductHandler))
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)

	log.Println("Запуск сервера: http://localhost:8080")

	protection := http.NewCrossOriginProtection()

	err = http.ListenAndServe("localhost:8080",
		protection.Handler(http.DefaultServeMux))

	if err != nil {
		log.Fatal("Ошибка работы сервера", err)
	}
}
