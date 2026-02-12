package product

import (
	"errors"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/internal/category"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

// mockProductRepository is a mock implementation of product.Repository for testing
type mockProductRepository struct {
	getAllProductsFunc   func(offset, limit uint, criteria Criteria) ([]Product, error)
	countAllProductsFunc func(criteria Criteria) (uint64, error)
	getByCodeFunc        func(code string) (*Product, error)
}

func (m *mockProductRepository) GetAllProducts(offset, limit uint, criteria Criteria) ([]Product, error) {
	if m.getAllProductsFunc != nil {
		return m.getAllProductsFunc(offset, limit, criteria)
	}
	return []Product{}, nil
}

func (m *mockProductRepository) CountAllProducts(criteria Criteria) (uint64, error) {
	if m.countAllProductsFunc != nil {
		return m.countAllProductsFunc(criteria)
	}
	return 0, nil
}

func (m *mockProductRepository) GetByCode(code string) (*Product, error) {
	if m.getByCodeFunc != nil {
		return m.getByCodeFunc(code)
	}
	return nil, nil
}

// mockCategoryRepository is a mock implementation of category.Repository for testing
type mockCategoryRepository struct {
	getCategoryByIDFunc  func(id uint) (*category.Category, error)
	getAllCategoriesFunc func() ([]category.Category, error)
	saveFunc             func(c *category.Category) error
}

func (m *mockCategoryRepository) GetCategoryByID(id uint) (*category.Category, error) {
	if m.getCategoryByIDFunc != nil {
		return m.getCategoryByIDFunc(id)
	}
	return nil, nil
}

func (m *mockCategoryRepository) GetAllCategories() ([]category.Category, error) {
	if m.getAllCategoriesFunc != nil {
		return m.getAllCategoriesFunc()
	}
	return []category.Category{}, nil
}

func (m *mockCategoryRepository) Save(c *category.Category) error {
	if m.saveFunc != nil {
		return m.saveFunc(c)
	}
	return nil
}

func TestNewProductService(t *testing.T) {
	t.Run("creates service with repositories", func(t *testing.T) {
		mockProdRepo := &mockProductRepository{}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)

		assert.NotNil(t, service)
		// Verify it implements the Service interface
		var _ Service = service
	})
}

