package catalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// MockProductsRepository is a mock implementation of ProductsRepository
type MockProductsRepository struct {
	mock.Mock
}

func (m *MockProductsRepository) GetAllProducts() ([]models.Product, error) {
	args := m.Called()
	return args.Get(0).([]models.Product), args.Error(1)
}

func (m *MockProductsRepository) GetProductByCode(code string) (*models.Product, error) {
	args := m.Called(code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Product), args.Error(1)
}

func (m *MockProductsRepository) GetProductsWithFilters(filters models.ProductFilters) ([]models.Product, int64, error) {
	args := m.Called(filters)
	return args.Get(0).([]models.Product), args.Get(1).(int64), args.Error(2)
}

func TestProductHandler_HandleGet(t *testing.T) {
	t.Run("successful product details with category and variants", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewProductHandler(mockRepo)

		categoryID := uint(1)
		category := &models.Category{
			ID:   categoryID,
			Code: "CLOTHING",
			Name: "Clothing",
		}

		product := &models.Product{
			ID:         1,
			Code:       "PROD001",
			Price:      decimal.NewFromFloat(10.99),
			CategoryID: &categoryID,
			Category:   category,
			Variants: []models.Variant{
				{
					ID:        1,
					ProductID: 1,
					Name:      "Variant A",
					SKU:       "SKU001A",
					Price:     decimal.NewFromFloat(11.99),
				},
				{
					ID:        2,
					ProductID: 1,
					Name:      "Variant B",
					SKU:       "SKU001B",
					Price:     decimal.Zero,
				},
			},
		}

		mockRepo.On("GetProductByCode", "PROD001").Return(product, nil)

		req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		var response ProductDetailsResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "PROD001", response.Code)
		assert.Equal(t, 10.99, response.Price)
		assert.NotNil(t, response.Category)
		assert.Equal(t, "CLOTHING", response.Category.Code)
		assert.Equal(t, "Clothing", response.Category.Name)
		assert.Len(t, response.Variants, 2)
		assert.Equal(t, "Variant A", response.Variants[0].Name)
		assert.Equal(t, 11.99, response.Variants[0].Price)
		assert.Equal(t, "Variant B", response.Variants[1].Name)
		assert.Equal(t, 10.99, response.Variants[1].Price) // Inherited from product

		mockRepo.AssertExpectations(t)
	})

	t.Run("product not found", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewProductHandler(mockRepo)

		mockRepo.On("GetProductByCode", "PROD999").Return(nil, gorm.ErrRecordNotFound)

		req := httptest.NewRequest(http.MethodGet, "/catalog/PROD999", nil)
		req.SetPathValue("code", "PROD999")
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		var errorResponse map[string]string
		err := json.Unmarshal(rec.Body.Bytes(), &errorResponse)
		assert.NoError(t, err)
		assert.Equal(t, "product not found", errorResponse["error"])

		mockRepo.AssertExpectations(t)
	})

	t.Run("missing product code", func(t *testing.T) {
		mockRepo := new(MockProductsRepository)
		handler := NewProductHandler(mockRepo)

		req := httptest.NewRequest(http.MethodGet, "/catalog/", nil)
		req.SetPathValue("code", "")
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		var errorResponse map[string]string
		err := json.Unmarshal(rec.Body.Bytes(), &errorResponse)
		assert.NoError(t, err)
		assert.Equal(t, "product code is required", errorResponse["error"])

		mockRepo.AssertNotCalled(t, "GetProductByCode")
	})
}

