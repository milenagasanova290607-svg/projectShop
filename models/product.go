package models

import "fmt"

type Money = int
type ID = int

type Product struct {
	ID       ID
	Name     string
	Category string
	Price    Money
	Size     string
	Quantity int
}

func (p Product) ShowInfo() {
	fmt.Println("ID товара:", p.ID)
	fmt.Println("Название товара:", p.Name)
	fmt.Println("Категория товара:", p.Category)
	fmt.Println("Цена:", p.Price)
	fmt.Println("Размер:", p.Size)
	fmt.Println("Количество:", p.Quantity)
}

func (p *Product) ChangePrice(newPrice int) {
	p.Price = newPrice
}

func (p *Product) ChangeQuantity(newQuantity int) {
	p.Quantity = newQuantity
}
