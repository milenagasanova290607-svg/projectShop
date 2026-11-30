package middleware

import (
	"errors"
	"log"
	"net/http"
	"projectShop/auth"

	"gorm.io/gorm"
)

func RequireRole(role string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := auth.GetCurrentUser(r)

		if errors.Is(err, http.ErrNoCookie) ||
			errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "Необходимо войти в аккаунт", http.StatusUnauthorized)
			return
		}

		if err != nil {
			log.Println("Ошибка получения пользователя:", err)
			http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
			return
		}

		if user.Role != role {
			http.Error(w, "Доступ запрещён", http.StatusForbidden)
			return
		}

		next(w, r)
	}
}
