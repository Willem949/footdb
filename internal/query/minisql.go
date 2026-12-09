package query

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Condition represents a WHERE condition
type Condition struct {
	Field    string  // "time" or "value"
	Operator string  // "=", "<", ">", "<=", ">=", "BETWEEN"
	Value    float64 // For single value comparisons
	From     float64 // For BETWEEN
	To       float64 // For BETWEEN
}

// Query represents a parsed SQL query
type Query struct {
	Type       string // SELECT
	Aggregate  string // "", "AVG", "MIN", "MAX", "COUNT", "SUM"
	SeriesName string
	Conditions []Condition
	// Legacy fields for backward compatibility
	From int64
	To   int64
}

// Parser is a simple SQL parser for time series queries
type Parser struct {
	// Legacy: SELECT * FROM <series> WHERE time BETWEEN <from> AND <to>
	selectRegex *regexp.Regexp
	// M2: SELECT AVG(value) FROM series WHERE conditions
	selectAggregateRegex *regexp.Regexp
	// M2: SELECT * FROM series WHERE conditions (with <, >, =)
	selectConditionsRegex *regexp.Regexp
	// DELETE support
	deleteRegex           *regexp.Regexp
	deleteConditionsRegex *regexp.Regexp
	// DROP TABLE support (alias for full-series delete)
	dropTableRegex *regexp.Regexp
}

// NewParser creates a new SQL parser
func NewParser() *Parser {
	return &Parser{
		// Legacy: SELECT * FROM series WHERE time BETWEEN from AND to
		selectRegex: regexp.MustCompile(`(?i)^\s*SELECT\s+\*\s+FROM\s+([^\s]+)\s+WHERE\s+time\s+BETWEEN\s+(\d+)\s+AND\s+(\d+)\s*$`),
		// M2: SELECT AVG(value) FROM series WHERE ...
		selectAggregateRegex: regexp.MustCompile(`(?i)^\s*SELECT\s+(AVG|MIN|MAX|COUNT|SUM)\s*\(\s*value\s*\)\s+FROM\s+([^\s]+)(?:\s+WHERE\s+(.+))?\s*$`),
		// M2: SELECT * FROM series WHERE conditions
		selectConditionsRegex: regexp.MustCompile(`(?i)^\s*SELECT\s+\*\s+FROM\s+([^\s]+)(?:\s+WHERE\s+(.+))?\s*$`),
		// DELETE legacy BETWEEN
		deleteRegex: regexp.MustCompile(`(?i)^\s*DELETE\s+FROM\s+([^\s]+)\s+WHERE\s+time\s+BETWEEN\s+(\d+)\s+AND\s+(\d+)\s*$`),
		// DELETE with conditions
		deleteConditionsRegex: regexp.MustCompile(`(?i)^\s*DELETE\s+FROM\s+([^\s]+)(?:\s+WHERE\s+(.+))?\s*$`),
		// DROP TABLE alias
		dropTableRegex: regexp.MustCompile(`(?i)^\s*DROP\s+TABLE\s+([^\s]+)\s*$`),
	}
}

// Parse parses a SQL query string
func (p *Parser) Parse(sql string) (*Query, error) {
	sql = strings.TrimSpace(sql)

	// Try aggregate query first (M2)
	if matches := p.selectAggregateRegex.FindStringSubmatch(sql); matches != nil {
		return p.parseAggregate(matches)
	}

	// Try DELETE legacy BETWEEN
	if matches := p.deleteRegex.FindStringSubmatch(sql); matches != nil {
		return p.parseDelete(matches)
	}

	// Try DELETE with conditions
	if matches := p.deleteConditionsRegex.FindStringSubmatch(sql); matches != nil {
		return p.parseDeleteConditions(matches)
	}

	// Try DROP TABLE alias
	if matches := p.dropTableRegex.FindStringSubmatch(sql); matches != nil {
		return p.parseDropTable(matches)
	}

	// Try legacy BETWEEN syntax
	if matches := p.selectRegex.FindStringSubmatch(sql); matches != nil {
		return p.parseSelect(matches)
	}

	// Try new conditions syntax (M2)
	if matches := p.selectConditionsRegex.FindStringSubmatch(sql); matches != nil {
		return p.parseConditions(matches)
	}

	return nil, fmt.Errorf("invalid SQL query format")
}

