package api

import (
	"fmt"
	"net/url"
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