func TestFind(t *testing.T) {
	t.Run("successful find with products", func(t *testing.T) {
		expectedProducts := []Product{
			{
				ID:    1,
				Code:  "PROD001",
				Price: decimal.NewFromFloat(99.99),
			},
			{
				ID:    2,
				Code:  "PROD002",
				Price: decimal.NewFromFloat(149.99),
			},
		}

		mockProdRepo := &mockProductRepository{
			countAllProductsFunc: func(criteria Criteria) (uint64, error) {
				return 2, nil
			},
			getAllProductsFunc: func(offset, limit uint, criteria Criteria) ([]Product, error) {
				return expectedProducts, nil
			},
		}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)
		products, total, err := service.Find(nil, nil, Criteria{})

		assert.NoError(t, err)
		assert.Equal(t, uint64(2), total)
		assert.Len(t, products, 2)
		assert.Equal(t, "PROD001", products[0].Code)
		assert.Equal(t, "PROD002", products[1].Code)
	})

	t.Run("uses default pagination when no params provided", func(t *testing.T) {
		var capturedOffset, capturedLimit uint

		mockProdRepo := &mockProductRepository{
			countAllProductsFunc: func(criteria Criteria) (uint64, error) {
				return 0, nil
			},
			getAllProductsFunc: func(offset, limit uint, criteria Criteria) ([]Product, error) {
				capturedOffset = offset
				capturedLimit = limit
				return []Product{}, nil
			},
		}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)
		_, _, err := service.Find(nil, nil, Criteria{})

		assert.NoError(t, err)
		assert.Equal(t, uint(DefaultOffset), capturedOffset)
		assert.Equal(t, uint(DefaultLimit), capturedLimit)
	})

	t.Run("respects provided pagination params", func(t *testing.T) {
		var capturedOffset, capturedLimit uint
		offset := uint(20)
		limit := uint(50)

		mockProdRepo := &mockProductRepository{
			countAllProductsFunc: func(criteria Criteria) (uint64, error) {
				return 0, nil
			},
			getAllProductsFunc: func(offset, limit uint, criteria Criteria) ([]Product, error) {
				capturedOffset = offset
				capturedLimit = limit
				return []Product{}, nil
			},
		}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)
		_, _, err := service.Find(&offset, &limit, Criteria{})

		assert.NoError(t, err)
		assert.Equal(t, uint(20), capturedOffset)
		assert.Equal(t, uint(50), capturedLimit)
	})

	t.Run("enforces max limit", func(t *testing.T) {
		var capturedLimit uint
		limit := uint(200) // Exceeds MaxLimit

		mockProdRepo := &mockProductRepository{
			countAllProductsFunc: func(criteria Criteria) (uint64, error) {
				return 0, nil
			},
			getAllProductsFunc: func(offset, limit uint, criteria Criteria) ([]Product, error) {
				capturedLimit = limit
				return []Product{}, nil
			},
		}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)
		_, _, err := service.Find(nil, &limit, Criteria{})

		assert.NoError(t, err)
		assert.Equal(t, uint(MaxLimit), capturedLimit)
	})

	t.Run("enforces min limit", func(t *testing.T) {
		var capturedLimit uint
		limit := uint(0) // Below MinLimit

		mockProdRepo := &mockProductRepository{
			countAllProductsFunc: func(criteria Criteria) (uint64, error) {
				return 0, nil
			},
			getAllProductsFunc: func(offset, limit uint, criteria Criteria) ([]Product, error) {
				capturedLimit = limit
				return []Product{}, nil
			},
		}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)
		_, _, err := service.Find(nil, &limit, Criteria{})

		assert.NoError(t, err)
		assert.Equal(t, uint(MinLimit), capturedLimit)
	})

	t.Run("passes criteria to repository", func(t *testing.T) {
		var capturedCriteria Criteria
		categoryCode := "CAT002"
		priceLessThan := 100.0
		criteria := Criteria{
			CategoryCode:  &categoryCode,
			PriceLessThan: &priceLessThan,
		}

		mockProdRepo := &mockProductRepository{
			countAllProductsFunc: func(criteria Criteria) (uint64, error) {
				capturedCriteria = criteria
				return 0, nil
			},
			getAllProductsFunc: func(offset, limit uint, criteria Criteria) ([]Product, error) {
				return []Product{}, nil
			},
		}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)
		_, _, err := service.Find(nil, nil, criteria)

		assert.NoError(t, err)
		assert.NotNil(t, capturedCriteria.CategoryCode)
		assert.Equal(t, "CAT002", *capturedCriteria.CategoryCode)
		assert.NotNil(t, capturedCriteria.PriceLessThan)
		assert.Equal(t, 100.0, *capturedCriteria.PriceLessThan)
	})

	t.Run("returns error for negative price criteria", func(t *testing.T) {
		negativePrice := -50.0
		criteria := Criteria{
			PriceLessThan: &negativePrice,
		}

		mockProdRepo := &mockProductRepository{}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)
		_, _, err := service.Find(nil, nil, criteria)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "price cannot be negative")
	})

	t.Run("returns error when count fails", func(t *testing.T) {
		mockProdRepo := &mockProductRepository{
			countAllProductsFunc: func(criteria Criteria) (uint64, error) {
				return 0, errors.New("database error")
			},
		}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)
		products, total, err := service.Find(nil, nil, Criteria{})

		assert.Error(t, err)
		assert.Equal(t, uint64(0), total)
		assert.Nil(t, products)
		assert.Contains(t, err.Error(), "database error")
	})

	t.Run("returns error when get all products fails", func(t *testing.T) {
		mockProdRepo := &mockProductRepository{
			countAllProductsFunc: func(criteria Criteria) (uint64, error) {
				return 5, nil
			},
			getAllProductsFunc: func(offset, limit uint, criteria Criteria) ([]Product, error) {
				return nil, errors.New("query error")
			},
		}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)
		products, total, err := service.Find(nil, nil, Criteria{})

		assert.Error(t, err)
		assert.Equal(t, uint64(0), total)
		assert.Nil(t, products)
		assert.Contains(t, err.Error(), "query error")
	})

	t.Run("returns empty array when no products found", func(t *testing.T) {
		mockProdRepo := &mockProductRepository{
			countAllProductsFunc: func(criteria Criteria) (uint64, error) {
				return 0, nil
			},
			getAllProductsFunc: func(offset, limit uint, criteria Criteria) ([]Product, error) {
				return []Product{}, nil
			},
		}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)
		products, total, err := service.Find(nil, nil, Criteria{})

		assert.NoError(t, err)
		assert.Equal(t, uint64(0), total)
		assert.Empty(t, products)
	})

	t.Run("accepts zero price criteria", func(t *testing.T) {
		zeroPrice := 0.0
		criteria := Criteria{
			PriceLessThan: &zeroPrice,
		}

		mockProdRepo := &mockProductRepository{
			countAllProductsFunc: func(criteria Criteria) (uint64, error) {
				return 0, nil
			},
			getAllProductsFunc: func(offset, limit uint, criteria Criteria) ([]Product, error) {
				return []Product{}, nil
			},
		}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)
		_, _, err := service.Find(nil, nil, criteria)

		assert.NoError(t, err)
	})
}

