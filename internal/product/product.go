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

type Criteria struct {
	CategoryCode  *string
	PriceLessThan *float64
}

type Repository interface {
	GetAllProducts(offset, limit uint, criteria Criteria) ([]Product, error)
	CountAllProducts(criteria Criteria) (uint64, error)
	GetByCode(code string) (*Product, error)
}

type Service interface {
	Find(offset, limit *uint, criteria Criteria) ([]Product, uint64, error)
	Fetch(code string) (*Product, error)
}
