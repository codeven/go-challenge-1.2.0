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

func (r *CategoriesRepository) GetAllCategories() ([]Category, error) {
	var categoryDtos []CategoryDto
	if err := r.db.Order("name").Find(&categoryDtos).Error; err != nil {
		return nil, err
	}
	categories := make([]Category, len(categoryDtos))
	for i, dto := range categoryDtos {
		categories[i] = *MapToModel(&dto)
	}
	return categories, nil
}

func (r *CategoriesRepository) Save(c *Category) error {
	dto := CategoryDto{
		Code: c.Code,
		Name: c.Name,
	}

	return r.db.Save(&dto).Error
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
