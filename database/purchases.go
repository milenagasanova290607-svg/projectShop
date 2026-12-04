package database

import (
	"projectShop/models"

	"gorm.io/gorm"

	"errors"
)

var ErrEmptyCart = errors.New("Корзина пуста")
var ErrNotEnoughStock = errors.New("Недостаточно товара на складе")

func AddPurchase(purchase *models.Purchase) error {
	result := db.Create(purchase)
	return result.Error
}

func GetCart(userID models.ID) ([]models.Purchase, error) { //ID - алиас (int), []models.Purchase - слайс структур покупок
	var purchases []models.Purchase
	result := db.Preload("Product").
		Where("user_id = ? AND status = ?", userID, "cart").
		Find(&purchases)

	return purchases, result.Error
}

func DeletePurchase(id models.ID, userID models.ID) error {
	result := db.Where(
		"id = ? AND user_id = ? AND status = ?",
		id, userID, "cart",
	).Delete(&models.Purchase{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func UpdatePurchaseQuantity(id models.ID, userID models.ID, quantity int) error {
	result := db.Model(&models.Purchase{}).
		Where("id = ? AND user_id = ? AND status = ?", id, userID, "cart").
		Update("quantity", quantity)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func GetPurchaseByID(id models.ID, userID models.ID) (models.Purchase, error) {
	var purchase models.Purchase

	result := db.Preload("Product").
		Where("id = ? AND user_id = ? AND status = ?", id, userID, "cart").
		First(&purchase)

	return purchase, result.Error
}

func Checkout(userID models.ID) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var purchases []models.Purchase
		result := tx.Where("user_id = ? AND status = ?", userID, "cart").
			Find(&purchases)
		if result.Error != nil {
			return result.Error
		}
		if len(purchases) == 0 {
			return ErrEmptyCart
		}
		for _, purchase := range purchases {
			if purchase.Quantity <= 0 {
				return errors.New("Некорректное количество товара")
			}

			var product models.Product

			result := tx.First(&product, purchase.ProductID)
			if result.Error != nil {
				return result.Error
			}

			if purchase.Quantity > product.Quantity {
				return ErrNotEnoughStock
			}

			newQuantity := product.Quantity - purchase.Quantity

			result = tx.Model(&models.Product{}).
				Where("id = ? AND quantity = ?", product.ID, product.Quantity).
				Update("quantity", newQuantity)

			if result.Error != nil {
				return result.Error
			}

			if result.RowsAffected == 0 {
				return ErrNotEnoughStock
			}
			result = tx.Model(&models.Purchase{}).
				Where("id = ? AND user_id = ? AND status = ?",
					purchase.ID, userID, "cart").
				Updates(map[string]interface{}{
					"status": "ordered",
					"price":  product.Price,
				})

			if result.Error != nil {
				return result.Error
			}

			if result.RowsAffected == 0 {
				return gorm.ErrRecordNotFound
			}
		}
		return nil
	})
}

func GetPurchases() ([]models.Purchase, error) {
	var purchases []models.Purchase
	result := db.Preload("Product").Preload("User").Find(&purchases)

	return purchases, result.Error

}

func AdminUpdatePurchase(id models.ID, quantity int) error {
	var purchase models.Purchase

	result := db.Preload("Product").Where("id = ? AND status = ?", id, "cart").First(&purchase)
	if result.Error != nil {
		return result.Error
	}

	if quantity <= 0 || quantity > purchase.Product.Quantity {
		return ErrNotEnoughStock
	}

	result = db.Model(&models.Purchase{}).
		Where("id = ? AND status = ?", id, "cart").
		Update("quantity", quantity)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func AdminAddPurchase(userID models.ID, productID models.ID, quantity int) error {
	user, err := GetUserByID(userID)
	if err != nil {
		return err
	}

	if user.Role != "client" {
		return errors.New("Пользователь не является клиентом")
	}

	product, err := GetProductByID(productID)
	if err != nil {
		return err
	}

	if quantity <= 0 || quantity > product.Quantity {
		return ErrNotEnoughStock
	}

	purchase := models.Purchase{
		UserID:    userID,
		ProductID: productID,
		Quantity:  quantity,
		Price:     product.Price,
		Status:    "cart",
	}

	return AddPurchase(&purchase)
}

func AdminDeletePurchase(id models.ID) error {
	result := db.Where("id = ? AND status = ?", id, "cart").
		Delete(&models.Purchase{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
