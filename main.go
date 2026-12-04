package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"projectShop/database"
	"projectShop/handlers"
	"projectShop/middleware"

	"projectShop/models"

	"projectShop/templates"
)

func main() {
	database.ConnectDB()
	database.BeginProducts()

	models.ShowType(models.Product{})
	log.Println("Версия магазина:", models.GetShopVersion())

	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/products", handlers.ProductsHandler)
	http.HandleFunc("/cart", middleware.RequireRole("client", handlers.CartHandler))
	http.HandleFunc("/cart/add", middleware.RequireRole("client", handlers.AddToCartHandler))
	http.HandleFunc("/cart/delete", middleware.RequireRole("client", handlers.DeleteFromCartHandler))
	http.HandleFunc("/cart/update", middleware.RequireRole("client", handlers.UpdateCartHandler))
	http.HandleFunc("/cart/checkout", middleware.RequireRole("client", handlers.CheckoutHandler))
	http.HandleFunc("/api/products", handlers.ProductsAPIHandler)
	http.HandleFunc("/metrics", handlers.MetricsHandler)
	http.HandleFunc("/admin", middleware.RequireRole("admin", handlers.AdminHandler))
	http.HandleFunc("/admin/products/add", middleware.RequireRole("admin", handlers.AddProductHandler))
	http.HandleFunc("/admin/products/delete", middleware.RequireRole("admin", handlers.DeleteProductHandler))
	http.HandleFunc("/admin/products/edit", middleware.RequireRole("admin", handlers.EditProductHandler))
	http.HandleFunc("/admin/products/update", middleware.RequireRole("admin", handlers.UpdateProductHandler))
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)
	http.HandleFunc("/admin/purchases", middleware.RequireRole("admin", handlers.AdminPurchasesHandler))
	http.HandleFunc("/admin/purchases/update", middleware.RequireRole("admin", handlers.AdminUpdatePurchaseHandler))
	http.HandleFunc("/admin/purchases/add", middleware.RequireRole("admin", handlers.AdminAddPurchaseHandler))
	http.HandleFunc("/admin/purchases/delete", middleware.RequireRole("admin", handlers.AdminDeletePurchaseHandler))

	http.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, templates.Files, "style.css")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Запуск сервера: http://localhost:" + port)

	protection := http.NewCrossOriginProtection()
	server := &http.Server{
		Addr:    ":" + port,
		Handler: middleware.Metrics(middleware.Logging(protection.Handler(http.DefaultServeMux))),
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	go func() {
		err := server.ListenAndServe()

		if err != nil && err != http.ErrServerClosed {
			log.Fatal("Ошибка работы сервера:", err)
		}
	}()

	<-ctx.Done()
	log.Println("Получен сигнал завершения работы сервера")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	defer cancel()

	err := server.Shutdown(shutdownCtx)
	if err != nil {
		log.Fatal("Ошибка завершения работы сервера:", err)
	}
	log.Println("Сервер успешно остановлен")
}
