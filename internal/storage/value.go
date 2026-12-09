package storage

import (
	"fmt"
	"math"

	"tsdb-go/internal/model"
)

const epsilon = 1e-9

// normalizePoints ensures the values match the declared value type.
// Returns a new slice with normalized values ready for storage.
func normalizePoints(valueType string, points []model.Point) ([]model.Point, error) {
	normalized := make([]model.Point, len(points))

	for i, p := range points {
		normalized[i].Timestamp = p.Timestamp

		switch valueType {
		case "float64":
			normalized[i].Value = p.Value
		case "float32":
			normalized[i].Value = float64(float32(p.Value))
		case "int64":
			v := math.Round(p.Value)
			if math.Abs(p.Value-v) > epsilon {
				return nil, fmt.Errorf("value %v is not a valid int64", p.Value)
			}
			if v < math.MinInt64 || v > math.MaxInt64 {
				return nil, fmt.Errorf("value %v is outside int64 range", p.Value)
			}
			normalized[i].Value = float64(int64(v))
		case "int32":
			v := math.Round(p.Value)
			if math.Abs(p.Value-v) > epsilon {
				return nil, fmt.Errorf("value %v is not a valid int32", p.Value)
			}
			if v < math.MinInt32 || v > math.MaxInt32 {
				return nil, fmt.Errorf("value %v is outside int32 range", p.Value)
			}
			normalized[i].Value = float64(int32(v))
		default:
			return nil, fmt.Errorf("unsupported value type '%s'", valueType)
		}
	}

	return normalized, nil
}
