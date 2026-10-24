// Package pagination provides the bounded page contract shared by API modules.
package pagination

import (
	"fmt"
	"strconv"
)

const DefaultPageSize = 50
const MaxPageSize = 100

// Params is a one-based page request with a bounded page size.
type Params struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

// Parse validates optional page and page_size query values.
func Parse(page, pageSize string) (Params, error) {
	result := Params{Page: 1, PageSize: DefaultPageSize}
	if page != "" {
		value, err := strconv.Atoi(page)
		if err != nil || value < 1 {
			return Params{}, fmt.Errorf("page must be a positive integer")
		}
		result.Page = value
	}
	if pageSize != "" {
		value, err := strconv.Atoi(pageSize)
		if err != nil || value < 1 || value > MaxPageSize {
			return Params{}, fmt.Errorf("page_size must be between 1 and %d", MaxPageSize)
		}
		result.PageSize = value
	}
	maxInt := int(^uint(0) >> 1)
	if result.Page-1 > maxInt/result.PageSize {
		return Params{}, fmt.Errorf("page offset is too large")
	}
	return result, nil
}

// Offset is the number of rows to skip for this page.
func (p Params) Offset() int { return (p.Page - 1) * p.PageSize }

// Result is the shared paginated list response.
type Result[T any] struct {
	Items    []T `json:"items"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}
