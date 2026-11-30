package database

import "projectShop/models"

func AddUser(user *models.User) error {
	result := db.Create(user)
	return result.Error
}

func GetUserByLogin(login string) (models.User, error) {
	var user models.User
	result := db.Where("login = ?", login).First(&user)
	return user, result.Error
}
