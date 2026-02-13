package categories

import "github.com/mytheresa/go-hiring-challenge/internal/category"

func MapToCategoryDto(c *category.Category) CategoryItemResponse {
	return CategoryItemResponse{
		Name: c.Name,
		Code: c.Code,
	}
}

func MapToCategoryModel(dto *CategoryCreateRequest) category.Category {
	return category.Category{
		Name: dto.Name,
		Code: dto.Code,
	}
}
