package category

type Category struct {
	ID   uint
	Code string
	Name string
}

type Repository interface {
	GetCategoryByID(id uint) (*Category, error)
}
