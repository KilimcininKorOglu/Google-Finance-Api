package api

import (
	"net/url"
	"testing"
)

// The published contract of /v1/market/movers (docs.go): an unknown category
// falls back to most-active, a count outside 1-100 falls back to 10, and a
// negative offset falls back to 0. The endpoint never rejects a request.
func TestMoversQueryFallsBackToDefaults(t *testing.T) {
	tests := []struct {
		query    string
		category string
		count    int
		offset   int
	}{
		{"", "most-active", 10, 0},
		{"category=gainers&count=50&offset=20", "gainers", 50, 20},
		{"category=losers&count=1", "losers", 1, 0},
		{"count=100", "most-active", 100, 0},
		{"category=GAINERS", "most-active", 10, 0},
		{"category=<script>", "most-active", 10, 0},
		{"count=0", "most-active", 10, 0},
		{"count=101", "most-active", 10, 0},
		{"count=-5", "most-active", 10, 0},
		{"count=abc", "most-active", 10, 0},
		{"count=99999999999999999999", "most-active", 10, 0},
		{"offset=-1", "most-active", 10, 0},
		{"offset=1.5", "most-active", 10, 0},
	}
	for _, tt := range tests {
		q, err := url.ParseQuery(tt.query)
		if err != nil {
			t.Fatalf("ParseQuery(%q): %v", tt.query, err)
		}
		category, count, offset := moversQuery(q)
		if category != tt.category || count != tt.count || offset != tt.offset {
			t.Errorf("%q: got (%s, %d, %d), want (%s, %d, %d)",
				tt.query, category, count, offset, tt.category, tt.count, tt.offset)
		}
	}
}
