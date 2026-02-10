package product

import (
	"github.com/mytheresa/go-hiring-challenge/internal/category"
	"github.com/shopspring/decimal"
)

type Product struct {
	ID       uint
	Code     string
	Price    decimal.Decimal
	Variants []Variant
	Category *category.Category
}

type Variant struct {
	ID        uint
	ProductID uint
	Name      string
	SKU       string
	Price     *float64
}

type Repository interface {
	GetAllProducts() ([]Product, error)
}

type Service interface {
	Find() ([]Product, error)
}
