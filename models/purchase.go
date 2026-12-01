package models

type Purchase struct {
	ID        ID
	UserID    ID
	User      User
	ProductID ID
	Product   Product
	Quantity  int
	Price     Money
	Status    string
}
