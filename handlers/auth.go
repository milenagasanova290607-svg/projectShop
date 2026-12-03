package handlers

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"projectShop/auth"
	"projectShop/database"
	"projectShop/models"
	"projectShop/templates"

	"gorm.io/gorm"
)

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)

	if r.Method == http.MethodGet {
		http.ServeFileFS(w, r, templates.Files, "register.html")
		return
	}

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Ошибка обработки формы", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(r.PostFormValue("name"))
	login := strings.TrimSpace(r.PostFormValue("login"))
	password := r.PostFormValue("password")

	if name == "" || login == "" || password == "" {
		http.Error(w, "Заполните все поля", http.StatusBadRequest)
		return
	}

	if len(password) < 8 {
		http.Error(w, "Пароль должен содержать минимум 8 символов", http.StatusBadRequest)
		return
	}

	_, err = database.GetUserByLogin(login)
	if err == nil {
		http.Error(w, "Этот логин уже занят", http.StatusConflict)
		return
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Println("Ошибка поиска пользователя")
		http.Error(w, "Ошибка проверки логина", http.StatusInternalServerError)
		return
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		log.Println("Ошибка хеширования пароля:", err)
		http.Error(w, "Ошибка регистрации пользователя", http.StatusInternalServerError)
		return
	}

	user := models.User{
		Name:         name,
		Login:        login,
		PasswordHash: hash,
		Role:         "client",
	}

	err = database.AddUser(&user)
	if err != nil {
		log.Println("Ошибка добавления пользователя")
		http.Error(w, "Ошибка добавления пользователя", http.StatusInternalServerError)
		return
	}

	log.Println("Зарегистрирован новый пользователь, ID:", user.ID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)

	if r.Method == http.MethodGet {
		http.ServeFileFS(w, r, templates.Files, "login.html")
		return
	}

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Ошибка обработки формы", http.StatusBadRequest)
		return
	}

	login := strings.TrimSpace(r.PostFormValue("login"))
	password := r.PostFormValue("password")

	if login == "" || password == "" {
		http.Error(w, "Заполните все поля", http.StatusBadRequest)
		return
	}

	user, err := database.GetUserByLogin(login)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Неверный логин или пароль", http.StatusUnauthorized)
		return
	}
	if err != nil {
		log.Println("Ошибка поиска пользователя")
		http.Error(w, "Ошибка входа", http.StatusInternalServerError)
		return
	}

	if !auth.CheckPassword(password, user.PasswordHash) {
		http.Error(w, "Неверный логин или пароль", http.StatusUnauthorized)
		return
	}

	token, err := auth.CreateSession(user.ID)
	if err != nil {
		log.Println("Ошибка создания сессии:")
		http.Error(w, "Ошибка создания сессии", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})

	log.Println("Успешный вход, ID пользователя:", user.ID)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("session_id")

	if err == nil {
		auth.DeleteSession(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