// parseAggregate parses SELECT AVG(value) FROM series WHERE conditions
func (p *Parser) parseAggregate(matches []string) (*Query, error) {
	if len(matches) < 3 {
		return nil, fmt.Errorf("invalid aggregate query format")
	}

	aggregate := strings.ToUpper(matches[1])
	seriesName := strings.TrimSpace(matches[2])
	whereClause := ""
	if len(matches) > 3 {
		whereClause = strings.TrimSpace(matches[3])
	}

	query := &Query{
		Type:       "SELECT",
		Aggregate:  aggregate,
		SeriesName: seriesName,
		Conditions: []Condition{},
	}

	if whereClause != "" {
		conditions, err := parseWhereClause(whereClause)
		if err != nil {
			return nil, err
		}
		query.Conditions = conditions
	}

	return query, nil
}

// parseConditions parses SELECT * FROM series WHERE conditions
func (p *Parser) parseConditions(matches []string) (*Query, error) {
	if len(matches) < 2 {
		return nil, fmt.Errorf("invalid query format")
	}

	seriesName := strings.TrimSpace(matches[1])
	whereClause := ""
	if len(matches) > 2 {
		whereClause = strings.TrimSpace(matches[2])
	}

	query := &Query{
		Type:       "SELECT",
		SeriesName: seriesName,
		Conditions: []Condition{},
	}

	if whereClause != "" {
		conditions, err := parseWhereClause(whereClause)
		if err != nil {
			return nil, err
		}
		query.Conditions = conditions
	}

	return query, nil
}

// parseWhereClause parses WHERE conditions
func parseWhereClause(whereClause string) ([]Condition, error) {
	conditions := []Condition{}

	// Check for BETWEEN first (needs special handling for AND keyword)
	betweenRegex := regexp.MustCompile(`(?i)(time|value)\s+BETWEEN\s+([\d.]+)\s+AND\s+([\d.]+)`)

	// Replace BETWEEN...AND with a placeholder to avoid splitting on that AND
	placeholder := "___BETWEEN___"
	whereClauseProcessed := whereClause
	betweenMatches := betweenRegex.FindAllStringSubmatch(whereClause, -1)
	betweenConditions := []Condition{}

	for _, matches := range betweenMatches {
		field := strings.ToLower(matches[1])
		from, _ := strconv.ParseFloat(matches[2], 64)
		to, _ := strconv.ParseFloat(matches[3], 64)
		betweenConditions = append(betweenConditions, Condition{
			Field:    field,
			Operator: "BETWEEN",
			From:     from,
			To:       to,
		})
		// Replace this BETWEEN clause with placeholder
		whereClauseProcessed = strings.Replace(whereClauseProcessed, matches[0], placeholder, 1)
	}

	// Now split by AND
	parts := strings.Split(whereClauseProcessed, " AND ")
	placeholderIdx := 0

	for _, part := range parts {
		part = strings.TrimSpace(part)

		// Skip empty parts
		if part == "" {
			continue
		}

		// Replace placeholder with BETWEEN condition
		if part == placeholder {
			if placeholderIdx < len(betweenConditions) {
				conditions = append(conditions, betweenConditions[placeholderIdx])
				placeholderIdx++
			}
			continue
		}

		// Check for comparison operators
		compRegex := regexp.MustCompile(`(?i)(time|value)\s*(<=|>=|<|>|=)\s*([\d.]+)`)
		if matches := compRegex.FindStringSubmatch(part); matches != nil {
			field := strings.ToLower(matches[1])
			operator := matches[2]
			value, _ := strconv.ParseFloat(matches[3], 64)
			conditions = append(conditions, Condition{
				Field:    field,
				Operator: operator,
				Value:    value,
			})
			continue
		}

		return nil, fmt.Errorf("invalid WHERE condition: %s", part)
	}

	return conditions, nil
}

// parseSelect parses a legacy SELECT query from regex matches (backward compatibility)
func (p *Parser) parseSelect(matches []string) (*Query, error) {
	if len(matches) != 4 {
		return nil, fmt.Errorf("invalid SELECT query format")
	}

	seriesName := strings.TrimSpace(matches[1])
	fromStr := matches[2]
	toStr := matches[3]

	from, err := strconv.ParseInt(fromStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid FROM timestamp: %v", err)
	}

	to, err := strconv.ParseInt(toStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid TO timestamp: %v", err)
	}

	if from > to {
		return nil, fmt.Errorf("FROM timestamp must be less than or equal to TO timestamp")
	}

	return &Query{
		Type:       "SELECT",
		SeriesName: seriesName,
		From:       from,
		To:         to,
		Conditions: []Condition{
			{Field: "time", Operator: "BETWEEN", From: float64(from), To: float64(to)},
		},
	}, nil
}

