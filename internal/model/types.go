package model

import (
	"fmt"
	"math"
)

// Point represents a single data point in a time series
// with a 64-bit timestamp and a float64 value
type Point struct {
	Timestamp int64   `json:"ts"`
	Value     float64 `json:"value"`
}

// TypedPoint represents a point with a value cast to the declared value type.
type TypedPoint struct {
	Timestamp int64       `json:"ts"`
	Value     interface{} `json:"value"`
}

// Series represents a time series with metadata
type Series struct {
	Name      string  `json:"name"`
	ValueType string  `json:"value_type"`
	Points    []Point `json:"points"`
}

// CreateSeriesRequest represents the request to create a new series
type CreateSeriesRequest struct {
	Name      string `json:"name" binding:"required"`
	ValueType string `json:"value_type" binding:"required"`
}

// InsertPointsRequest represents the request to insert points into a series
type InsertPointsRequest struct {
	SeriesName string  `json:"series" binding:"required"`
	Points     []Point `json:"points" binding:"required,min=1"`
}

// QueryRequest represents a SQL query request
type QueryRequest struct {
	SQL string `json:"sql" binding:"required"`
}

// QueryResult represents the result of a query
type QueryResult struct {
	SeriesName string       `json:"series"`
	Points     []TypedPoint `json:"points"`
	Count      int          `json:"count"`
	Aggregate  string       `json:"aggregate,omitempty"` // M2: AVG, MIN, MAX, etc.
	Value      interface{}  `json:"value,omitempty"`     // M2: Aggregate result
	ValueType  string       `json:"value_type,omitempty"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// NewErrorResponse creates a new error response
func NewErrorResponse(err error, message string) ErrorResponse {
	return ErrorResponse{
		Error:   err.Error(),
		Message: message,
	}
}

// Validate validates a CreateSeriesRequest
func (r *CreateSeriesRequest) Validate() error {
	if r.Name == "" {
		return fmt.Errorf("series name cannot be empty")
	}
	if r.ValueType != "float64" && r.ValueType != "int64" && r.ValueType != "float32" && r.ValueType != "int32" {
		return fmt.Errorf("invalid value_type: must be float64, int64, float32, or int32")
	}
	return nil
}

// Validate validates an InsertPointsRequest
func (r *InsertPointsRequest) Validate() error {
	if r.SeriesName == "" {
		return fmt.Errorf("series name cannot be empty")
	}
	if len(r.Points) == 0 {
		return fmt.Errorf("points cannot be empty")
	}
	return nil
}

// ToTypedPoints converts raw points into type-compliant points for serialization.
func ToTypedPoints(points []Point, valueType string) ([]TypedPoint, error) {
	typed := make([]TypedPoint, len(points))

	for i, p := range points {
		typed[i].Timestamp = p.Timestamp

		switch valueType {
		case "float64":
			typed[i].Value = p.Value
		case "float32":
			typed[i].Value = float32(p.Value)
		case "int64":
			v := math.Round(p.Value)
			if math.Abs(p.Value-v) > 1e-9 {
				return nil, fmt.Errorf("value %v cannot be represented as int64", p.Value)
			}
			typed[i].Value = int64(v)
		case "int32":
			v := math.Round(p.Value)
			if math.Abs(p.Value-v) > 1e-9 {
				return nil, fmt.Errorf("value %v cannot be represented as int32", p.Value)
			}
			if v < math.MinInt32 || v > math.MaxInt32 {
				return nil, fmt.Errorf("value %v is outside int32 range", p.Value)
			}
			typed[i].Value = int32(v)
		default:
			return nil, fmt.Errorf("unsupported value type '%s'", valueType)
		}
	}

	return typed, nil
}
