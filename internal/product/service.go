package product

import (
	"fmt"

	"github.com/mytheresa/go-hiring-challenge/internal/category"
)

const DefaultOffset = 0
const DefaultLimit = 10
const MaxLimit = 100
const MinLimit = 1

type ProductService struct {
	productRepo  Repository
	categoryRepo category.Repository
}

// NewProductService creates a new product service with the provided repositories.
func NewProductService(prodRepo Repository, catRepo category.Repository) Service {
	return &ProductService{
		productRepo:  prodRepo,
		categoryRepo: catRepo,
	}
}

func (s *ProductService) Find(offset, limit *uint, criteria Criteria) ([]Product, uint64, error) {

	validOffset, validLimit := s.validatePagination(offset, limit)

	if err := s.validateCriteria(criteria); err != nil {
		return nil, 0, err
	}

	count, err := s.productRepo.CountAllProducts(criteria)
	if err != nil {
		return nil, 0, err
	}

	products, err := s.productRepo.GetAllProducts(validOffset, validLimit, criteria)
	if err != nil {
		return nil, 0, err
	}

	return products, count, nil
}

func (s *ProductService) Fetch(code string) (*Product, error) {
	return s.productRepo.GetByCode(code)
}

func (s *ProductService) validatePagination(offset, limit *uint) (uint, uint) {
	var validOffset uint = DefaultOffset
	var validLimit uint = DefaultLimit

	if offset != nil {
		validOffset = *offset
	}

	if limit != nil {
		if *limit < MinLimit {
			validLimit = MinLimit
		} else if *limit > MaxLimit {
			validLimit = MaxLimit
		} else {
			validLimit = *limit
		}
	}

	return validOffset, validLimit
}

func (s *ProductService) validateCriteria(criteria Criteria) error {
	if criteria.PriceLessThan != nil && *criteria.PriceLessThan < 0 {
		return fmt.Errorf("price cannot be negative")
	}

	return nil
}