func TestFetch(t *testing.T) {
	t.Run("successfully fetches product by code", func(t *testing.T) {
		expectedProduct := &Product{
			ID:    1,
			Code:  "PROD001",
			Price: decimal.NewFromFloat(10.99),
			Category: &category.Category{
				ID:   1,
				Code: "CAT001",
				Name: "Clothing",
			},
		}

		mockProdRepo := &mockProductRepository{
			getByCodeFunc: func(code string) (*Product, error) {
				if code == "PROD001" {
					return expectedProduct, nil
				}
				return nil, nil
			},
		}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)
		product, err := service.Fetch("PROD001")

		assert.NoError(t, err)
		assert.NotNil(t, product)
		assert.Equal(t, "PROD001", product.Code)
		assert.Equal(t, uint(1), product.ID)
		assert.Equal(t, "10.99", product.Price.String())
		assert.NotNil(t, product.Category)
		assert.Equal(t, uint(1), product.Category.ID)
		assert.Equal(t, "CAT001", product.Category.Code)
		assert.Equal(t, "Clothing", product.Category.Name)
	})

	t.Run("returns nil when product not found", func(t *testing.T) {
		mockProdRepo := &mockProductRepository{
			getByCodeFunc: func(code string) (*Product, error) {
				return nil, nil
			},
		}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)
		product, err := service.Fetch("ABCXYZ")

		assert.NoError(t, err)
		assert.Nil(t, product)
	})

	t.Run("returns error when repository fails", func(t *testing.T) {
		mockProdRepo := &mockProductRepository{
			getByCodeFunc: func(code string) (*Product, error) {
				return nil, errors.New("database connection error")
			},
		}
		mockCatRepo := &mockCategoryRepository{}

		service := NewProductService(mockProdRepo, mockCatRepo)
		product, err := service.Fetch("PROD001")

		assert.Error(t, err)
		assert.Nil(t, product)
		assert.Contains(t, err.Error(), "database connection error")
	})
}

