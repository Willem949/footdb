package storage

import (
	"fmt"
	"sort"
	"sync"

	"tsdb-go/internal/model"
)

// InMemoryStore is a thread-safe in-memory storage for time series data
type InMemoryStore struct {
	mu      sync.RWMutex
	series  map[string]*model.Series
	indexes map[string][]int // For faster time-based lookups
}

// NewInMemoryStore creates a new InMemoryStore
func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		series:  make(map[string]*model.Series),
		indexes: make(map[string][]int),
	}
}

// CreateSeries creates a new time series
func (s *InMemoryStore) CreateSeries(name, valueType string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.series[name]; exists {
		return fmt.Errorf("series '%s' already exists", name)
	}

	s.series[name] = &model.Series{
		Name:      name,
		ValueType: valueType,
		Points:    make([]model.Point, 0),
	}

	return nil
}

// InsertPoints inserts points into a time series
// Points are automatically sorted by timestamp
func (s *InMemoryStore) InsertPoints(seriesName string, points []model.Point) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	series, exists := s.series[seriesName]
	if !exists {
		return fmt.Errorf("series '%s' does not exist", seriesName)
	}

	normalized, err := normalizePoints(series.ValueType, points)
	if err != nil {
		return err
	}

	// Append new points
	series.Points = append(series.Points, normalized...)

	// Sort points by timestamp to maintain chronological order
	sort.Slice(series.Points, func(i, j int) bool {
		return series.Points[i].Timestamp < series.Points[j].Timestamp
	})

	return nil
}

// SelectRange retrieves points within a time range [from, to]
func (s *InMemoryStore) SelectRange(seriesName string, from, to int64) ([]model.Point, string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	series, exists := s.series[seriesName]
	if !exists {
		return nil, "", fmt.Errorf("series '%s' does not exist", seriesName)
	}

	// Binary search for start index
	startIdx := sort.Search(len(series.Points), func(i int) bool {
		return series.Points[i].Timestamp >= from
	})

	// Binary search for end index
	endIdx := sort.Search(len(series.Points), func(i int) bool {
		return series.Points[i].Timestamp > to
	})

	// No points in range
	if startIdx >= len(series.Points) || startIdx >= endIdx {
		return []model.Point{}, series.ValueType, nil
	}

	// Return slice of points in range
	result := make([]model.Point, endIdx-startIdx)
	copy(result, series.Points[startIdx:endIdx])

	return result, series.ValueType, nil
}

// GetSeries retrieves a series by name
func (s *InMemoryStore) GetSeries(name string) (*model.Series, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	series, exists := s.series[name]
	if !exists {
		return nil, fmt.Errorf("series '%s' does not exist", name)
	}

	// Return a copy to prevent external modifications
	seriesCopy := &model.Series{
		Name:      series.Name,
		ValueType: series.ValueType,
		Points:    make([]model.Point, len(series.Points)),
	}
	copy(seriesCopy.Points, series.Points)

	return seriesCopy, nil
}

// ListSeries returns all series names
func (s *InMemoryStore) ListSeries() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	names := make([]string, 0, len(s.series))
	for name := range s.series {
		names = append(names, name)
	}

	sort.Strings(names)
	return names
}

// DeleteSeries deletes a series
func (s *InMemoryStore) DeleteSeries(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.series[name]; !exists {
		return fmt.Errorf("series '%s' does not exist", name)
	}

	delete(s.series, name)
	delete(s.indexes, name)

	return nil
}

// DeleteRange removes points in the inclusive range [from, to] and returns the number removed
func (s *InMemoryStore) DeleteRange(seriesName string, from, to int64) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	series, exists := s.series[seriesName]
	if !exists {
		return 0, fmt.Errorf("series '%s' does not exist", seriesName)
	}

	// Find start and end indices
	startIdx := sort.Search(len(series.Points), func(i int) bool {
		return series.Points[i].Timestamp >= from
	})
	endIdx := sort.Search(len(series.Points), func(i int) bool {
		return series.Points[i].Timestamp > to
	})

	if startIdx >= len(series.Points) || startIdx >= endIdx {
		return 0, nil
	}

	removed := endIdx - startIdx
	// Remove slice
	newPoints := make([]model.Point, 0, len(series.Points)-removed)
	newPoints = append(newPoints, series.Points[:startIdx]...)
	if endIdx < len(series.Points) {
		newPoints = append(newPoints, series.Points[endIdx:]...)
	}
	series.Points = newPoints

	return removed, nil
}

// Count returns the number of series
func (s *InMemoryStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.series)
}

// PointCount returns the total number of points across all series
func (s *InMemoryStore) PointCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	total := 0
	for _, series := range s.series {
		total += len(series.Points)
	}

	return total
}
