package categories

type CategoryItemDto struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type CategoryCreateDto struct {
	Name string `json:"name" validate:"required"`
	Code string `json:"code" validate:"required"`
}
