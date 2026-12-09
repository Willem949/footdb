package query

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParserM2Aggregates(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name      string
		sql       string
		wantError bool
		aggregate string
		series    string
	}{
		{
			name:      "AVG aggregate",
			sql:       "SELECT AVG(value) FROM match1.PSG.mbappe.speed_kmh",
			wantError: false,
			aggregate: "AVG",
			series:    "match1.PSG.mbappe.speed_kmh",
		},
		{
			name:      "AVG with WHERE time",
			sql:       "SELECT AVG(value) FROM series1 WHERE time > 100",
			wantError: false,
			aggregate: "AVG",
			series:    "series1",
		},
		{
			name:      "MAX aggregate",
			sql:       "SELECT MAX(value) FROM series2",
			wantError: false,
			aggregate: "MAX",
			series:    "series2",
		},
		{
			name:      "MIN aggregate",
			sql:       "SELECT MIN(value) FROM series3",
			wantError: false,
			aggregate: "MIN",
			series:    "series3",
		},
		{
			name:      "COUNT aggregate",
			sql:       "SELECT COUNT(value) FROM series4",
			wantError: false,
			aggregate: "COUNT",
			series:    "series4",
		},
		{
			name:      "SUM aggregate",
			sql:       "SELECT SUM(value) FROM series5",
			wantError: false,
			aggregate: "SUM",
			series:    "series5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query, err := parser.Parse(tt.sql)

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, query)
				assert.Equal(t, tt.aggregate, query.Aggregate)
				assert.Equal(t, tt.series, query.SeriesName)
			}
		})
	}
}

func TestParserM2Conditions(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name           string
		sql            string
		wantError      bool
		conditionCount int
	}{
		{
			name:           "Time greater than",
			sql:            "SELECT * FROM series1 WHERE time > 100",
			wantError:      false,
			conditionCount: 1,
		},
		{
			name:           "Value less than",
			sql:            "SELECT * FROM series1 WHERE value < 50.5",
			wantError:      false,
			conditionCount: 1,
		},
		{
			name:           "Value equals",
			sql:            "SELECT * FROM series1 WHERE value = 30.0",
			wantError:      false,
			conditionCount: 1,
		},
		{
			name:           "Time BETWEEN",
			sql:            "SELECT * FROM series1 WHERE time BETWEEN 0 AND 100",
			wantError:      false,
			conditionCount: 1,
		},
		{
			name:           "Multiple conditions",
			sql:            "SELECT * FROM series1 WHERE time > 100 AND value < 50",
			wantError:      false,
			conditionCount: 2,
		},
		{
			name:           "Complex conditions",
			sql:            "SELECT * FROM series1 WHERE time BETWEEN 0 AND 100 AND value > 25.5",
			wantError:      false,
			conditionCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query, err := parser.Parse(tt.sql)

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, query)
				assert.Equal(t, tt.conditionCount, len(query.Conditions))
			}
		})
	}
}

func TestParserM2CombinedAggregateConditions(t *testing.T) {
	parser := NewParser()

	sql := "SELECT AVG(value) FROM match1.PSG.mbappe.speed_kmh WHERE time > 100 AND time < 200"
	query, err := parser.Parse(sql)

	assert.NoError(t, err)
	assert.NotNil(t, query)
	assert.Equal(t, "AVG", query.Aggregate)
	assert.Equal(t, "match1.PSG.mbappe.speed_kmh", query.SeriesName)
	assert.Equal(t, 2, len(query.Conditions))
}

func TestParserBackwardCompatibility(t *testing.T) {
	parser := NewParser()

	// Legacy M1 syntax should still work
	sql := "SELECT * FROM series1 WHERE time BETWEEN 0 AND 10"
	query, err := parser.Parse(sql)

	assert.NoError(t, err)
	assert.NotNil(t, query)
	assert.Equal(t, int64(0), query.From)
	assert.Equal(t, int64(10), query.To)
	assert.Equal(t, 1, len(query.Conditions))
}

func TestParserDeleteRangeAndFull(t *testing.T) {
	parser := NewParser()

	// Range delete
	sql := "DELETE FROM series1 WHERE time BETWEEN 10 AND 20"
	query, err := parser.Parse(sql)

	assert.NoError(t, err)
	assert.NotNil(t, query)
	assert.Equal(t, "DELETE", query.Type)
	assert.Equal(t, "series1", query.SeriesName)
	assert.Equal(t, int64(10), query.From)
	assert.Equal(t, int64(20), query.To)
	if assert.Equal(t, 1, len(query.Conditions)) {
		assert.Equal(t, "BETWEEN", query.Conditions[0].Operator)
	}

	// Full delete (no WHERE)
	sqlFull := "DELETE FROM seriesFull"
	q2, err2 := parser.Parse(sqlFull)

	assert.NoError(t, err2)
	assert.NotNil(t, q2)
	assert.Equal(t, "DELETE", q2.Type)
	assert.Equal(t, "seriesFull", q2.SeriesName)
	assert.Equal(t, 0, len(q2.Conditions))
}

func TestParserDropTable(t *testing.T) {
	parser := NewParser()

	sql := "DROP TABLE series_drop"
	query, err := parser.Parse(sql)

	assert.NoError(t, err)
	assert.NotNil(t, query)
	assert.Equal(t, "DELETE", query.Type)
	assert.Equal(t, "series_drop", query.SeriesName)
	assert.Equal(t, 0, len(query.Conditions))
}
