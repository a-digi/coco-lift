package uri

import (
	"fmt"
	"net/url"
	"strings"
)

type FilterOperator string

const (
	FilterLike     FilterOperator = "like"
	FilterExact    FilterOperator = "exact"
	FilterDateGte  FilterOperator = "date-gte"
	FilterDateLte  FilterOperator = "date-lte"
	FilterGte      FilterOperator = "gte"
	FilterLte      FilterOperator = "lte"
	FilterRelation FilterOperator = "relation"
)

// IsValid checks if the filter operator is one of the allowed values
func (f FilterOperator) IsValid() bool {
	switch f {
	case FilterLike, FilterExact, FilterDateGte, FilterDateLte, FilterGte, FilterLte, FilterRelation:
		return true
	}
	return false
}

type Filter struct {
	Operator FilterOperator
	Field    string
	Value    string
}

// FindFiltersInUri parses a URI string and extracts filter parameters.
// Filters are expected in the format: ?filter[@<operator>:<field>]=<value>
// E.g., ?filter[@like:username]=test&filter[@date-lte:createdAt]=2026-02-25T10:50:20Z
func FindFiltersInUri(uriStr string) ([]Filter, error) {
	u, err := url.Parse(uriStr)
	if err != nil {
		return nil, fmt.Errorf("invalid uri: %w", err)
	}

	var filters []Filter
	for key, values := range u.Query() {
		if len(values) == 0 {
			continue
		}

		// Example key: filter[@like:username] or filter[@date-gte]
		if strings.HasPrefix(key, "filter[@") && strings.HasSuffix(key, "]") {
			inner := strings.TrimSuffix(strings.TrimPrefix(key, "filter[@"), "]")
			parts := strings.SplitN(inner, ":", 2)
			opStr := parts[0]

			var field string
			if len(parts) > 1 {
				field = parts[1]
			}

			op := FilterOperator(opStr)
			if !op.IsValid() {
				continue
			}

			filters = append(filters, Filter{
				Operator: op,
				Field:    field,
				Value:    values[0],
			})
		}
	}

	return filters, nil
}
