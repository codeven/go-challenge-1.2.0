package categories

import (
	"encoding/json"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/internal/category"
)

type CategoriesHandler struct {
	service category.Service
}

func NewCategoriesHandler(srv category.Service) *CategoriesHandler {
	return &CategoriesHandler{service: srv}
}

func (h *CategoriesHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.Find()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return all the categories as a JSON response
	categoryDtos := make([]CategoryItemDto, len(categories))
	for i, c := range categories {
		 categoryDtos[i] = MapToCategoryDto(&c)
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(categoryDtos); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *CategoriesHandler) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var req CategoryCreateDto
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	newCategory := MapToCategoryModel(&req)

	if err := h.service.Create(&newCategory); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
