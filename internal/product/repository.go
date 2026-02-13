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

func (r *ProductsRepository) GetAllProducts(offset, limit uint, criteria Criteria) ([]Product, error) {
	model := r.processCriteria(&criteria)

	var productDtos []ProductDto
	if err := model.
		Preload("Variants").
		Preload("Category").
		Offset(int(offset)).
		Limit(int(limit)).
		Order("products.updated_at DESC NULLS LAST, products.created_at DESC").
		Find(&productDtos).Error; err != nil {
		return nil, fmt.Errorf("failed to get all products: %w", err)
	}

	products := make([]Product, len(productDtos))
	for i, pm := range productDtos {
		products[i] = *MapToModel(pm)
	}
	return products, nil
}

func (r *ProductsRepository) CountAllProducts(criteria Criteria) (uint64, error) {
	model := r.processCriteria(&criteria)

	var count int64
	if err := model.Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count products: %w", err)
	}
	return uint64(count), nil
}

func (r *ProductsRepository) GetByCode(code string) (*Product, error) {
	var productDto ProductDto
	if err := r.db.
		Preload("Variants").
		Preload("Category").
		Where("code = ?", code).
		First(&productDto).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get product by code: %w", err)
	}

	product := MapToModel(productDto)
	return product, nil
}

func (r *ProductsRepository) processCriteria(criteria *Criteria) *gorm.DB {
	model := r.db.Model(&ProductDto{})

	if criteria.CategoryCode != nil {
		model = model.Joins("JOIN product_categories ON product_categories.id = products.category_id").
			Where("product_categories.code = ?", *criteria.CategoryCode)
	}

	if criteria.PriceLessThan != nil {
		model = model.Where("products.price < ?", *criteria.PriceLessThan)
	}

	return model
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
