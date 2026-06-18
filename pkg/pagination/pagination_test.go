package pagination

import (
	"net/url"
	"testing"
)

func TestParse_Defaults(t *testing.T) {
	p := Parse(url.Values{}, nil, nil)
	if p.Page != defaultPage || p.PageSize != defaultPageSize {
		t.Fatalf("got page=%d size=%d", p.Page, p.PageSize)
	}
	if p.Offset() != 0 {
		t.Fatalf("offset = %d, want 0", p.Offset())
	}
}

func TestParse_ClampsPageSize(t *testing.T) {
	q := url.Values{"page_size": {"5000"}, "page": {"3"}}
	p := Parse(q, nil, nil)
	if p.PageSize != maxPageSize {
		t.Errorf("page size = %d, want %d", p.PageSize, maxPageSize)
	}
	if p.Offset() != (3-1)*maxPageSize {
		t.Errorf("offset = %d", p.Offset())
	}
}

func TestParse_SortAllowList(t *testing.T) {
	allowed := map[string]bool{"created_at": true}
	q := url.Values{"sort": {"-created_at"}}
	p := Parse(q, allowed, nil)
	if p.SortBy != "created_at" || !p.SortDesc {
		t.Errorf("sort=%q desc=%v", p.SortBy, p.SortDesc)
	}

	q2 := url.Values{"sort": {"password_hash"}} // not allowed -> dropped
	p2 := Parse(q2, allowed, nil)
	if p2.SortBy != "" {
		t.Errorf("expected disallowed sort dropped, got %q", p2.SortBy)
	}
}

func TestParse_FilterAllowList(t *testing.T) {
	allowed := map[string]bool{"status": true}
	q := url.Values{"filter[status]": {"active"}, "filter[evil]": {"x"}}
	p := Parse(q, nil, allowed)
	if p.Filters["status"] != "active" {
		t.Errorf("status filter = %q", p.Filters["status"])
	}
	if _, ok := p.Filters["evil"]; ok {
		t.Error("disallowed filter should be dropped")
	}
}

func TestNewMeta(t *testing.T) {
	p := Params{Page: 1, PageSize: 20}
	m := NewMeta(p, 45)
	if m.TotalPages != 3 {
		t.Errorf("total pages = %d, want 3", m.TotalPages)
	}
}
