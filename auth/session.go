package auth

import (
	"projectShop/models"
	"sync"
	"time"

	"crypto/rand"
	"encoding/hex"
)

type Session struct {
	UserID    models.ID
	ExpiresAt time.Time
}

var sessions = make(map[string]Session)

var mu sync.Mutex

func CreateSession(userID models.ID) (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	token := hex.EncodeToString(bytes)
	expiresAt := time.Now().Add(24 * time.Hour)

	session := Session{
		UserID:    userID,
		ExpiresAt: expiresAt,
	}

	mu.Lock()
	sessions[token] = session
	mu.Unlock()
	return token, nil
}

func GetSession(token string) (Session, bool) {
	mu.Lock()
	defer mu.Unlock()

	session, exists := sessions[token]
	if !exists {
		return Session{}, false
	}
	if !time.Now().Before(session.ExpiresAt) {
		delete(sessions, token) // defer откладывает выполнение вызова функции или метода до завершения текущей функции
		return Session{}, false
	}
	return session, true
}

func DeleteSession(token string) {
	mu.Lock() // захватили блокировку мьютиска
	defer mu.Unlock()
	delete(sessions, token)

}
