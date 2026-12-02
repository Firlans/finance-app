package categories

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubCategoryRepo struct {
	saveFn            func(ctx context.Context, category *Category) error
	getCategoriesFn   func(ctx context.Context, userID *string, typeCategory string) ([]Category, error)
	getCategoryByIDFn func(ctx context.Context, id int) (*Category, error)
	updateCategoryFn  func(ctx context.Context, category *Category) error
	deleteCategoryFn  func(ctx context.Context, id int) error
}

func (s *stubCategoryRepo) Save(ctx context.Context, category *Category) error {
	return s.saveFn(ctx, category)
}

func (s *stubCategoryRepo) GetCategories(ctx context.Context, userID *string, typeCategory string) ([]Category, error) {
	return s.getCategoriesFn(ctx, userID, typeCategory)
}

func (s *stubCategoryRepo) GetCategoryByID(ctx context.Context, id int) (*Category, error) {
	return s.getCategoryByIDFn(ctx, id)
}

func (s *stubCategoryRepo) UpdateCategory(ctx context.Context, category *Category) error {
	return s.updateCategoryFn(ctx, category)
}

func (s *stubCategoryRepo) DeleteCategory(ctx context.Context, id int) error {
	return s.deleteCategoryFn(ctx, id)
}

func TestMapCategoryDBError(t *testing.T) {
	t.Run("maps unique violation 23505 to ErrCategoryAlreadyExists", func(t *testing.T) {
		pgErr := &pgconn.PgError{Code: "23505", ConstraintName: "idx_categories_user_name_unique"}
		assert.ErrorIs(t, mapCategoryDBError(pgErr), ErrCategoryAlreadyExists)
	})

	t.Run("passes through other errors", func(t *testing.T) {
		otherErr := errors.New("connection failed")
		assert.ErrorIs(t, mapCategoryDBError(otherErr), otherErr)
		assert.NoError(t, mapCategoryDBError(nil))
	})
}

func TestCreateAndUpdateCategoryDuplicateHandling(t *testing.T) {
	createdByUser := map[string]map[string]int{}
	nextID := 1

	repo := &stubCategoryRepo{
		saveFn: func(ctx context.Context, category *Category) error {
			if createdByUser[category.UserID] == nil {
				createdByUser[category.UserID] = map[string]int{}
			}
			if _, exists := createdByUser[category.UserID][category.Name]; exists {
				return ErrCategoryAlreadyExists
			}
			createdByUser[category.UserID][category.Name] = nextID
			category.ID = nextID
			nextID++
			return nil
		},
		getCategoryByIDFn: func(ctx context.Context, id int) (*Category, error) {
			return &Category{ID: id, Name: "old", TypeCategory: "expense"}, nil
		},
		updateCategoryFn: func(ctx context.Context, category *Category) error {
			if category.Name == "duplicate" {
				return ErrCategoryAlreadyExists
			}
			return nil
		},
	}

	uc := NewUseCase(repo, validator.New())
	handler := NewHandler(uc)

	app := fiber.New()
	handler.RegisterRoutes(app, func(c *fiber.Ctx) error {
		c.Locals("user_id", c.Get("X-Test-User"))
		return c.Next()
	}, nil)

	sendReq := func(method, target, userID string, body map[string]any) *http.Response {
		payload, err := json.Marshal(body)
		require.NoError(t, err)
		req := httptest.NewRequest(method, target, bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-User", userID)
		resp, err := app.Test(req)
		require.NoError(t, err)
		return resp
	}

	// User 1 creates "test" -> 201 Created
	resp := sendReq(http.MethodPost, "/api/categories/", "user-1", map[string]any{"name": "test"})
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	// User 2 creates "test" -> 201 Created (different user allowed)
	resp = sendReq(http.MethodPost, "/api/categories/", "user-2", map[string]any{"name": "test"})
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	// User 1 creates "test" again -> 409 Conflict
	resp = sendReq(http.MethodPost, "/api/categories/", "user-1", map[string]any{"name": "test"})
	assert.Equal(t, http.StatusConflict, resp.StatusCode)

	// Update to duplicate name -> 409 Conflict
	resp = sendReq(http.MethodPut, "/api/categories/1", "user-1", map[string]any{"name": "duplicate"})
	assert.Equal(t, http.StatusConflict, resp.StatusCode)
}
