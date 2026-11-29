package database

import (
	"log"

	"projectShop/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var db *gorm.DB

func ConnectDB() {
	var err error

	db, err = gorm.Open(sqlite.Open("shop.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Ошибка подключения к базе данных:", err)
	} else {
		log.Println("База данных подключена")
	}

	err = db.AutoMigrate(&models.Product{})
	if err != nil {
		log.Fatal("Ошибка создания таблицы:", err)
	} else {
		log.Println("Таблица товаров создана или обновлена")
	}
}
