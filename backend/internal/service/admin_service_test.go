package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestParseDateTime(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  time.Time
		err   bool
	}{
		{"RFC3339", "2026-06-15T14:00:00+08:00",
			time.Date(2026, 6, 15, 14, 0, 0, 0, time.FixedZone("CST", 8*3600)), false},
		{"T format no TZ", "2026-06-15T14:00:00",
			time.Date(2026, 6, 15, 14, 0, 0, 0, time.Local), false},
		{"space format", "2026-06-15 14:00:00",
			time.Date(2026, 6, 15, 14, 0, 0, 0, time.Local), false},
		{"invalid", "not-a-date", time.Time{}, true},
		{"empty", "", time.Time{}, true},
		{"ISO date only (falls through)", "2026-06-15", time.Time{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDateTime(tt.input)
			if tt.err {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.True(t, tt.want.Equal(got), "expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestParseDate(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  time.Time
		err   bool
	}{
		{"date only", "2026-06-15",
			time.Date(2026, 6, 15, 0, 0, 0, 0, time.Local), false},
		{"T format", "2026-06-15T14:30:00",
			time.Date(2026, 6, 15, 0, 0, 0, 0, time.Local), false},
		{"RFC3339", "2026-06-15T14:30:00+08:00",
			time.Date(2026, 6, 15, 0, 0, 0, 0, time.Local), false},
		{"invalid", "abc", time.Time{}, true},
		{"empty", "", time.Time{}, true},
		{"other invalid", "2026/06/15", time.Time{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDate(tt.input)
			if tt.err {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}
