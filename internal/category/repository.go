package category

type CategoryDto struct {
	ID   uint   `gorm:"primaryKey"`
	Code string `gorm:"uniqueIndex;not null"`
	Name string `gorm:"not null"`
}

func (p *CategoryDto) TableName() string {
	return "product_categories"
}
