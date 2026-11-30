package models

import "fmt"

type Role = string

type User struct {
	ID           ID
	Name         string `gorm:"not null"`
	PasswordHash string `gorm:"not null"`
	Login        string `gorm:"uniqueIndex;not null"`
	Role         Role   `gorm:"not null"`
}

func (u User) ShowInfo() {
	fmt.Println("ID покупателя:", u.ID)
	fmt.Println("Имя покупателя:", u.Name)
	fmt.Println("Логин:", u.Login)
	fmt.Println("Роль:", u.Role)
}
