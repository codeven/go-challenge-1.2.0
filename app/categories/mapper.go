package categories

import "github.com/mytheresa/go-hiring-challenge/internal/category"

func MapToCategoryDto(c *category.Category) CategoryItemDto {
	return CategoryItemDto{
		Name: c.Name,
		Code: c.Code,
	}
}

func MapToCategoryModel(dto *CategoryCreateDto) category.Category {
	return category.Category{
		Name: dto.Name,
		Code: dto.Code,
	}
}