func TestValidatePagination(t *testing.T) {
	mockProdRepo := &mockProductRepository{}
	mockCatRepo := &mockCategoryRepository{}
	service := NewProductService(mockProdRepo, mockCatRepo).(*ProductService)

	t.Run("returns defaults when both params are nil", func(t *testing.T) {
		offset, limit := service.validatePagination(nil, nil)

		assert.Equal(t, uint(DefaultOffset), offset)
		assert.Equal(t, uint(DefaultLimit), limit)
	})

	t.Run("uses provided offset", func(t *testing.T) {
		offset := uint(25)
		resultOffset, resultLimit := service.validatePagination(&offset, nil)

		assert.Equal(t, uint(25), resultOffset)
		assert.Equal(t, uint(DefaultLimit), resultLimit)
	})

	t.Run("uses provided limit within bounds", func(t *testing.T) {
		limit := uint(50)
		resultOffset, resultLimit := service.validatePagination(nil, &limit)

		assert.Equal(t, uint(DefaultOffset), resultOffset)
		assert.Equal(t, uint(50), resultLimit)
	})

	t.Run("uses both provided values", func(t *testing.T) {
		offset := uint(15)
		limit := uint(30)
		resultOffset, resultLimit := service.validatePagination(&offset, &limit)

		assert.Equal(t, uint(15), resultOffset)
		assert.Equal(t, uint(30), resultLimit)
	})

	t.Run("enforces minimum limit", func(t *testing.T) {
		limit := uint(0)
		_, resultLimit := service.validatePagination(nil, &limit)

		assert.Equal(t, uint(MinLimit), resultLimit)
	})

	t.Run("enforces maximum limit", func(t *testing.T) {
		limit := uint(500)
		_, resultLimit := service.validatePagination(nil, &limit)

		assert.Equal(t, uint(MaxLimit), resultLimit)
	})

	t.Run("accepts limit at minimum boundary", func(t *testing.T) {
		limit := uint(MinLimit)
		_, resultLimit := service.validatePagination(nil, &limit)

		assert.Equal(t, uint(MinLimit), resultLimit)
	})

	t.Run("accepts limit at maximum boundary", func(t *testing.T) {
		limit := uint(MaxLimit)
		_, resultLimit := service.validatePagination(nil, &limit)

		assert.Equal(t, uint(MaxLimit), resultLimit)
	})

	t.Run("accepts zero offset", func(t *testing.T) {
		offset := uint(0)
		resultOffset, _ := service.validatePagination(&offset, nil)

		assert.Equal(t, uint(0), resultOffset)
	})

	t.Run("accepts large offset", func(t *testing.T) {
		offset := uint(10000)
		resultOffset, _ := service.validatePagination(&offset, nil)

		assert.Equal(t, uint(10000), resultOffset)
	})
}

func TestValidateCriteria(t *testing.T) {
	mockProdRepo := &mockProductRepository{}
	mockCatRepo := &mockCategoryRepository{}
	service := NewProductService(mockProdRepo, mockCatRepo).(*ProductService)

	t.Run("accepts empty criteria", func(t *testing.T) {
		err := service.validateCriteria(Criteria{})

		assert.NoError(t, err)
	})

	t.Run("accepts valid positive price", func(t *testing.T) {
		price := 100.0
		criteria := Criteria{
			PriceLessThan: &price,
		}

		err := service.validateCriteria(criteria)

		assert.NoError(t, err)
	})

	t.Run("accepts zero price", func(t *testing.T) {
		price := 0.0
		criteria := Criteria{
			PriceLessThan: &price,
		}

		err := service.validateCriteria(criteria)

		assert.NoError(t, err)
	})

	t.Run("rejects negative price", func(t *testing.T) {
		price := -50.0
		criteria := Criteria{
			PriceLessThan: &price,
		}

		err := service.validateCriteria(criteria)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "price cannot be negative")
	})

	t.Run("accepts category code", func(t *testing.T) {
		categoryCode := "CAT002"
		criteria := Criteria{
			CategoryCode: &categoryCode,
		}

		err := service.validateCriteria(criteria)

		assert.NoError(t, err)
	})

	t.Run("accepts both criteria when valid", func(t *testing.T) {
		categoryCode := "CAT002"
		price := 150.0
		criteria := Criteria{
			CategoryCode:  &categoryCode,
			PriceLessThan: &price,
		}

		err := service.validateCriteria(criteria)

		assert.NoError(t, err)
	})

	t.Run("rejects negative price even with valid category", func(t *testing.T) {
		categoryCode := "CAT002"
		price := -10.0
		criteria := Criteria{
			CategoryCode:  &categoryCode,
			PriceLessThan: &price,
		}

		err := service.validateCriteria(criteria)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "price cannot be negative")
	})

	t.Run("accepts very large price", func(t *testing.T) {
		price := 999999.99
		criteria := Criteria{
			PriceLessThan: &price,
		}

		err := service.validateCriteria(criteria)

		assert.NoError(t, err)
	})

	t.Run("accepts very small positive price", func(t *testing.T) {
		price := 0.01
		criteria := Criteria{
			PriceLessThan: &price,
		}

		err := service.validateCriteria(criteria)

		assert.NoError(t, err)
	})
}
