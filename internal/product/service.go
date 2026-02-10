package product

import (
	"github.com/mytheresa/go-hiring-challenge/internal/category"
)

type ProductService struct {
	productRepo  Repository
	categoryRepo category.Repository
}

func NewProductService(prodRepo Repository, catRepo category.Repository) Service {
	return &ProductService{
		productRepo:  prodRepo,
		categoryRepo: catRepo,
	}
}

func (s *ProductService) Find() ([]Product, error) {
	products, err := s.productRepo.GetAllProducts()
	if err != nil {
		return nil, err
	}

	return products, nil
}
