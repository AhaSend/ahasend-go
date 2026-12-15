package api

import (
	"context"
	"net/http"

	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/AhaSend/ahasend-go/models/responses"
	"github.com/google/uuid"
)

// ConsentRecordsAPIService ConsentRecordsAPI service
type ConsentRecordsAPIService service

/*
GetConsentRecords List Consent Records

# Returns the account's consent records, newest first, also those of deleted contacts

A record past its keeping is gone.

Query Parameters:
- `email`: Records of one whole address; trimmed and lowercased before it is compared
- `limit`: Maximum number of records to return (1-100, default: 100)
- `after`: Cursor for the next page; cannot be combined with `before`
- `before`: Cursor for the previous page; cannot be combined with `after`

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param params GetConsentRecordsParams - query parameters
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return PaginatedConsentRecordsResponse, *http.Response, error
*/
func (a *ConsentRecordsAPIService) GetConsentRecords(
	ctx context.Context,
	accountId uuid.UUID,
	params requests.GetConsentRecordsParams,
	opts ...RequestOption,
) (*responses.PaginatedConsentRecordsResponse, *http.Response, error) {
	var result responses.PaginatedConsentRecordsResponse

	queryParams := cursorPageQuery(params.Limit, 100, params.After, params.Before)
	if params.Email != nil {
		queryParams.Set("email", *params.Email)
	}

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/consent-records",
		PathParams:   map[string]string{"account_id": accountId.String()},
		QueryParams:  queryParams,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
GetConsentRecord Get Consent Record

# Returns one consent record of the account, also one of a deleted contact

A record is deleted only on the consent records page of the dashboard.
Returns 404 for a record past its keeping.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param recordId Consent record ID
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return ConsentRecord, *http.Response, error
*/
func (a *ConsentRecordsAPIService) GetConsentRecord(
	ctx context.Context,
	accountId uuid.UUID,
	recordId uuid.UUID,
	opts ...RequestOption,
) (*responses.ConsentRecord, *http.Response, error) {
	var result responses.ConsentRecord

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/consent-records/{record_id}",
		PathParams: map[string]string{
			"account_id": accountId.String(),
			"record_id":  recordId.String(),
		},
		Result: &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}
