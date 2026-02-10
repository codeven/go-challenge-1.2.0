package category

import "gorm.io/gorm"

type CategoryDto struct {
	ID   uint   `gorm:"primaryKey"`
	Code string `gorm:"uniqueIndex;not null"`
	Name string `gorm:"not null"`
}

func (c *CategoryDto) TableName() string {
	return "product_categories"
}

type CategoriesRepository struct {
	db *gorm.DB
}

func NewCategoriesRepository(db *gorm.DB) Repository {
	return &CategoriesRepository{
		db: db,
	}
}

func (r *CategoriesRepository) GetCategoryByID(id uint) (*Category, error) {
	var cat *CategoryDto
	if err := r.db.Where("id = ?", id).Find(&cat).Error; err != nil {
		return nil, err
	}

	if cat != nil {
		return MapToModel(cat), nil
	}

	return nil, nil
}

func MapToModel(dto *CategoryDto) *Category {
	if dto == nil {
		return nil
	}

	return &Category{
		ID:   dto.ID,
		Code: dto.Code,
		Name: dto.Name,
	}
}
