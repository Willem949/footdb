package storage

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"tsdb-go/internal/model"
)

// CompressionCodec defines the interface for compression/decompression
type CompressionCodec interface {
	Compress(points []model.Point) ([]byte, error)
	Decompress(data []byte) ([]model.Point, error)
}

// DeltaOfDeltaCodec implements delta-of-delta compression for timestamps
// This is a simplified version of Gorilla-style compression
type DeltaOfDeltaCodec struct{}

// NewDeltaOfDeltaCodec creates a new delta-of-delta codec
func NewDeltaOfDeltaCodec() *DeltaOfDeltaCodec {
	return &DeltaOfDeltaCodec{}
}

// Compress compresses a series of points using delta-of-delta encoding
func (c *DeltaOfDeltaCodec) Compress(points []model.Point) ([]byte, error) {
	if len(points) == 0 {
		return []byte{}, nil
	}

	buf := new(bytes.Buffer)

	// Write number of points
	binary.Write(buf, binary.LittleEndian, uint32(len(points)))

	if len(points) == 1 {
		// Single point: write timestamp and value directly
		binary.Write(buf, binary.LittleEndian, points[0].Timestamp)
		binary.Write(buf, binary.LittleEndian, points[0].Value)
		return buf.Bytes(), nil
	}

	// Write first timestamp and value
	binary.Write(buf, binary.LittleEndian, points[0].Timestamp)
	binary.Write(buf, binary.LittleEndian, points[0].Value)

	// Write second timestamp and value
	binary.Write(buf, binary.LittleEndian, points[1].Timestamp)
	binary.Write(buf, binary.LittleEndian, points[1].Value)

	// Calculate first delta
	prevDelta := points[1].Timestamp - points[0].Timestamp

	// Delta-of-delta encoding for remaining points
	for i := 2; i < len(points); i++ {
		delta := points[i].Timestamp - points[i-1].Timestamp
		deltaOfDelta := delta - prevDelta

		// Write delta-of-delta
		binary.Write(buf, binary.LittleEndian, deltaOfDelta)

		// Write value
		binary.Write(buf, binary.LittleEndian, points[i].Value)

		prevDelta = delta
	}

	return buf.Bytes(), nil
}

// Decompress decompresses delta-of-delta encoded data
func (c *DeltaOfDeltaCodec) Decompress(data []byte) ([]model.Point, error) {
	if len(data) == 0 {
		return []model.Point{}, nil
	}

	buf := bytes.NewReader(data)

	// Read number of points
	var count uint32
	if err := binary.Read(buf, binary.LittleEndian, &count); err != nil {
		return nil, fmt.Errorf("failed to read point count: %w", err)
	}

	if count == 0 {
		return []model.Point{}, nil
	}

	points := make([]model.Point, count)

	// Read first point
	if err := binary.Read(buf, binary.LittleEndian, &points[0].Timestamp); err != nil {
		return nil, fmt.Errorf("failed to read first timestamp: %w", err)
	}
	if err := binary.Read(buf, binary.LittleEndian, &points[0].Value); err != nil {
		return nil, fmt.Errorf("failed to read first value: %w", err)
	}

	if count == 1 {
		return points, nil
	}

	// Read second point
	if err := binary.Read(buf, binary.LittleEndian, &points[1].Timestamp); err != nil {
		return nil, fmt.Errorf("failed to read second timestamp: %w", err)
	}
	if err := binary.Read(buf, binary.LittleEndian, &points[1].Value); err != nil {
		return nil, fmt.Errorf("failed to read second value: %w", err)
	}

	prevDelta := points[1].Timestamp - points[0].Timestamp

	// Decompress remaining points
	for i := 2; i < int(count); i++ {
		var deltaOfDelta int64
		if err := binary.Read(buf, binary.LittleEndian, &deltaOfDelta); err != nil {
			return nil, fmt.Errorf("failed to read delta-of-delta at index %d: %w", i, err)
		}

		delta := prevDelta + deltaOfDelta
		points[i].Timestamp = points[i-1].Timestamp + delta

		if err := binary.Read(buf, binary.LittleEndian, &points[i].Value); err != nil {
			return nil, fmt.Errorf("failed to read value at index %d: %w", i, err)
		}

		prevDelta = delta
	}

	return points, nil
}

// NoCompressionCodec is a pass-through codec (for comparison/testing)
type NoCompressionCodec struct{}

func NewNoCompressionCodec() *NoCompressionCodec {
	return &NoCompressionCodec{}
}

func (c *NoCompressionCodec) Compress(points []model.Point) ([]byte, error) {
	buf := new(bytes.Buffer)
	binary.Write(buf, binary.LittleEndian, uint32(len(points)))
	for _, p := range points {
		binary.Write(buf, binary.LittleEndian, p.Timestamp)
		binary.Write(buf, binary.LittleEndian, p.Value)
	}
	return buf.Bytes(), nil
}

func (c *NoCompressionCodec) Decompress(data []byte) ([]model.Point, error) {
	if len(data) == 0 {
		return []model.Point{}, nil
	}

	buf := bytes.NewReader(data)
	var count uint32
	if err := binary.Read(buf, binary.LittleEndian, &count); err != nil {
		return nil, err
	}

	points := make([]model.Point, count)
	for i := 0; i < int(count); i++ {
		binary.Read(buf, binary.LittleEndian, &points[i].Timestamp)
		binary.Read(buf, binary.LittleEndian, &points[i].Value)
	}
	return points, nil
}
