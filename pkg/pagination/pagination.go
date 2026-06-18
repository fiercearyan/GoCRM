// Package pagination parses and validates pagination, sorting, and filtering
// parameters from HTTP query strings, supporting the Constitution's API rules.
package pagination

import (
	"net/url"
	"strconv"
	"strings"
)

const (
	defaultPage     = 1
	defaultPageSize = 20
	maxPageSize     = 100
)

// Params holds normalized pagination/sort/filter input.
type Params struct {
	Page     int
	PageSize int
	// SortBy is a validated column name (caller maps to an allow-list).
	SortBy string
	// SortDesc indicates descending order.
	SortDesc bool
	// Filters holds simple key=value filters (allow-listed by the caller).
	Filters map[string]string
}

// Offset returns the SQL OFFSET for the current page.
func (p Params) Offset() int { return (p.Page - 1) * p.PageSize }

// Limit returns the SQL LIMIT (page size).
func (p Params) Limit() int { return p.PageSize }

// Parse reads page, page_size, sort, and arbitrary filter[...] params from the
// query. allowedSort and allowedFilter act as allow-lists to prevent injection
// of arbitrary column names into ORDER BY / WHERE clauses.
func Parse(q url.Values, allowedSort map[string]bool, allowedFilter map[string]bool) Params {
	p := Params{
		Page:     atoiDefault(q.Get("page"), defaultPage),
		PageSize: atoiDefault(q.Get("page_size"), defaultPageSize),
		Filters:  map[string]string{},
	}
	if p.Page < 1 {
		p.Page = defaultPage
	}
	if p.PageSize < 1 {
		p.PageSize = defaultPageSize
	}
	if p.PageSize > maxPageSize {
		p.PageSize = maxPageSize
	}

	if sort := q.Get("sort"); sort != "" {
		col := sort
		if strings.HasPrefix(sort, "-") {
			col = strings.TrimPrefix(sort, "-")
			p.SortDesc = true
		}
		if allowedSort[col] {
			p.SortBy = col
		}
	}

	for key, vals := range q {
		if !strings.HasPrefix(key, "filter[") || !strings.HasSuffix(key, "]") {
			continue
		}
		field := strings.TrimSuffix(strings.TrimPrefix(key, "filter["), "]")
		if allowedFilter[field] && len(vals) > 0 {
			p.Filters[field] = vals[0]
		}
	}
	return p
}

// Meta is the pagination metadata returned in the response envelope.
type Meta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalItems int64 `json:"total_items"`
	TotalPages int64 `json:"total_pages"`
}

// NewMeta builds response metadata from params and a total count.
func NewMeta(p Params, total int64) Meta {
	pages := total / int64(p.PageSize)
	if total%int64(p.PageSize) != 0 {
		pages++
	}
	return Meta{Page: p.Page, PageSize: p.PageSize, TotalItems: total, TotalPages: pages}
}

func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}
