package categories

type CategoryItemResponse struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type CategoryCreateRequest struct {
	Name string `json:"name" validate:"required"`
	Code string `json:"code" validate:"required"`
}
