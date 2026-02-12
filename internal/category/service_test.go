package category

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

// mockCategoryRepository is a mock implementation of category.Repository for testing
type mockCategoryRepository struct {
	getCategoryByIDFunc  func(id uint) (*Category, error)
	getAllCategoriesFunc func() ([]Category, error)
	saveFunc             func(c *Category) error
}

func (m *mockCategoryRepository) GetCategoryByID(id uint) (*Category, error) {
	if m.getCategoryByIDFunc != nil {
		return m.getCategoryByIDFunc(id)
	}
	return nil, nil
}

func (m *mockCategoryRepository) GetAllCategories() ([]Category, error) {
	if m.getAllCategoriesFunc != nil {
		return m.getAllCategoriesFunc()
	}
	return []Category{}, nil
}

func (m *mockCategoryRepository) Save(c *Category) error {
	if m.saveFunc != nil {
		return m.saveFunc(c)
	}
	return nil
}

func TestNewCategoryService(t *testing.T) {
	t.Run("creates service with repository", func(t *testing.T) {
		mockRepo := &mockCategoryRepository{}

		service := NewCategoryService(mockRepo)

		assert.NotNil(t, service)
		// Verify it implements the Service interface
		var _ Service = service
	})
}

func TestFind(t *testing.T) {
	t.Run("successful find with categories", func(t *testing.T) {
		expectedCategories := []Category{
			{
				ID:   1,
				Code: "CAT001",
				Name: "Clothing",
			},
			{
				ID:   2,
				Code: "CAT002",
				Name: "Shoes",
			},
			{
				ID:   3,
				Code: "CAT003",
				Name: "Accessories",
			},
		}

		mockRepo := &mockCategoryRepository{
			getAllCategoriesFunc: func() ([]Category, error) {
				return expectedCategories, nil
			},
		}

		service := NewCategoryService(mockRepo)
		categories, err := service.Find()

		assert.NoError(t, err)
		assert.Len(t, categories, 3)
		assert.Equal(t, "CAT001", categories[0].Code)
		assert.Equal(t, "Clothing", categories[0].Name)
		assert.Equal(t, "CAT002", categories[1].Code)
		assert.Equal(t, "Shoes", categories[1].Name)
		assert.Equal(t, "CAT003", categories[2].Code)
		assert.Equal(t, "Accessories", categories[2].Name)
	})

	t.Run("successful find with empty list", func(t *testing.T) {
		mockRepo := &mockCategoryRepository{
			getAllCategoriesFunc: func() ([]Category, error) {
				return []Category{}, nil
			},
		}

		service := NewCategoryService(mockRepo)
		categories, err := service.Find()

		assert.NoError(t, err)
		assert.Empty(t, categories)
		assert.Len(t, categories, 0)
	})

	t.Run("handles repository error", func(t *testing.T) {
		expectedError := errors.New("database connection failed")

		mockRepo := &mockCategoryRepository{
			getAllCategoriesFunc: func() ([]Category, error) {
				return nil, expectedError
			},
		}

		service := NewCategoryService(mockRepo)
		categories, err := service.Find()

		assert.Error(t, err)
		assert.Equal(t, expectedError, err)
		assert.Nil(t, categories)
	})
}

func TestCreate(t *testing.T) {
	t.Run("successful create", func(t *testing.T) {
		newCategory := &Category{
			Code: "CAT004",
			Name: "Electronics",
		}

		var savedCategory *Category
		mockRepo := &mockCategoryRepository{
			saveFunc: func(c *Category) error {
				savedCategory = c
				return nil
			},
		}

		service := NewCategoryService(mockRepo)
		err := service.Create(newCategory)

		assert.NoError(t, err)
		assert.NotNil(t, savedCategory)
		assert.Equal(t, "CAT004", savedCategory.Code)
		assert.Equal(t, "Electronics", savedCategory.Name)
	})

	t.Run("handles repository save error", func(t *testing.T) {
		newCategory := &Category{
			Code: "duplicate",
			Name: "Duplicate Category",
		}
		expectedError := errors.New("unique constraint violation")

		mockRepo := &mockCategoryRepository{
			saveFunc: func(c *Category) error {
				return expectedError
			},
		}

		service := NewCategoryService(mockRepo)
		err := service.Create(newCategory)

		assert.Error(t, err)
		assert.Equal(t, expectedError, err)
	})

	t.Run("creates category with all fields", func(t *testing.T) {
		newCategory := &Category{
			ID:   10,
			Code: "CAT005",
			Name: "Sports",
		}

		var savedCategory *Category
		mockRepo := &mockCategoryRepository{
			saveFunc: func(c *Category) error {
				savedCategory = c
				return nil
			},
		}

		service := NewCategoryService(mockRepo)
		err := service.Create(newCategory)

		assert.NoError(t, err)
		assert.NotNil(t, savedCategory)
		assert.Equal(t, uint(10), savedCategory.ID)
		assert.Equal(t, "CAT005", savedCategory.Code)
		assert.Equal(t, "Sports", savedCategory.Name)
	})

	t.Run("rejects nil category", func(t *testing.T) {
		mockRepo := &mockCategoryRepository{
			saveFunc: func(c *Category) error {
				return nil
			},
		}

		service := NewCategoryService(mockRepo)
		err := service.Create(nil)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "category cannot be nil")
	})

	t.Run("rejects empty code", func(t *testing.T) {
		newCategory := &Category{
			Code: "",
			Name: "Valid Name",
		}

		mockRepo := &mockCategoryRepository{
			saveFunc: func(c *Category) error {
				return nil
			},
		}

		service := NewCategoryService(mockRepo)
		err := service.Create(newCategory)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "category code cannot be empty")
	})

	t.Run("rejects empty name", func(t *testing.T) {
		newCategory := &Category{
			Code: "CAT006",
			Name: "",
		}

		mockRepo := &mockCategoryRepository{
			saveFunc: func(c *Category) error {
				return nil
			},
		}

		service := NewCategoryService(mockRepo)
		err := service.Create(newCategory)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "category name cannot be empty")
	})

	t.Run("validation error prevents repository save", func(t *testing.T) {
		newCategory := &Category{
			Code: "",
			Name: "Valid Name",
		}

		saveCalled := false
		mockRepo := &mockCategoryRepository{
			saveFunc: func(c *Category) error {
				saveCalled = true
				return nil
			},
		}

		service := NewCategoryService(mockRepo)
		err := service.Create(newCategory)

		assert.Error(t, err)
		assert.False(t, saveCalled, "Save should not be called when validation fails")
	})
}
