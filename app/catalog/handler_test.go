package catalog

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCatalogHandler_HandleGet(t *testing.T) {
	t.Run("successful get all products with default pagination", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewCatalogHandler(mockRepo)

		categoryID := uint(1)
		products := []models.Product{
			{
				ID:         1,
				Code:       "PROD001",
				Price:      decimal.NewFromFloat(10.99),
				CategoryID: &categoryID,
				Category: &models.Category{
					ID:   categoryID,
					Code: "CLOTHING",
					Name: "Clothing",
				},
			},
			{
				ID:         2,
				Code:       "PROD002",
				Price:      decimal.NewFromFloat(12.49),
				CategoryID: nil,
				Category:   nil,
			},
		}

		mockRepo.On("GetProductsWithFilters", mock.MatchedBy(func(f models.ProductFilters) bool {
			return f.Offset == 0 && f.Limit == 10 && f.CategoryCode == nil && f.PriceLessThan == nil
		})).Return(products, int64(2), nil)

		req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		mockRepo.AssertExpectations(t)
	})

	t.Run("successful get products with pagination", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewCatalogHandler(mockRepo)

		products := []models.Product{
			{
				ID:    1,
				Code:  "PROD001",
				Price: decimal.NewFromFloat(10.99),
			},
		}

		mockRepo.On("GetProductsWithFilters", mock.MatchedBy(func(f models.ProductFilters) bool {
			return f.Offset == 5 && f.Limit == 20
		})).Return(products, int64(10), nil)

		req := httptest.NewRequest(http.MethodGet, "/catalog?offset=5&limit=20", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("pagination limit validation - minimum", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewCatalogHandler(mockRepo)

		mockRepo.On("GetProductsWithFilters", mock.MatchedBy(func(f models.ProductFilters) bool {
			return f.Limit == 1
		})).Return([]models.Product{}, int64(0), nil)

		req := httptest.NewRequest(http.MethodGet, "/catalog?limit=0", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("pagination limit validation - maximum", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewCatalogHandler(mockRepo)

		mockRepo.On("GetProductsWithFilters", mock.MatchedBy(func(f models.ProductFilters) bool {
			return f.Limit == 100
		})).Return([]models.Product{}, int64(0), nil)

		req := httptest.NewRequest(http.MethodGet, "/catalog?limit=150", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("filter by category", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewCatalogHandler(mockRepo)

		products := []models.Product{
			{
				ID:    1,
				Code:  "PROD001",
				Price: decimal.NewFromFloat(10.99),
			},
		}

		mockRepo.On("GetProductsWithFilters", mock.MatchedBy(func(f models.ProductFilters) bool {
			return f.CategoryCode != nil && *f.CategoryCode == "CLOTHING"
		})).Return(products, int64(1), nil)

		req := httptest.NewRequest(http.MethodGet, "/catalog?category=CLOTHING", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("filter by price less than", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewCatalogHandler(mockRepo)

		products := []models.Product{
			{
				ID:    1,
				Code:  "PROD001",
				Price: decimal.NewFromFloat(10.99),
			},
		}

		mockRepo.On("GetProductsWithFilters", mock.MatchedBy(func(f models.ProductFilters) bool {
			return f.PriceLessThan != nil && *f.PriceLessThan == 15.0
		})).Return(products, int64(1), nil)

		req := httptest.NewRequest(http.MethodGet, "/catalog?price_less_than=15.0", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("filter by category and price", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewCatalogHandler(mockRepo)

		products := []models.Product{}

		mockRepo.On("GetProductsWithFilters", mock.MatchedBy(func(f models.ProductFilters) bool {
			return f.CategoryCode != nil && *f.CategoryCode == "CLOTHING" &&
				f.PriceLessThan != nil && *f.PriceLessThan == 20.0
		})).Return(products, int64(0), nil)

		req := httptest.NewRequest(http.MethodGet, "/catalog?category=CLOTHING&price_less_than=20.0", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("products with category in response", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewCatalogHandler(mockRepo)

		categoryID := uint(1)
		products := []models.Product{
			{
				ID:         1,
				Code:       "PROD001",
				Price:      decimal.NewFromFloat(10.99),
				CategoryID: &categoryID,
				Category: &models.Category{
					ID:   categoryID,
					Code: "CLOTHING",
					Name: "Clothing",
				},
			},
		}

		mockRepo.On("GetProductsWithFilters", mock.Anything).Return(products, int64(1), nil)

		req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("database error", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewCatalogHandler(mockRepo)

		mockRepo.On("GetProductsWithFilters", mock.Anything).Return([]models.Product{}, int64(0), assert.AnError)

		req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("invalid offset parameter", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewCatalogHandler(mockRepo)

		mockRepo.On("GetProductsWithFilters", mock.MatchedBy(func(f models.ProductFilters) bool {
			return f.Offset == 0
		})).Return([]models.Product{}, int64(0), nil)

		req := httptest.NewRequest(http.MethodGet, "/catalog?offset=invalid", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("negative offset parameter", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewCatalogHandler(mockRepo)

		mockRepo.On("GetProductsWithFilters", mock.MatchedBy(func(f models.ProductFilters) bool {
			return f.Offset == 0
		})).Return([]models.Product{}, int64(0), nil)

		req := httptest.NewRequest(http.MethodGet, "/catalog?offset=-5", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("invalid price_less_than parameter", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewCatalogHandler(mockRepo)

		mockRepo.On("GetProductsWithFilters", mock.MatchedBy(func(f models.ProductFilters) bool {
			return f.PriceLessThan == nil
		})).Return([]models.Product{}, int64(0), nil)

		req := httptest.NewRequest(http.MethodGet, "/catalog?price_less_than=invalid", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		mockRepo.AssertExpectations(t)
	})
}
