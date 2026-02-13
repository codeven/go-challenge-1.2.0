package catalog

import "github.com/mytheresa/go-hiring-challenge/internal/product"

func MapToProductDetailDto(p *product.Product) ProductDetailResponse {
	var variants []VariantItem
	for _, v := range p.Variants {
		var price *float64
		if v.Price != nil {
			val := *v.Price
			price = &val
		} else {
			val := p.Price.InexactFloat64()
			price = &val
		}
		variants = append(variants, VariantItem{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: price,
		})
	}

	var category CategoryItem
	if p.Category != nil {
		category = CategoryItem{
			Code: p.Category.Code,
			Name: p.Category.Name,
		}
	}

	return ProductDetailResponse{
		Code:     p.Code,
		Price:    p.Price.InexactFloat64(),
		Category: category,
		Variants: variants,
	}
}

func MapToProductItemDto(p *product.Product) ProductItem {
	var categoryName string
	if p.Category != nil {
		categoryName = p.Category.Name
	}

	return ProductItem{
		Code:     p.Code,
		Price:    p.Price.InexactFloat64(),
		Category: categoryName,
	}
}
