package storage

import "tsdb-go/internal/model"

// Store defines the common operations supported by the storage layer.
// Both in-memory and persistent stores must implement this interface.
type Store interface {
	CreateSeries(name, valueType string) error
	InsertPoints(seriesName string, points []model.Point) error
	SelectRange(seriesName string, from, to int64) ([]model.Point, string, error)
	GetSeries(name string) (*model.Series, error)
	ListSeries() []string
	DeleteSeries(name string) error
	// DeleteRange removes all points in [from, to] and returns the number of points removed.
	DeleteRange(seriesName string, from, to int64) (int, error)
	Count() int
	PointCount() int
}
