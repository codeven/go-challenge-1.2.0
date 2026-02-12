package category

import "errors"

type CategoryService struct {
	repo Repository
}

func NewCategoryService(repo Repository) Service {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) Find() ([]Category, error) {
	return s.repo.GetAllCategories()
}

func (s *CategoryService) Create(c *Category) error {
	if err := validateCategory(c); err != nil {
		return err
	}
	return s.repo.Save(c)
}

func validateCategory(c *Category) error {
	if c == nil {
		return errors.New("category cannot be nil")
	}
	if c.Code == "" {
		return errors.New("category code cannot be empty")
	}
	if c.Name == "" {
		return errors.New("category name cannot be empty")
	}
	return nil
}
