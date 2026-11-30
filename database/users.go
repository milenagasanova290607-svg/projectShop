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

func GetUserByID(id models.ID) (models.User, error) {
	var user models.User
	result := db.First(&user, id)
	return user, result.Error
}
