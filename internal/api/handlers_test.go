package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"tsdb-go/internal/model"
	"tsdb-go/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestRouter() (*gin.Engine, *storage.InMemoryStore) {
	gin.SetMode(gin.TestMode)
	store := storage.NewInMemoryStore()
	router := SetupRouter(store)
	return router, store
}

func TestCreateSeries(t *testing.T) {
	router, _ := setupTestRouter()

	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		checkResponse  func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "valid series creation",
			requestBody: model.CreateSeriesRequest{
				Name:      "match1.PSG.mbappe.speed_kmh",
				ValueType: "float64",
			},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Equal(t, "Series created successfully", response["message"])
			},
		},
		{
			name: "invalid value type",
			requestBody: model.CreateSeriesRequest{
				Name:      "test.series",
				ValueType: "invalid",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "empty series name",
			requestBody: model.CreateSeriesRequest{
				Name:      "",
				ValueType: "float64",
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/series", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.checkResponse != nil {
				tt.checkResponse(t, w)
			}
		})
	}
}

func TestInsertPoints(t *testing.T) {
	router, store := setupTestRouter()

	// Create a series first
	store.CreateSeries("test.series", "float64")

	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
	}{
		{
			name: "valid points insertion",
			requestBody: model.InsertPointsRequest{
				SeriesName: "test.series",
				Points: []model.Point{
					{Timestamp: 0, Value: 10.0},
					{Timestamp: 1, Value: 20.0},
				},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "series not found",
			requestBody: model.InsertPointsRequest{
				SeriesName: "nonexistent",
				Points: []model.Point{
					{Timestamp: 0, Value: 10.0},
				},
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "empty points",
			requestBody: model.InsertPointsRequest{
				SeriesName: "test.series",
				Points:     []model.Point{},
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/points", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestGetSeriesRange(t *testing.T) {
	router, store := setupTestRouter()

	// Setup test data
	store.CreateSeries("test.series", "float64")
	store.InsertPoints("test.series", []model.Point{
		{Timestamp: 0, Value: 0.0},
		{Timestamp: 1, Value: 1.0},
		{Timestamp: 2, Value: 2.0},
		{Timestamp: 3, Value: 3.0},
	})

	tests := []struct {
		name           string
		url            string
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "valid range query",
			url:            "/series/test.series?from=0&to=2",
			expectedStatus: http.StatusOK,
			expectedCount:  3,
		},
		{
			name:           "missing from parameter",
			url:            "/series/test.series?to=2",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "missing to parameter",
			url:            "/series/test.series?from=0",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "series not found",
			url:            "/series/nonexistent?from=0&to=10",
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", tt.url, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Equal(t, float64(tt.expectedCount), response["count"])
			}
		})
	}
}

func TestExecuteQuery(t *testing.T) {
	router, store := setupTestRouter()

	// Setup test data
	store.CreateSeries("match1.PSG.mbappe.speed_kmh", "float64")
	store.InsertPoints("match1.PSG.mbappe.speed_kmh", []model.Point{
		{Timestamp: 0, Value: 28.5},
		{Timestamp: 1, Value: 30.2},
		{Timestamp: 2, Value: 29.8},
	})

	tests := []struct {
		name           string
		sql            string
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "valid SQL query",
			sql:            "SELECT * FROM match1.PSG.mbappe.speed_kmh WHERE time BETWEEN 0 AND 2",
			expectedStatus: http.StatusOK,
			expectedCount:  3,
		},
		{
			name:           "partial range",
			sql:            "SELECT * FROM match1.PSG.mbappe.speed_kmh WHERE time BETWEEN 1 AND 1",
			expectedStatus: http.StatusOK,
			expectedCount:  1,
		},
		{
			name:           "invalid SQL syntax",
			sql:            "INVALID QUERY",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "empty SQL",
			sql:            "",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reqBody := model.QueryRequest{SQL: tt.sql}
			body, _ := json.Marshal(reqBody)
			req, _ := http.NewRequest("POST", "/query", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response model.QueryResult
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Equal(t, tt.expectedCount, response.Count)
			}
		})
	}
}

func TestListSeries(t *testing.T) {
	router, store := setupTestRouter()

	// Create some series
	store.CreateSeries("series1", "float64")
	store.CreateSeries("series2", "float64")

	req, _ := http.NewRequest("GET", "/series", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, float64(2), response["count"])
}

func TestGetHealth(t *testing.T) {
	router, store := setupTestRouter()

	// Add some data
	store.CreateSeries("test", "float64")
	store.InsertPoints("test", []model.Point{{Timestamp: 0, Value: 1.0}})

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, "healthy", response["status"])
	assert.Equal(t, float64(1), response["series_count"])
	assert.Equal(t, float64(1), response["points_count"])
}

func TestGetDashboard(t *testing.T) {
	router, _ := setupTestRouter()

	req, _ := http.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "FootDB")
}
