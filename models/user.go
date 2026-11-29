package models

import "fmt"

type Role = string

type User struct {
	ID    ID
	Name  string
	Login string
	Role  Role
}

func (u User) ShowInfo() {
	fmt.Println("ID покупателя:", u.ID)
	fmt.Println("Имя покупателя:", u.Name)
	fmt.Println("Логин:", u.Login)
	fmt.Println("Роль:", u.Role)
}
