package catalog

type CatalogResponse struct {
	Total    uint64        `json:"total"`
	Products []ProductItem `json:"products"`
}

type ProductItem struct {
	Code     string  `json:"code"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
}

type ProductDetailResponse struct {
	Code     string        `json:"code"`
	Price    float64       `json:"price"`
	Category CategoryItem  `json:"category"`
	Variants []VariantItem `json:"variants,omitempty"`
}

type CategoryItem struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type VariantItem struct {
	Name  string   `json:"name"`
	SKU   string   `json:"sku"`
	Price *float64 `json:"price,omitempty"`
}
