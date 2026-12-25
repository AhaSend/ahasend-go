package api

import (
	"fmt"
	"net/url"
	"time"
)

// cursorPageQuery returns the query of a cursor page: limit when it is set,
// or defaultLimit when it is nil, and the after and before cursors when they
// are set.
func cursorPageQuery(limit *int32, defaultLimit int32, after, before *string) url.Values {
	queryParams := url.Values{}
	if limit != nil {
		queryParams.Set("limit", fmt.Sprintf("%d", *limit))
	} else {
		queryParams.Set("limit", fmt.Sprintf("%d", defaultLimit))
	}
	if after != nil {
		queryParams.Set("after", *after)
	}
	if before != nil {
		queryParams.Set("before", *before)
	}
	return queryParams
}

// setTimeRange sets from_time and to_time to the times that are set. Both ends
// are included, so a time keeps its fraction of a second: without it, a
// to_time taken from an answer would leave out the entry of that time.
func setTimeRange(queryParams url.Values, from, to *time.Time) {
	if from != nil {
		queryParams.Set("from_time", from.Format(time.RFC3339Nano))
	}
	if to != nil {
		queryParams.Set("to_time", to.Format(time.RFC3339Nano))
	}
}
