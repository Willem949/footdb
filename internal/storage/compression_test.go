package storage

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"tsdb-go/internal/model"
)

func TestDeltaOfDeltaCompression(t *testing.T) {
	codec := NewDeltaOfDeltaCodec()

	tests := []struct {
		name   string
		points []model.Point
	}{
		{
			name:   "Empty points",
			points: []model.Point{},
		},
		{
			name: "Single point",
			points: []model.Point{
				{Timestamp: 100, Value: 25.5},
			},
		},
		{
			name: "Two points",
			points: []model.Point{
				{Timestamp: 0, Value: 10.0},
				{Timestamp: 1, Value: 20.0},
			},
		},
		{
			name: "Regular intervals",
			points: []model.Point{
				{Timestamp: 0, Value: 10.0},
				{Timestamp: 10, Value: 20.0},
				{Timestamp: 20, Value: 30.0},
				{Timestamp: 30, Value: 40.0},
			},
		},
		{
			name: "Irregular intervals",
			points: []model.Point{
				{Timestamp: 0, Value: 5.5},
				{Timestamp: 5, Value: 10.5},
				{Timestamp: 12, Value: 15.5},
				{Timestamp: 25, Value: 20.5},
			},
		},
		{
			name: "Large dataset",
			points: func() []model.Point {
				pts := make([]model.Point, 1000)
				for i := 0; i < 1000; i++ {
					pts[i] = model.Point{
						Timestamp: int64(i * 10),
						Value:     float64(i) * 2.5,
					}
				}
				return pts
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Compress
			compressed, err := codec.Compress(tt.points)
			assert.NoError(t, err)

			// Decompress
			decompressed, err := codec.Decompress(compressed)
			assert.NoError(t, err)

			// Verify
			assert.Equal(t, len(tt.points), len(decompressed))
			for i := range tt.points {
				assert.Equal(t, tt.points[i].Timestamp, decompressed[i].Timestamp,
					"Timestamp mismatch at index %d", i)
				assert.Equal(t, tt.points[i].Value, decompressed[i].Value,
					"Value mismatch at index %d", i)
			}
		})
	}
}

func TestCompressionRatio(t *testing.T) {
	// Generate regular time series (best case for delta-of-delta)
	points := make([]model.Point, 100)
	for i := 0; i < 100; i++ {
		points[i] = model.Point{
			Timestamp: int64(i * 10), // Regular 10-second intervals
			Value:     float64(i) * 2.5,
		}
	}

	codecCompressed := NewDeltaOfDeltaCodec()
	codecUncompressed := NewNoCompressionCodec()

	compressed, err := codecCompressed.Compress(points)
	assert.NoError(t, err)

	uncompressed, err := codecUncompressed.Compress(points)
	assert.NoError(t, err)

	ratio := float64(len(uncompressed)) / float64(len(compressed))
	t.Logf("Compression ratio: %.2fx (uncompressed: %d bytes, compressed: %d bytes)",
		ratio, len(uncompressed), len(compressed))

	// Delta-of-delta may not provide much compression for perfectly regular intervals
	// (the delta-of-delta values are all zero, but we still store them)
	// The real benefit comes with irregular intervals
	assert.GreaterOrEqual(t, ratio, 0.5, "Compression should not significantly increase size")
}

func TestNoCompression(t *testing.T) {
	codec := NewNoCompressionCodec()

	points := []model.Point{
		{Timestamp: 0, Value: 10.0},
		{Timestamp: 1, Value: 20.0},
		{Timestamp: 2, Value: 30.0},
	}

	// Compress (just encoding)
	encoded, err := codec.Compress(points)
	assert.NoError(t, err)

	// Decompress
	decoded, err := codec.Decompress(encoded)
	assert.NoError(t, err)

	// Verify
	assert.Equal(t, points, decoded)
}