// parseDelete parses a legacy DELETE ... WHERE time BETWEEN <from> AND <to>
func (p *Parser) parseDelete(matches []string) (*Query, error) {
	if len(matches) != 4 {
		return nil, fmt.Errorf("invalid DELETE query format")
	}

	seriesName := strings.TrimSpace(matches[1])
	fromStr := matches[2]
	toStr := matches[3]

	from, err := strconv.ParseInt(fromStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid FROM timestamp: %v", err)
	}

	to, err := strconv.ParseInt(toStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid TO timestamp: %v", err)
	}

	if from > to {
		return nil, fmt.Errorf("FROM timestamp must be less than or equal to TO timestamp")
	}

	return &Query{
		Type:       "DELETE",
		SeriesName: seriesName,
		From:       from,
		To:         to,
		Conditions: []Condition{{Field: "time", Operator: "BETWEEN", From: float64(from), To: float64(to)}},
	}, nil
}

// parseDeleteConditions parses DELETE FROM series WHERE conditions
func (p *Parser) parseDeleteConditions(matches []string) (*Query, error) {
	if len(matches) < 2 {
		return nil, fmt.Errorf("invalid DELETE query format")
	}

	seriesName := strings.TrimSpace(matches[1])
	whereClause := ""
	if len(matches) > 2 {
		whereClause = strings.TrimSpace(matches[2])
	}

	query := &Query{
		Type:       "DELETE",
		SeriesName: seriesName,
		Conditions: []Condition{},
	}

	// If no WHERE clause provided, this is a full-delete for the series (allowed)
	if whereClause == "" {
		return query, nil
	}

	conditions, err := parseWhereClause(whereClause)
	if err != nil {
		return nil, err
	}
	query.Conditions = conditions

	return query, nil
}

// parseDropTable parses the shorthand DROP TABLE <series> which acts like
// a full-series delete (equivalent to DELETE FROM <series> without WHERE)
func (p *Parser) parseDropTable(matches []string) (*Query, error) {
	if len(matches) != 2 {
		return nil, fmt.Errorf("invalid DROP TABLE format")
	}

	seriesName := strings.TrimSpace(matches[1])
	if seriesName == "" {
		return nil, fmt.Errorf("series name cannot be empty")
	}

	return &Query{
		Type:       "DELETE",
		SeriesName: seriesName,
		Conditions: []Condition{},
	}, nil
}

// Validate validates a parsed query
func (q *Query) Validate() error {
	if q.Type != "SELECT" && q.Type != "DELETE" {
		return fmt.Errorf("unsupported query type: %s", q.Type)
	}

	if q.SeriesName == "" {
		return fmt.Errorf("series name cannot be empty")
	}

	// Legacy validation
	if q.From < 0 || q.To < 0 {
		if q.From != 0 || q.To != 0 {
			return fmt.Errorf("timestamps must be non-negative")
		}
	}

	if q.From > q.To {
		if q.From != 0 || q.To != 0 {
			return fmt.Errorf("FROM timestamp must be <= TO timestamp")
		}
	}

	return nil
}

// String returns a string representation of the query
func (q *Query) String() string {
	if q.Aggregate != "" {
		return fmt.Sprintf("SELECT %s(value) FROM %s", q.Aggregate, q.SeriesName)
	}
	if q.From > 0 || q.To > 0 {
		if q.Type == "DELETE" {
			return fmt.Sprintf("DELETE FROM %s WHERE time BETWEEN %d AND %d", q.SeriesName, q.From, q.To)
		}
		return fmt.Sprintf("SELECT * FROM %s WHERE time BETWEEN %d AND %d", q.SeriesName, q.From, q.To)
	}
	if q.Type == "DELETE" {
		return fmt.Sprintf("DELETE FROM %s", q.SeriesName)
	}
	return fmt.Sprintf("SELECT * FROM %s", q.SeriesName)
}
