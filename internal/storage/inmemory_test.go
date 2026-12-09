package storage

import (
	"sync"
	"testing"

	"tsdb-go/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewInMemoryStore(t *testing.T) {
	store := NewInMemoryStore()
	assert.NotNil(t, store)
	assert.Equal(t, 0, store.Count())
}

func TestCreateSeries(t *testing.T) {
	store := NewInMemoryStore()

	// Create a new series
	err := store.CreateSeries("test.series", "float64")
	assert.NoError(t, err)
	assert.Equal(t, 1, store.Count())

	// Try to create duplicate series
	err = store.CreateSeries("test.series", "float64")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestInsertPoints(t *testing.T) {
	store := NewInMemoryStore()

	// Create series
	err := store.CreateSeries("match1.PSG.mbappe.speed_kmh", "float64")
	require.NoError(t, err)

	// Insert points
	points := []model.Point{
		{Timestamp: 0, Value: 28.5},
		{Timestamp: 1, Value: 30.2},
		{Timestamp: 2, Value: 29.8},
	}
	err = store.InsertPoints("match1.PSG.mbappe.speed_kmh", points)
	assert.NoError(t, err)

	// Insert into non-existent series
	err = store.InsertPoints("nonexistent", points)
	assert.Error(t, err)
}

func TestInsertPointsSorting(t *testing.T) {
	store := NewInMemoryStore()

	// Create series
	err := store.CreateSeries("test.series", "float64")
	require.NoError(t, err)

	// Insert points in random order
	points := []model.Point{
		{Timestamp: 5, Value: 50.0},
		{Timestamp: 1, Value: 10.0},
		{Timestamp: 3, Value: 30.0},
		{Timestamp: 2, Value: 20.0},
	}
	err = store.InsertPoints("test.series", points)
	require.NoError(t, err)

	// Retrieve all points
	retrieved, _, err := store.SelectRange("test.series", 0, 10)
	require.NoError(t, err)

	// Verify points are sorted by timestamp
	assert.Equal(t, 4, len(retrieved))
	assert.Equal(t, int64(1), retrieved[0].Timestamp)
	assert.Equal(t, int64(2), retrieved[1].Timestamp)
	assert.Equal(t, int64(3), retrieved[2].Timestamp)
	assert.Equal(t, int64(5), retrieved[3].Timestamp)
}

func TestSelectRange(t *testing.T) {
	store := NewInMemoryStore()

	// Create and populate series
	err := store.CreateSeries("test.series", "float64")
	require.NoError(t, err)

	points := []model.Point{
		{Timestamp: 0, Value: 0.0},
		{Timestamp: 1, Value: 1.0},
		{Timestamp: 2, Value: 2.0},
		{Timestamp: 3, Value: 3.0},
		{Timestamp: 4, Value: 4.0},
		{Timestamp: 5, Value: 5.0},
	}
	err = store.InsertPoints("test.series", points)
	require.NoError(t, err)

	// Test range selection
	tests := []struct {
		name     string
		from     int64
		to       int64
		expected int
	}{
		{"full range", 0, 5, 6},
		{"partial range", 1, 3, 3},
		{"single point", 2, 2, 1},
		{"no points", 10, 20, 0},
		{"boundary start", 0, 2, 3},
		{"boundary end", 3, 5, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, _, err := store.SelectRange("test.series", tt.from, tt.to)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, len(result))
		})
	}

	// Test non-existent series
	_, _, err = store.SelectRange("nonexistent", 0, 10)
	assert.Error(t, err)
}

func TestGetSeries(t *testing.T) {
	store := NewInMemoryStore()

	// Create series with points
	err := store.CreateSeries("test.series", "float64")
	require.NoError(t, err)

	points := []model.Point{
		{Timestamp: 0, Value: 10.0},
		{Timestamp: 1, Value: 20.0},
	}
	err = store.InsertPoints("test.series", points)
	require.NoError(t, err)

	// Get series
	series, err := store.GetSeries("test.series")
	require.NoError(t, err)
	assert.Equal(t, "test.series", series.Name)
	assert.Equal(t, "float64", series.ValueType)
	assert.Equal(t, 2, len(series.Points))

	// Get non-existent series
	_, err = store.GetSeries("nonexistent")
	assert.Error(t, err)
}

func TestListSeries(t *testing.T) {
	store := NewInMemoryStore()

	// Empty store
	list := store.ListSeries()
	assert.Equal(t, 0, len(list))

	// Create multiple series
	store.CreateSeries("series.a", "float64")
	store.CreateSeries("series.b", "float64")
	store.CreateSeries("series.c", "float64")

	list = store.ListSeries()
	assert.Equal(t, 3, len(list))
	// Verify alphabetical sorting
	assert.Equal(t, "series.a", list[0])
	assert.Equal(t, "series.b", list[1])
	assert.Equal(t, "series.c", list[2])
}

func TestDeleteSeries(t *testing.T) {
	store := NewInMemoryStore()

	// Create series
	err := store.CreateSeries("test.series", "float64")
	require.NoError(t, err)
	assert.Equal(t, 1, store.Count())

	// Delete series
	err = store.DeleteSeries("test.series")
	assert.NoError(t, err)
	assert.Equal(t, 0, store.Count())

	// Delete non-existent series
	err = store.DeleteSeries("nonexistent")
	assert.Error(t, err)
}

func TestConcurrency(t *testing.T) {
	store := NewInMemoryStore()

	// Create series
	err := store.CreateSeries("concurrent.series", "float64")
	require.NoError(t, err)

	// Concurrent writes
	var wg sync.WaitGroup
	numGoroutines := 10
	pointsPerGoroutine := 100

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(offset int) {
			defer wg.Done()
			points := make([]model.Point, pointsPerGoroutine)
			for j := 0; j < pointsPerGoroutine; j++ {
				points[j] = model.Point{
					Timestamp: int64(offset*pointsPerGoroutine + j),
					Value:     float64(offset*pointsPerGoroutine + j),
				}
			}
			store.InsertPoints("concurrent.series", points)
		}(i)
	}

	wg.Wait()

	// Verify all points were inserted
	series, err := store.GetSeries("concurrent.series")
	require.NoError(t, err)
	assert.Equal(t, numGoroutines*pointsPerGoroutine, len(series.Points))

	// Verify points are sorted
	for i := 1; i < len(series.Points); i++ {
		assert.LessOrEqual(t, series.Points[i-1].Timestamp, series.Points[i].Timestamp)
	}
}

func TestPointCount(t *testing.T) {
	store := NewInMemoryStore()

	// Empty store
	assert.Equal(t, 0, store.PointCount())

	// Create series and add points
	store.CreateSeries("series1", "float64")
	store.InsertPoints("series1", []model.Point{
		{Timestamp: 0, Value: 1.0},
		{Timestamp: 1, Value: 2.0},
	})

	store.CreateSeries("series2", "float64")
	store.InsertPoints("series2", []model.Point{
		{Timestamp: 0, Value: 3.0},
		{Timestamp: 1, Value: 4.0},
		{Timestamp: 2, Value: 5.0},
	})

	assert.Equal(t, 5, store.PointCount())
}
