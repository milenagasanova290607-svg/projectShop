package auth

import (
	"net/http"
	"projectShop/database"
	"projectShop/models"
)

func GetCurrentUser(r *http.Request) (models.User, error) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return models.User{}, err
	}

	session, exists := GetSession(cookie.Value)
	if !exists {
		return models.User{}, http.ErrNoCookie
	}

	user, err := database.GetUserByID(session.UserID)
	return user, err
}
