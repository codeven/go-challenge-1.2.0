package catalog

type CatalogResponseDto struct {
	Total    uint64      `json:"total"`
	Products []ProductItemDto `json:"products"`
}

type ProductItemDto struct {
	Code  string  `json:"code"`
	Price float64 `json:"price"`
	Category string `json:"category"`
}
