package paginate_test

import (
	"testing"

	"github.com/gotech-hub/go-paginate"
)

func query(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestParseQuery_Defaults(t *testing.T) {
	req := paginate.ParseQuery(query(nil))
	if req.Page != 1 || req.Limit != 20 {
		t.Errorf("defaults: got page=%d limit=%d", req.Page, req.Limit)
	}
}

func TestParseQuery_Values(t *testing.T) {
	req := paginate.ParseQuery(query(map[string]string{"page": "3", "limit": "50"}))
	if req.Page != 3 || req.Limit != 50 {
		t.Errorf("got page=%d limit=%d", req.Page, req.Limit)
	}
}

func TestParseQuery_ClampLimit(t *testing.T) {
	req := paginate.ParseQuery(query(map[string]string{"limit": "999"}))
	if req.Limit != 100 {
		t.Errorf("limit should be capped at 100, got %d", req.Limit)
	}
}

func TestRequest_SQL(t *testing.T) {
	req := paginate.Request{Page: 3, Limit: 10}
	limit, offset := req.SQL()
	if limit != 10 || offset != 20 {
		t.Errorf("SQL: got limit=%d offset=%d, want 10,20", limit, offset)
	}
}

func TestNewResponse(t *testing.T) {
	items := []string{"a", "b", "c"}
	req := paginate.Request{Page: 2, Limit: 3}
	resp := paginate.NewResponse(items, 10, req)

	if resp.TotalPages != 4 {
		t.Errorf("total_pages: got %d, want 4", resp.TotalPages)
	}
	if !resp.HasPrev {
		t.Error("page 2 should have prev")
	}
	if !resp.HasNext {
		t.Error("page 2 of 4 should have next")
	}
}

func TestNewResponse_NilItems(t *testing.T) {
	resp := paginate.NewResponse[string](nil, 0, paginate.Request{Page: 1, Limit: 20})
	if resp.Items == nil {
		t.Error("items should be empty slice, not nil")
	}
}

func TestEncodeDecode_Cursor(t *testing.T) {
	raw := "user:12345"
	encoded := paginate.EncodeCursor(raw)
	decoded := paginate.DecodeCursor(encoded)
	if decoded != raw {
		t.Errorf("round-trip: got %q, want %q", decoded, raw)
	}
}

func TestDecodeCursor_Invalid(t *testing.T) {
	if v := paginate.DecodeCursor("not-base64!!!"); v != "" {
		t.Errorf("expected empty for invalid cursor, got %q", v)
	}
}

func TestNewCursorResponse_HasNext(t *testing.T) {
	// Fetch limit+1 items to detect next page.
	items := []int{1, 2, 3, 4, 5, 6} // limit=5, so 6 items means has_next
	resp := paginate.NewCursorResponse(items, 5, func(v int) string {
		return string(rune('0' + v))
	})
	if !resp.HasNext {
		t.Error("expected has_next=true")
	}
	if len(resp.Items) != 5 {
		t.Errorf("items trimmed to limit: got %d", len(resp.Items))
	}
}

func TestParseCursorQuery_Defaults(t *testing.T) {
	req := paginate.ParseCursorQuery(query(nil))
	if req.Limit != 20 || req.Cursor != "" {
		t.Errorf("defaults: got limit=%d cursor=%q", req.Limit, req.Cursor)
	}
}
