package storage

import (
	"encoding/json"
	"fmt"
	"sort"
	"sync"

	"go.etcd.io/bbolt"

	"tsdb-go/internal/model"
)

// PersistentStore implements a disk-based storage with BoltDB
type PersistentStore struct {
	db            *bbolt.DB
	codec         CompressionCodec
	seriesMetaMu  sync.RWMutex
	seriesMeta    map[string]*model.Series // Metadata cache
	compressionOn bool
}

const (
	seriesBucket   = "series"
	dataBucket     = "data"
	metadataBucket = "metadata"
)

// NewPersistentStore creates a new persistent storage with compression
func NewPersistentStore(dbPath string, useCompression bool) (*PersistentStore, error) {
	db, err := bbolt.Open(dbPath, 0600, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Initialize buckets
	err = db.Update(func(tx *bbolt.Tx) error {
		if _, err := tx.CreateBucketIfNotExists([]byte(seriesBucket)); err != nil {
			return err
		}
		if _, err := tx.CreateBucketIfNotExists([]byte(dataBucket)); err != nil {
			return err
		}
		if _, err := tx.CreateBucketIfNotExists([]byte(metadataBucket)); err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to create buckets: %w", err)
	}

	var codec CompressionCodec
	if useCompression {
		codec = NewDeltaOfDeltaCodec()
	} else {
		codec = NewNoCompressionCodec()
	}

	store := &PersistentStore{
		db:            db,
		codec:         codec,
		seriesMeta:    make(map[string]*model.Series),
		compressionOn: useCompression,
	}

	// Load series metadata from disk
	if err := store.loadMetadata(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to load metadata: %w", err)
	}

	return store, nil
}

// loadMetadata loads series metadata from disk into memory
func (s *PersistentStore) loadMetadata() error {
	return s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(metadataBucket))
		if b == nil {
			return nil
		}

		return b.ForEach(func(k, v []byte) error {
			var series model.Series
			if err := json.Unmarshal(v, &series); err != nil {
				return err
			}
			s.seriesMeta[string(k)] = &series
			return nil
		})
	})
}

// CreateSeries creates a new time series
func (s *PersistentStore) CreateSeries(name, valueType string) error {
	s.seriesMetaMu.Lock()
	defer s.seriesMetaMu.Unlock()

	if _, exists := s.seriesMeta[name]; exists {
		return fmt.Errorf("series '%s' already exists", name)
	}

	series := &model.Series{
		Name:      name,
		ValueType: valueType,
		Points:    []model.Point{},
	}

	// Save metadata to disk
	err := s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(metadataBucket))
		data, err := json.Marshal(series)
		if err != nil {
			return err
		}
		return b.Put([]byte(name), data)
	})

	if err != nil {
		return fmt.Errorf("failed to create series: %w", err)
	}

	s.seriesMeta[name] = series
	return nil
}

// InsertPoints inserts data points into a series and persists to disk
func (s *PersistentStore) InsertPoints(seriesName string, points []model.Point) error {
	s.seriesMetaMu.Lock()
	defer s.seriesMetaMu.Unlock()

	series, exists := s.seriesMeta[seriesName]
	if !exists {
		return fmt.Errorf("series '%s' not found", seriesName)
	}

	normalized, err := normalizePoints(series.ValueType, points)
	if err != nil {
		return err
	}

	// Load existing points
	existingPoints, err := s.loadPointsFromDisk(seriesName)
	if err != nil {
		return err
	}

	// Merge and sort
	allPoints := append(existingPoints, normalized...)
	sort.Slice(allPoints, func(i, j int) bool {
		return allPoints[i].Timestamp < allPoints[j].Timestamp
	})

	// Compress
	compressed, err := s.codec.Compress(allPoints)
	if err != nil {
		return fmt.Errorf("failed to compress data: %w", err)
	}

	// Save to disk
	err = s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(dataBucket))
		return b.Put([]byte(seriesName), compressed)
	})

	if err != nil {
		return fmt.Errorf("failed to save points: %w", err)
	}

	series.Points = allPoints
	return nil
}

// loadPointsFromDisk loads compressed points from disk
func (s *PersistentStore) loadPointsFromDisk(seriesName string) ([]model.Point, error) {
	var compressed []byte

	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(dataBucket))
		data := b.Get([]byte(seriesName))
		if data != nil {
			compressed = make([]byte, len(data))
			copy(compressed, data)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	if len(compressed) == 0 {
		return []model.Point{}, nil
	}

	return s.codec.Decompress(compressed)
}

