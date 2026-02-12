package catalog

import "github.com/mytheresa/go-hiring-challenge/internal/product"

func MapToProductDetailDto(p *product.Product) ProductDetailDto {
	var variants []VariantDto
	for _, v := range p.Variants {
		var price *float64
		if v.Price != nil {
			val := *v.Price
			price = &val
		} else {
			val :=  p.Price.InexactFloat64()
			price = &val
		}
		variants = append(variants, VariantDto{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: price,
		})
	}

	var category CategoryDto
	if p.Category != nil {
		category = CategoryDto{
			Code: p.Category.Code,
			Name: p.Category.Name,
		}
	}

	return ProductDetailDto{
		Code:     p.Code,
		Price:    p.Price.InexactFloat64(),
		Category: category,
		Variants: variants,
	}
}

func MapToProductItemDto(p *product.Product) ProductItemDto {
	var categoryName string
	if p.Category != nil {
		categoryName = p.Category.Name
	}

	return ProductItemDto{
		Code:     p.Code,
		Price:    p.Price.InexactFloat64(),
		Category: categoryName,
	}
}
