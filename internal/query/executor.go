package query

import (
	"fmt"
	"math"
	"strings"

	"tsdb-go/internal/model"
)

// Storage is an interface for the storage layer
type Storage interface {
	SelectRange(seriesName string, from, to int64) ([]model.Point, string, error)
	GetSeries(name string) (*model.Series, error)
}

// Expanded storage methods used by executor for DELETE operations
// (kept as local interface to avoid coupling packages)
type storageDeleteHelper interface {
	DeleteSeries(name string) error
	DeleteRange(seriesName string, from, to int64) (int, error)
	CreateSeries(name, valueType string) error
	InsertPoints(seriesName string, points []model.Point) error
}

// Executor executes parsed queries against the storage
type Executor struct {
	storage Storage
	parser  *Parser
}

// NewExecutor creates a new query executor
func NewExecutor(storage Storage) *Executor {
	return &Executor{
		storage: storage,
		parser:  NewParser(),
	}
}

// Execute executes a SQL query string
func (e *Executor) Execute(sql string) (*model.QueryResult, error) {
	// Parse the query
	query, err := e.parser.Parse(sql)
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}

	// Validate the query
	if err := query.Validate(); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Execute based on query type
	switch query.Type {
	case "SELECT":
		return e.executeSelect(query)
	case "DELETE":
		return e.executeDelete(query)
	default:
		return nil, fmt.Errorf("unsupported query type: %s", query.Type)
	}
}

// executeSelect executes a SELECT query
func (e *Executor) executeSelect(query *Query) (*model.QueryResult, error) {
	var points []model.Point
	var valueType string
	var err error

	// If using legacy format with From/To
	if query.From > 0 || query.To > 0 {
		points, valueType, err = e.storage.SelectRange(query.SeriesName, query.From, query.To)
	} else {
		// Get all points from series
		series, err := e.storage.GetSeries(query.SeriesName)
		if err != nil {
			return nil, fmt.Errorf("execution error: %w", err)
		}
		points = series.Points
		valueType = series.ValueType
	}

	if err != nil {
		return nil, fmt.Errorf("execution error: %w", err)
	}

	// Apply conditions (M2 feature)
	if len(query.Conditions) > 0 {
		points = e.applyConditions(points, query.Conditions)
	}

	// Apply aggregates (M2 feature)
	if query.Aggregate != "" {
		return e.applyAggregate(query.SeriesName, query.Aggregate, valueType, points)
	}

	typedPoints, err := model.ToTypedPoints(points, valueType)
	if err != nil {
		return nil, fmt.Errorf("conversion error: %w", err)
	}

	return &model.QueryResult{
		SeriesName: query.SeriesName,
		Points:     typedPoints,
		Count:      len(points),
		ValueType:  valueType,
	}, nil
}

// applyConditions filters points based on WHERE conditions
func (e *Executor) applyConditions(points []model.Point, conditions []Condition) []model.Point {
	filtered := []model.Point{}

	for _, point := range points {
		match := true
		for _, cond := range conditions {
			var fieldValue float64
			if cond.Field == "time" {
				fieldValue = float64(point.Timestamp)
			} else if cond.Field == "value" {
				fieldValue = point.Value
			}

			switch cond.Operator {
			case "BETWEEN":
				if fieldValue < cond.From || fieldValue > cond.To {
					match = false
				}
			case "=":
				if fieldValue != cond.Value {
					match = false
				}
			case "<":
				if fieldValue >= cond.Value {
					match = false
				}
			case ">":
				if fieldValue <= cond.Value {
					match = false
				}
			case "<=":
				if fieldValue > cond.Value {
					match = false
				}
			case ">=":
				if fieldValue < cond.Value {
					match = false
				}
			}

			if !match {
				break
			}
		}

		if match {
			filtered = append(filtered, point)
		}
	}

	return filtered
}

