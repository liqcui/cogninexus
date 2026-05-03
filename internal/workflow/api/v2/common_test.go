package v2

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestGetPaginationParams(t *testing.T) {
	tests := []struct {
		name        string
		queryParams string
		wantPage    int
		wantPerPage int
	}{
		{
			name:        "default pagination",
			queryParams: "",
			wantPage:    1,
			wantPerPage: 20,
		},
		{
			name:        "custom page and per_page",
			queryParams: "?page=3&per_page=50",
			wantPage:    3,
			wantPerPage: 50,
		},
		{
			name:        "page only",
			queryParams: "?page=5",
			wantPage:    1, // When per_page is missing, binding fails and defaults are used
			wantPerPage: 20,
		},
		{
			name:        "per_page only",
			queryParams: "?per_page=100",
			wantPage:    1,
			wantPerPage: 20, // When page is missing, binding fails and defaults are used
		},
		{
			name:        "invalid page (negative)",
			queryParams: "?page=-1",
			wantPage:    1,
			wantPerPage: 20,
		},
		{
			name:        "invalid per_page (zero)",
			queryParams: "?per_page=0",
			wantPage:    1,
			wantPerPage: 20,
		},
		{
			name:        "per_page exceeds max",
			queryParams: "?per_page=200",
			wantPage:    1,
			wantPerPage: 20, // Should default to 20
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			req, _ := http.NewRequest("GET", "/test"+tt.queryParams, nil)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			params := GetPaginationParams(c)

			assert.Equal(t, tt.wantPage, params.Page)
			assert.Equal(t, tt.wantPerPage, params.PerPage)
		})
	}
}

func TestCalculateOffset(t *testing.T) {
	tests := []struct {
		name    string
		page    int
		perPage int
		want    int
	}{
		{
			name:    "first page",
			page:    1,
			perPage: 20,
			want:    0,
		},
		{
			name:    "second page",
			page:    2,
			perPage: 20,
			want:    20,
		},
		{
			name:    "fifth page with 50 per page",
			page:    5,
			perPage: 50,
			want:    200,
		},
		{
			name:    "page 10 with 100 per page",
			page:    10,
			perPage: 100,
			want:    900,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateOffset(tt.page, tt.perPage)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSuccessResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	data := map[string]interface{}{
		"id":   "123",
		"name": "test",
	}

	SuccessResponse(c, data)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"success":true`)
	assert.Contains(t, w.Body.String(), `"id":"123"`)
	assert.Contains(t, w.Body.String(), `"name":"test"`)
}

func TestSuccessMessageResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	SuccessMessageResponse(c, "Operation completed", map[string]interface{}{"count": 5})

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"success":true`)
	assert.Contains(t, w.Body.String(), `"message":"Operation completed"`)
	assert.Contains(t, w.Body.String(), `"count":5`)
}

func TestBadRequestResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	err := errors.New("invalid input")

	BadRequestResponse(c, err)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), `"success":false`)
	assert.Contains(t, w.Body.String(), `"invalid input"`)
}

func TestNotFoundResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	err := errors.New("resource not found")

	NotFoundResponse(c, err)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Body.String(), `"success":false`)
	assert.Contains(t, w.Body.String(), `"resource not found"`)
}

func TestInternalErrorResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	err := errors.New("internal server error")

	InternalErrorResponse(c, err)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), `"success":false`)
	assert.Contains(t, w.Body.String(), `"internal server error"`)
}

func TestPaginatedSuccessResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	data := []map[string]string{
		{"id": "1", "name": "item1"},
		{"id": "2", "name": "item2"},
	}

	PaginatedSuccessResponse(c, data, 25, 2, 10)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, `"success":true`)
	assert.Contains(t, body, `"total":25`)
	assert.Contains(t, body, `"page":2`)
	assert.Contains(t, body, `"per_page":10`)
	assert.Contains(t, body, `"id":"1"`)
	assert.Contains(t, body, `"id":"2"`)
}

func TestErrorResponse(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		err        error
	}{
		{
			name:       "400 error",
			statusCode: http.StatusBadRequest,
			err:        errors.New("bad request"),
		},
		{
			name:       "404 error",
			statusCode: http.StatusNotFound,
			err:        errors.New("not found"),
		},
		{
			name:       "500 error",
			statusCode: http.StatusInternalServerError,
			err:        errors.New("server error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			ErrorResponse(c, tt.statusCode, tt.err)

			assert.Equal(t, tt.statusCode, w.Code)
			assert.Contains(t, w.Body.String(), `"success":false`)
			assert.Contains(t, w.Body.String(), tt.err.Error())
		})
	}
}

// Benchmark tests
func BenchmarkGetPaginationParams(b *testing.B) {
	gin.SetMode(gin.TestMode)
	req, _ := http.NewRequest("GET", "/test?page=5&per_page=50", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		_ = GetPaginationParams(c)
	}
}

func BenchmarkCalculateOffset(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = CalculateOffset(10, 20)
	}
}

func BenchmarkSuccessResponse(b *testing.B) {
	gin.SetMode(gin.TestMode)
	data := map[string]interface{}{"test": "data"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		SuccessResponse(c, data)
	}
}
