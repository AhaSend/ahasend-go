package api

import (
	"net/url"
	"testing"
	"time"

	"github.com/AhaSend/ahasend-go"
	"github.com/stretchr/testify/assert"
)

func TestCursorPageQuery(t *testing.T) {
	tests := []struct {
		name   string
		limit  *int32
		after  *string
		before *string
		want   url.Values
	}{
		{
			name: "a nil limit gives the default",
			want: url.Values{"limit": {"20"}},
		},
		{
			name:  "a set limit and after are sent",
			limit: ahasend.Int32(5),
			after: ahasend.String("after-cursor"),
			want:  url.Values{"limit": {"5"}, "after": {"after-cursor"}},
		},
		{
			name:   "before is sent",
			before: ahasend.String("before-cursor"),
			want:   url.Values{"limit": {"20"}, "before": {"before-cursor"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, cursorPageQuery(tt.limit, 20, tt.after, tt.before))
		})
	}
}

func TestSetTimeRange(t *testing.T) {
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 10, 10, 0, 0, 123456000, time.FixedZone("", 3600))
	tests := []struct {
		name     string
		from, to *time.Time
		want     url.Values
	}{
		{name: "nil times are left out", want: url.Values{}},
		{name: "a set start is sent", from: &from, want: url.Values{"from_time": {"2026-12-01T00:00:00Z"}}},
		{name: "a set end keeps its fraction and its zone", to: &to, want: url.Values{"to_time": {"2026-12-10T10:00:00.123456+01:00"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := url.Values{}
			setTimeRange(query, tt.from, tt.to)
			assert.Equal(t, tt.want, query)
		})
	}
}
