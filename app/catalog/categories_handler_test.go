package catalog

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockCategoriesRepository is a mock implementation of CategoriesRepository
type MockCategoriesRepository struct {
	mock.Mock
}

func (m *MockCategoriesRepository) GetAllCategories() ([]models.Category, error) {
	args := m.Called()
	return args.Get(0).([]models.Category), args.Error(1)
}

func (m *MockCategoriesRepository) GetCategoryByCode(code string) (*models.Category, error) {
	args := m.Called(code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Category), args.Error(1)
}

func (m *MockCategoriesRepository) CreateCategory(category *models.Category) error {
	args := m.Called(category)
	return args.Error(0)
}

func TestCategoriesHandler_HandleGet(t *testing.T) {
	t.Run("successful get all categories", func(t *testing.T) {
		mockRepo := new(MockCategoriesRepository)
		handler := NewCategoriesHandler(mockRepo)

		categories := []models.Category{
			{ID: 1, Code: "CLOTHING", Name: "Clothing"},
			{ID: 2, Code: "SHOES", Name: "Shoes"},
			{ID: 3, Code: "ACCESSORIES", Name: "Accessories"},
		}

		mockRepo.On("GetAllCategories").Return(categories, nil)

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		var response CategoriesResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Len(t, response.Categories, 3)
		assert.Equal(t, "CLOTHING", response.Categories[0].Code)
		assert.Equal(t, "Clothing", response.Categories[0].Name)

		mockRepo.AssertExpectations(t)
	})

	t.Run("database error", func(t *testing.T) {
		mockRepo := new(MockCategoriesRepository)
		handler := NewCategoriesHandler(mockRepo)

		mockRepo.On("GetAllCategories").Return([]models.Category{}, assert.AnError)

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)

		mockRepo.AssertExpectations(t)
	})
}

func TestCategoriesHandler_HandlePost(t *testing.T) {
	t.Run("successful create category", func(t *testing.T) {
		mockRepo := new(MockCategoriesRepository)
		handler := NewCategoriesHandler(mockRepo)

		categoryReq := CategoryRequest{
			Code: "ELECTRONICS",
			Name: "Electronics",
		}

		reqBody, _ := json.Marshal(categoryReq)
		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBuffer(reqBody))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		mockRepo.On("CreateCategory", mock.MatchedBy(func(c *models.Category) bool {
			return c.Code == "ELECTRONICS" && c.Name == "Electronics"
		})).Return(nil).Run(func(args mock.Arguments) {
			category := args.Get(0).(*models.Category)
			category.ID = 4
		})

		handler.HandlePost(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		var response CategoryResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "ELECTRONICS", response.Code)
		assert.Equal(t, "Electronics", response.Name)

		mockRepo.AssertExpectations(t)
	})

	t.Run("invalid request body", func(t *testing.T) {
		mockRepo := new(MockCategoriesRepository)
		handler := NewCategoriesHandler(mockRepo)

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString("invalid json"))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		handler.HandlePost(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)

		var errorResponse map[string]string
		err := json.Unmarshal(rec.Body.Bytes(), &errorResponse)
		assert.NoError(t, err)
		assert.Equal(t, "invalid request body", errorResponse["error"])

		mockRepo.AssertNotCalled(t, "CreateCategory")
	})

	t.Run("missing required fields", func(t *testing.T) {
		mockRepo := new(MockCategoriesRepository)
		handler := NewCategoriesHandler(mockRepo)

		categoryReq := CategoryRequest{
			Code: "",
			Name: "Electronics",
		}

		reqBody, _ := json.Marshal(categoryReq)
		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBuffer(reqBody))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		handler.HandlePost(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)

		var errorResponse map[string]string
		err := json.Unmarshal(rec.Body.Bytes(), &errorResponse)
		assert.NoError(t, err)
		assert.Equal(t, "code and name are required", errorResponse["error"])

		mockRepo.AssertNotCalled(t, "CreateCategory")
	})
}
