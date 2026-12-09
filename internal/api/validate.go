package api

import (
	"fmt"
	"regexp"
)

// ValidateSeriesName validates a series name
// Series names should follow the pattern: match.team.player.metric
func ValidateSeriesName(name string) error {
	if name == "" {
		return fmt.Errorf("series name cannot be empty")
	}

	// Allow alphanumeric, dots, underscores, and hyphens
	pattern := `^[a-zA-Z0-9._-]+$`
	matched, err := regexp.MatchString(pattern, name)
	if err != nil {
		return err
	}

	if !matched {
		return fmt.Errorf("series name contains invalid characters (allowed: a-z, A-Z, 0-9, ., _, -)")
	}

	if len(name) > 255 {
		return fmt.Errorf("series name too long (max 255 characters)")
	}

	return nil
}

// ValidateValueType validates a value type
func ValidateValueType(valueType string) error {
	validTypes := map[string]bool{
		"float64": true,
		"float32": true,
		"int64":   true,
		"int32":   true,
	}

	if !validTypes[valueType] {
		return fmt.Errorf("invalid value type '%s' (allowed: float64, float32, int64, int32)", valueType)
	}

	return nil
}

// ValidateTimestamp validates a timestamp
func ValidateTimestamp(ts int64) error {
	if ts < 0 {
		return fmt.Errorf("timestamp cannot be negative")
	}

	return nil
}