// SelectRange retrieves points within a time range
func (s *PersistentStore) SelectRange(seriesName string, from, to int64) ([]model.Point, string, error) {
	s.seriesMetaMu.RLock()
	defer s.seriesMetaMu.RUnlock()

	series, exists := s.seriesMeta[seriesName]
	if !exists {
		return nil, "", fmt.Errorf("series '%s' not found", seriesName)
	}

	// Load points from disk
	points, err := s.loadPointsFromDisk(seriesName)
	if err != nil {
		return nil, "", err
	}

	// Binary search for points in range
	result := []model.Point{}
	for _, p := range points {
		if p.Timestamp >= from && p.Timestamp <= to {
			result = append(result, p)
		}
	}
	return result, series.ValueType, nil
}

// GetSeries retrieves a complete series
func (s *PersistentStore) GetSeries(name string) (*model.Series, error) {
	s.seriesMetaMu.RLock()
	defer s.seriesMetaMu.RUnlock()

	meta, exists := s.seriesMeta[name]
	if !exists {
		return nil, fmt.Errorf("series '%s' not found", name)
	}

	// Load points from disk
	points, err := s.loadPointsFromDisk(name)
	if err != nil {
		return nil, err
	}

	return &model.Series{
		Name:      meta.Name,
		ValueType: meta.ValueType,
		Points:    points,
	}, nil
}

// ListSeries returns a list of all series names
func (s *PersistentStore) ListSeries() []string {
	s.seriesMetaMu.RLock()
	defer s.seriesMetaMu.RUnlock()

	names := make([]string, 0, len(s.seriesMeta))
	for name := range s.seriesMeta {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// DeleteSeries removes a series
func (s *PersistentStore) DeleteSeries(name string) error {
	s.seriesMetaMu.Lock()
	defer s.seriesMetaMu.Unlock()

	if _, exists := s.seriesMeta[name]; !exists {
		return fmt.Errorf("series '%s' not found", name)
	}

	err := s.db.Update(func(tx *bbolt.Tx) error {
		metaBucket := tx.Bucket([]byte(metadataBucket))
		dataBucket := tx.Bucket([]byte(dataBucket))

		if err := metaBucket.Delete([]byte(name)); err != nil {
			return err
		}
		return dataBucket.Delete([]byte(name))
	})

	if err != nil {
		return fmt.Errorf("failed to delete series: %w", err)
	}

	delete(s.seriesMeta, name)
	return nil
}

// DeleteRange removes points in the inclusive range [from, to] and returns the number removed
func (s *PersistentStore) DeleteRange(seriesName string, from, to int64) (int, error) {
	s.seriesMetaMu.Lock()
	defer s.seriesMetaMu.Unlock()

	meta, exists := s.seriesMeta[seriesName]
	if !exists {
		return 0, fmt.Errorf("series '%s' not found", seriesName)
	}

	points, err := s.loadPointsFromDisk(seriesName)
	if err != nil {
		return 0, err
	}

	// Build remaining points
	remaining := make([]model.Point, 0, len(points))
	removed := 0
	for _, p := range points {
		if p.Timestamp >= from && p.Timestamp <= to {
			removed++
			continue
		}
		remaining = append(remaining, p)
	}

	// Persist remaining points (compress) or delete key if empty
	err = s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(dataBucket))
		if len(remaining) == 0 {
			// remove the data entry
			return b.Delete([]byte(seriesName))
		}
		compressed, err := s.codec.Compress(remaining)
		if err != nil {
			return err
		}
		return b.Put([]byte(seriesName), compressed)
	})

	if err != nil {
		return 0, fmt.Errorf("failed to persist remaining points: %w", err)
	}

	// Update metadata cache points
	meta.Points = remaining

	return removed, nil
}

// PointCount returns the total number of points across all series
func (s *PersistentStore) PointCount() int {
	s.seriesMetaMu.RLock()
	defer s.seriesMetaMu.RUnlock()

	count := 0
	for name := range s.seriesMeta {
		points, err := s.loadPointsFromDisk(name)
		if err == nil {
			count += len(points)
		}
	}
	return count
}

// Count returns the number of series stored.
func (s *PersistentStore) Count() int {
	s.seriesMetaMu.RLock()
	defer s.seriesMetaMu.RUnlock()
	return len(s.seriesMeta)
}

// Close closes the database
func (s *PersistentStore) Close() error {
	return s.db.Close()
}

// Stats returns storage statistics
func (s *PersistentStore) Stats() map[string]interface{} {
	s.seriesMetaMu.RLock()
	defer s.seriesMetaMu.RUnlock()

	stats := make(map[string]interface{})
	stats["series_count"] = len(s.seriesMeta)
	stats["point_count"] = s.PointCount()
	stats["compression_enabled"] = s.compressionOn

	// Get database stats
	if s.db != nil {
		dbStats := s.db.Stats()
		stats["db_size"] = dbStats.TxStats.PageCount * dbStats.TxStats.PageAlloc
	}

	return stats
}
