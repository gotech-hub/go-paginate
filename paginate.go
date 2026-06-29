// Package paginate provides offset-based and cursor-based pagination helpers
// for REST APIs and gRPC list endpoints.
//
// # Offset pagination
//
//	req := paginate.ParseRequest(c)       // parse ?page=2&limit=20 from Echo context
//	limit, offset := req.SQL()            // → 20, 20
//	resp := paginate.NewResponse(users, total, req)
//
// # Cursor pagination
//
//	req := paginate.ParseCursorRequest(c) // parse ?cursor=&limit=20
//	// encode next cursor from last item ID
//	next := paginate.EncodeCursor("user:99")
package paginate

import (
	"encoding/base64"
	"math"
	"strconv"
	"strings"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

// Request holds offset-based pagination parameters.
type Request struct {
	Page  int // 1-based
	Limit int
}

// ParseQuery parses page/limit from generic string getters (compatible with
// Echo, Gin, net/url.Values, etc.). page defaults to 1, limit to 20, max 100.
func ParseQuery(get func(key string) string) Request {
	page, _ := strconv.Atoi(get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(get("limit"))
	if limit < 1 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	return Request{Page: page, Limit: limit}
}

// Offset returns the SQL OFFSET value for this page.
func (r Request) Offset() int { return (r.Page - 1) * r.Limit }

// SQL returns (limit, offset) ready to pass into a SQL query.
func (r Request) SQL() (limit, offset int) { return r.Limit, r.Offset() }

// Response is a generic paginated response envelope.
type Response[T any] struct {
	Items      []T   `json:"items"`
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// NewResponse builds a Response from a slice of items, total count, and the
// originating Request. Items may be nil; it is coerced to an empty slice.
func NewResponse[T any](items []T, total int64, req Request) Response[T] {
	if items == nil {
		items = []T{}
	}
	totalPages := int(math.Ceil(float64(total) / float64(req.Limit)))
	if totalPages < 1 {
		totalPages = 1
	}
	return Response[T]{
		Items:      items,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
		HasNext:    req.Page < totalPages,
		HasPrev:    req.Page > 1,
	}
}

// CursorRequest holds cursor-based pagination parameters.
// Cursor tokens are opaque base64-encoded strings.
type CursorRequest struct {
	Cursor string
	Limit  int
}

// ParseCursorQuery parses cursor/limit from generic string getters.
func ParseCursorQuery(get func(key string) string) CursorRequest {
	limit, _ := strconv.Atoi(get("limit"))
	if limit < 1 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	return CursorRequest{Cursor: get("cursor"), Limit: limit}
}

// DecodeCursor base64-decodes a cursor token. Returns "" on invalid input.
func DecodeCursor(tok string) string {
	if tok == "" {
		return ""
	}
	b, err := base64.URLEncoding.DecodeString(tok)
	if err != nil {
		return ""
	}
	return string(b)
}

// EncodeCursor base64-encodes a raw cursor value (e.g. an ID or composite key).
func EncodeCursor(raw string) string {
	return base64.URLEncoding.EncodeToString([]byte(raw))
}

// CursorResponse is a generic cursor-paginated response envelope.
type CursorResponse[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasNext    bool   `json:"has_next"`
}

// NewCursorResponse builds a CursorResponse. If len(items) > limit, the extra
// item is used to determine HasNext and is trimmed from Items.
// The nextCursorFn extracts the cursor value from the last returned item.
func NewCursorResponse[T any](items []T, limit int, nextCursorFn func(T) string) CursorResponse[T] {
	hasNext := len(items) > limit
	if hasNext {
		items = items[:limit]
	}
	var nextCursor string
	if hasNext && len(items) > 0 {
		nextCursor = EncodeCursor(nextCursorFn(items[len(items)-1]))
	}
	if items == nil {
		items = []T{}
	}
	return CursorResponse[T]{Items: items, NextCursor: nextCursor, HasNext: hasNext}
}

// SQLCursorWhere returns a WHERE clause fragment for cursor-based SQL queries.
// column is the column name (e.g. "id"), cursor is the decoded cursor value.
// Returns an empty string if cursor is empty (meaning: start from the beginning).
func SQLCursorWhere(column, cursor string) string {
	if cursor == "" {
		return ""
	}
	// Sanitise: allow only identifiers (letters, digits, underscore, dot).
	safe := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '.' {
			return r
		}
		return -1
	}, column)
	return safe + " > '" + strings.ReplaceAll(cursor, "'", "''") + "'"
}
