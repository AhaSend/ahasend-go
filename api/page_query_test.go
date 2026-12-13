package api

import (
	"net/url"
	"testing"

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
