package model

type Variant struct {
	ID        uint
	ProductID uint
	Name      string
	SKU       string
	Price     *float64
}
