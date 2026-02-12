package catalog

type CatalogResponseDto struct {
	Total    uint64           `json:"total"`
	Products []ProductItemDto `json:"products"`
}

type ProductItemDto struct {
	Code     string  `json:"code"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
}

type ProductDetailDto struct {
	Code     string       `json:"code"`
	Price    float64      `json:"price"`
	Category CategoryDto  `json:"category"`
	Variants []VariantDto `json:"variants,omitempty"`
}

type CategoryDto struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type VariantDto struct {
	Name  string   `json:"name"`
	SKU   string   `json:"sku"`
	Price *float64 `json:"price,omitempty"`
}
