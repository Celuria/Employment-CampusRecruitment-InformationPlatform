package pagination

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQuery_Normalize(t *testing.T) {
	tests := []struct {
		name             string
		q                Query
		wantPage         int
		wantPageSize     int
	}{
		{"zero values use defaults", Query{}, DefaultPage, DefaultPageSize},
		{"negative page uses default", Query{Page: -1, PageSize: 20}, DefaultPage, 20},
		{"negative pageSize uses default", Query{Page: 2, PageSize: -5}, 2, DefaultPageSize},
		{"normal values", Query{Page: 3, PageSize: 15}, 3, 15},
		{"pageSize exceeds max capped", Query{Page: 1, PageSize: 200}, 1, MaxPageSize},
		{"pageSize equals max", Query{Page: 1, PageSize: MaxPageSize}, 1, MaxPageSize},
		{"both zero", Query{Page: 0, PageSize: 0}, DefaultPage, DefaultPageSize},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page, pageSize := tt.q.Normalize()
			assert.Equal(t, tt.wantPage, page)
			assert.Equal(t, tt.wantPageSize, pageSize)
		})
	}
}

func TestQuery_Offset(t *testing.T) {
	tests := []struct {
		name string
		q    Query
		want int
	}{
		{"defaults offset 0", Query{}, 0},
		{"page 2 pageSize 10 offset 10", Query{Page: 2, PageSize: 10}, 10},
		{"page 3 pageSize 20 offset 40", Query{Page: 3, PageSize: 20}, 40},
		{"page 1 pageSize 100 offset 0", Query{Page: 1, PageSize: 100}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.q.Offset())
		})
	}
}

func TestQuery_Limit(t *testing.T) {
	tests := []struct {
		name string
		q    Query
		want int
	}{
		{"default limit", Query{}, DefaultPageSize},
		{"custom limit", Query{PageSize: 20}, 20},
		{"capped at max", Query{PageSize: MaxPageSize + 50}, MaxPageSize},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.q.Limit())
		})
	}
}

func TestParsePage(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"empty string", "", DefaultPage},
		{"valid number", "5", 5},
		{"negative number", "-1", DefaultPage},
		{"non-numeric", "abc", DefaultPage},
		{"zero", "0", DefaultPage},
		{"with spaces", " 3 ", DefaultPage},
		{"decimals", "3.5", DefaultPage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, ParsePage(tt.input))
		})
	}
}

func TestParsePageSize(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"empty string", "", DefaultPageSize},
		{"valid number", "20", 20},
		{"exceeds max capped", "150", MaxPageSize},
		{"negative", "-5", DefaultPageSize},
		{"non-numeric", "xyz", DefaultPageSize},
		{"zero", "0", DefaultPageSize},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, ParsePageSize(tt.input))
		})
	}
}