// executeDelete executes a DELETE query against storage.
// Supports full-series delete (no WHERE), time BETWEEN deletes, and
// arbitrary condition deletes (by filtering and rewriting the series).
func (e *Executor) executeDelete(query *Query) (*model.QueryResult, error) {
	// Ensure the storage implements delete helpers
	sd, ok := e.storage.(storageDeleteHelper)
	if !ok {
		// If underlying storage doesn't implement deletes, return error
		return nil, fmt.Errorf("storage does not support delete operations")
	}

	// No conditions -> full series delete
	if len(query.Conditions) == 0 && query.From == 0 && query.To == 0 {
		if err := sd.DeleteSeries(query.SeriesName); err != nil {
			return nil, fmt.Errorf("execution error: %w", err)
		}
		return &model.QueryResult{SeriesName: query.SeriesName, Count: 0}, nil
	}

	// If single BETWEEN on time (legacy or parsed), use DeleteRange
	if len(query.Conditions) == 1 && strings.ToLower(query.Conditions[0].Field) == "time" && query.Conditions[0].Operator == "BETWEEN" {
		from := int64(query.Conditions[0].From)
		to := int64(query.Conditions[0].To)
		removed, err := sd.DeleteRange(query.SeriesName, from, to)
		if err != nil {
			return nil, fmt.Errorf("execution error: %w", err)
		}
		return &model.QueryResult{SeriesName: query.SeriesName, Count: removed}, nil
	}

	// General conditional deletes: load series, compute remaining points, rewrite series
	series, err := e.storage.GetSeries(query.SeriesName)
	if err != nil {
		return nil, fmt.Errorf("execution error: %w", err)
	}

	// Points to delete are those matching conditions
	toDelete := e.applyConditions(series.Points, query.Conditions)
	if len(toDelete) == 0 {
		return &model.QueryResult{SeriesName: query.SeriesName, Count: 0}, nil
	}

	// Build a map of points to delete for quick lookup (timestamp|value)
	keys := make(map[string]struct{}, len(toDelete))
	for _, p := range toDelete {
		k := fmt.Sprintf("%d|%v", p.Timestamp, p.Value)
		keys[k] = struct{}{}
	}

	remaining := make([]model.Point, 0, len(series.Points)-len(toDelete))
	for _, p := range series.Points {
		k := fmt.Sprintf("%d|%v", p.Timestamp, p.Value)
		if _, found := keys[k]; !found {
			remaining = append(remaining, p)
		}
	}

	// Rewrite series: delete and recreate then insert remaining points
	if err := sd.DeleteSeries(query.SeriesName); err != nil {
		return nil, fmt.Errorf("execution error: %w", err)
	}
	if err := sd.CreateSeries(query.SeriesName, series.ValueType); err != nil {
		return nil, fmt.Errorf("execution error: %w", err)
	}
	if len(remaining) > 0 {
		if err := sd.InsertPoints(query.SeriesName, remaining); err != nil {
			return nil, fmt.Errorf("execution error: %w", err)
		}
	}

	return &model.QueryResult{SeriesName: query.SeriesName, Count: len(toDelete)}, nil
}

// applyAggregate computes aggregate functions on points
func (e *Executor) applyAggregate(seriesName, aggregate, valueType string, points []model.Point) (*model.QueryResult, error) {
	if len(points) == 0 {
		return &model.QueryResult{
			SeriesName: seriesName,
			Points:     []model.TypedPoint{},
			Count:      0,
			Aggregate:  aggregate,
			Value:      aggregateZeroValue(aggregate, valueType),
			ValueType:  valueType,
		}, nil
	}

	var result float64

	switch aggregate {
	case "AVG":
		sum := 0.0
		for _, p := range points {
			sum += p.Value
		}
		result = sum / float64(len(points))

	case "SUM":
		sum := 0.0
		for _, p := range points {
			sum += p.Value
		}
		result = sum

	case "MIN":
		result = points[0].Value
		for _, p := range points {
			if p.Value < result {
				result = p.Value
			}
		}

	case "MAX":
		result = points[0].Value
		for _, p := range points {
			if p.Value > result {
				result = p.Value
			}
		}

	case "COUNT":
		result = float64(len(points))

	default:
		return nil, fmt.Errorf("unsupported aggregate function: %s", aggregate)
	}

	return &model.QueryResult{
		SeriesName: seriesName,
		Points:     []model.TypedPoint{},
		Count:      len(points),
		Aggregate:  aggregate,
		Value:      formatAggregateResult(result, aggregate, valueType),
		ValueType:  valueType,
	}, nil
}

// ExecuteQuery is a convenience method that combines parsing and execution
func (e *Executor) ExecuteQuery(sql string) (*model.QueryResult, error) {
	return e.Execute(sql)
}

func aggregateZeroValue(aggregate, valueType string) interface{} {
	switch aggregate {
	case "COUNT":
		return int64(0)
	case "AVG":
		if valueType == "float32" {
			return float32(0)
		}
		return float64(0)
	case "SUM", "MIN", "MAX":
		return formatAggregateResult(0, aggregate, valueType)
	default:
		return float64(0)
	}
}

func formatAggregateResult(result float64, aggregate, valueType string) interface{} {
	switch aggregate {
	case "COUNT":
		return int64(result)
	case "AVG":
		if valueType == "float32" {
			return float32(result)
		}
		return result
	default:
		switch valueType {
		case "float64":
			return result
		case "float32":
			return float32(result)
		case "int64":
			return int64(math.Round(result))
		case "int32":
			return int32(math.Round(result))
		default:
			return result
		}
	}
}
