package util

import "tsdb-go/internal/model"

// BinarySearchTimestamp performs binary search on a sorted slice of points
// Returns the index of the first point with timestamp >= target
func BinarySearchTimestamp(points []model.Point, target int64) int {
	left, right := 0, len(points)
	for left < right {
		mid := left + (right-left)/2
		if points[mid].Timestamp < target {
			left = mid + 1
		} else {
			right = mid
		}
	}
	return left
}

// FilterPointsByTime filters points within a time range [from, to]
func FilterPointsByTime(points []model.Point, from, to int64) []model.Point {
	result := make([]model.Point, 0)
	for _, p := range points {
		if p.Timestamp >= from && p.Timestamp <= to {
			result = append(result, p)
		}
	}
	return result
}

// MergePoints merges two sorted slices of points by timestamp
func MergePoints(a, b []model.Point) []model.Point {
	result := make([]model.Point, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i].Timestamp <= b[j].Timestamp {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}
