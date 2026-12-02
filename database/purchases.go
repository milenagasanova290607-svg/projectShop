package database

import (
	"projectShop/models"

	"gorm.io/gorm"
)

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
	return result.Error
}
