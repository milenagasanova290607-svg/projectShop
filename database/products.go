package database

import (
	"log"

	"projectShop/models"
)

func BeginProducts() {
	var count int64

	err := db.Model(&models.Product{}).Count(&count).Error
	if err != nil {
		log.Fatal("Ошибка подсчета товаров:", err)
	}

	log.Println("Количество товаров в базе:", count)

	if count == 0 {
		product1 := models.Product{
			Name:     "Футболка белая",
			Category: "Футболки",
			Price:    600,
			Size:     "M",
			Quantity: 2000,
		}

		product2 := models.Product{
			Name:     "Джинсы серые",
			Category: "Джинсы",
			Price:    2000,
			Size:     "M",
			Quantity: 2500,
		}

		initialProducts := []models.Product{product1, product2}

		result := db.Create(&initialProducts)
		err = result.Error

		if err != nil {
			log.Fatal("Ошибка добавления товаров:", err)
		} else {
			log.Println("Начальные товары добавлены")
		}
	}
}

func GetProducts() ([]models.Product, error) {
	var items []models.Product
	result := db.Find(&items)
	err := result.Error
	return items, err
}

func AddProduct(product *models.Product) error {
	result := db.Create(product)
	return result.Error
}

func DeleteProduct(id models.ID) error {
	result := db.Delete(&models.Product{}, id)
	return result.Error
}

func GetProductByID(id models.ID) (models.Product, error) {
	var product models.Product
	result := db.First(&product, id)
	return product, result.Error
}

func UpdateProduct(product *models.Product) error {
	result := db.Model(product).
		Select("Name", "Category", "Price", "Size", "Quantity").
		Updates(product)

	return result.Error
}
