package category

type Category struct {
	ID   uint
	Code string
	Name string
}

type Repository interface {
	GetCategoryByID(id uint) (*Category, error)
	GetAllCategories() ([]Category, error)
	Save(c *Category) error
}

type Service interface {
	Find() ([]Category, error)
	Create(c *Category) error
}
