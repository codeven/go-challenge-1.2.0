package product

import (
	"github.com/mytheresa/go-hiring-challenge/internal/category"
	"github.com/mytheresa/go-hiring-challenge/internal/product/model"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ProductRepository interface {
	GetAllProducts() ([]model.Product, error)
}

type ProductsRepository struct {
	db *gorm.DB
}

// Product represents a product in the catalog.
// It includes a unique code and a price.
type ProductDto struct {
	ID       uint                 `gorm:"primaryKey"`
	Code     string               `gorm:"uniqueIndex;not null"`
	Price    decimal.Decimal      `gorm:"type:decimal(10,2);not null"`
	Variants []VariantDto         `gorm:"foreignKey:ProductID"`
	Category *category.CategoryDto `gorm:"foreignKey:ID"`
}

// Variant represents a product variant in the catalog.
// It includes a unique name, SKU, and an optional price.
// Variants can be used to represent different configurations or options for a product.
type VariantDto struct {
	ID        uint             `gorm:"primaryKey"`
	ProductID uint             `gorm:"not null"`
	Name      string           `gorm:"not null"`
	SKU       string           `gorm:"uniqueIndex;not null"`
	Price     *decimal.Decimal `gorm:"type:decimal(10,2);null"`
}

func (v *VariantDto) TableName() string {
	return "product_variants"
}

func (p *ProductDto) TableName() string {
	return "products"
}

func NewProductsRepository(db *gorm.DB) ProductRepository {
	return &ProductsRepository{
		db: db,
	}
}

func (r *ProductsRepository) GetAllProducts() ([]model.Product, error) {
	var productDtos []ProductDto
	if err := r.db.Preload("Variants").Preload("Category").Find(&productDtos).Error; err != nil {
		return nil, err
	}

	products := make([]model.Product, len(productDtos))
	for i, pm := range productDtos {
		products[i] = *mapToModel(pm)
	}
	return products, nil
}

func mapToModel(dto ProductDto) *model.Product {
	return &model.Product{
		ID:       dto.ID,
		Code:     dto.Code,
		Price:    dto.Price,
		Variants: mapToVariantModels(dto.Variants),
	}
}

func mapToVariantModels(vds []VariantDto) []model.Variant {
	if vds == nil {
		return nil
	}

	variants := make([]model.Variant, len(vds))
	for i, vm := range vds {
		v := model.Variant{
			ID:   vm.ID,
			Name: vm.Name,
			SKU:  vm.SKU,
		}
		if vm.Price != nil {
			priceVal := vm.Price.InexactFloat64()
			v.Price = &priceVal
		}

		variants[i] = v
	}

	return variants
}
