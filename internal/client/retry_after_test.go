package client

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	tests := []struct {
		name, header string
		want         *time.Duration
	}{
		{"missing", "", nil},
		{"seconds", " \t120 ", new(2 * time.Minute)},
		{"zero", "0", new(time.Duration)},
		{"negative", "-1", nil},
		{"signed", "+1", nil},
		{"fraction", "0.5", nil},
		{"malformed", "tomorrow", nil},
		{"maximum whole seconds", "9223372036", new(9223372036 * time.Second)},
		{"duration overflow", "9223372037", nil},
		{"integer overflow", "18446744073709551616", nil},
		{"future", now.Add(time.Minute).Format(http.TimeFormat), new(time.Minute)},
		{"now", now.Format(http.TimeFormat), new(time.Duration)},
		{"past", now.Add(-time.Hour).Format(http.TimeFormat), new(time.Duration)},
		{"date overflow", now.AddDate(300, 0, 0).Format(http.TimeFormat), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, parseRetryAfter(tt.header, now))
		})
	}
}
