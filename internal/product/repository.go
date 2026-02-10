package product

import (
	"fmt"

	"github.com/mytheresa/go-hiring-challenge/internal/category"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ProductDto struct {
	ID         uint            `gorm:"primaryKey"`
	Code       string          `gorm:"uniqueIndex;not null"`
	Price      decimal.Decimal `gorm:"type:decimal(10,2);not null"`
	Variants   []VariantDto    `gorm:"foreignKey:ProductID"`
	CategoryID *uint
	Category   *category.CategoryDto `gorm:"foreignKey:CategoryID"`
}

func (p *ProductDto) TableName() string {
	return "products"
}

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

type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) Repository {
	return &ProductsRepository{
		db: db,
	}
}

func (r *ProductsRepository) GetAllProducts(offset, limit uint) ([]Product, error) {
	var productDtos []ProductDto
	if err := r.db.Preload("Variants").Preload("Category").
		Offset(int(offset)).
		Limit(int(limit)).
		Order("updated_at DESC NULLS LAST, created_at DESC").
		Find(&productDtos).Error; err != nil {
		return nil, err
	}

	for i := 0; i < len(productDtos); i++ {
		fmt.Printf("#%d product DTO: %v\n", i, productDtos[i])
	}

	products := make([]Product, len(productDtos))
	for i, pm := range productDtos {
		products[i] = *MapToModel(pm)
	}
	return products, nil
}

func (r *ProductsRepository) CountAllProducts() (uint64, error) {
	var count int64
	if err := r.db.Model(&ProductDto{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return uint64(count), nil
}

func MapToModel(dto ProductDto) *Product {
	return &Product{
		ID:       dto.ID,
		Code:     dto.Code,
		Price:    dto.Price,
		Variants: mapToVariants(dto.Variants),
		Category: category.MapToModel(dto.Category),
	}
}

func mapToVariants(items []VariantDto) []Variant {
	if items == nil {
		return nil
	}

	variants := make([]Variant, len(items))
	for i, vrt := range items {
		v := Variant{
			ID:   vrt.ID,
			Name: vrt.Name,
			SKU:  vrt.SKU,
		}
		if vrt.Price != nil {
			priceVal := vrt.Price.InexactFloat64()
			v.Price = &priceVal
		}

		variants[i] = v
	}

	return variants
}
