package api

import (
	"context"
	"net/http"
	"time"

	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/AhaSend/ahasend-go/models/responses"
	"github.com/google/uuid"
)

// EventsAPIService EventsAPI service
type EventsAPIService service

/*
SendEvent Send Event

# Stores a custom event of one contact, and dispatches it to the automations that listen for it

The event names its contact by ContactID, or by Email, ExternalID or both. An
Email that the account does not have makes the contact; an event never
changes a contact that exists. An event that happened more than 72 hours ago
is stored without dispatch, and the answer's Dispatched is false. A refused
event is a 400 with the reason, and nothing of it is stored.

A request with an Idempotency-Key stores its event at most once. Its 202 and
its 400 are stored for the key, and an identical retry with the same key
replays them, so send a corrected event with a new key. A 409 with
Idempotent-Replayed: false means a request with the same key is still
running; the error carries its Retry-After.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param request SendEventRequest - the event
	@param opts ...RequestOption - optional request options, including WithIdempotencyKey
	@return EventReceipt, *http.Response, error
*/
func (a *EventsAPIService) SendEvent(
	ctx context.Context,
	accountId uuid.UUID,
	request requests.SendEventRequest,
	opts ...RequestOption,
) (*responses.EventReceipt, *http.Response, error) {
	var result responses.EventReceipt

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/events",
		PathParams:   map[string]string{"account_id": accountId.String()},
		Body:         request,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
GetEvents List Events

# Returns the stored events of a contact, of an event name, or of both, latest received first

Name the contact with one of ContactID, Email and ExternalID. FromTime and
ToTime bound the received time, both included. Events are kept 180 days. It
needs the contacts:read scope as well as events:read.

A read that takes more than 15 seconds answers 503, which the client retries
as any 5xx; a narrower FromTime and ToTime helps.

Query Parameters:
- `contact_id`, `email`, `external_id`: The contact; one of them at most
- `event`: The event name
- `from_time`: The earliest received time, in RFC3339
- `to_time`: The latest received time, in RFC3339
- `limit`: Maximum number of events to return (1-100, default: 100)
- `after`: Cursor for the next page; cannot be combined with `before`
- `before`: Cursor for the previous page; cannot be combined with `after`

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param params GetEventsParams - query parameters
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return PaginatedEventsResponse, *http.Response, error
*/
func (a *EventsAPIService) GetEvents(
	ctx context.Context,
	accountId uuid.UUID,
	params requests.GetEventsParams,
	opts ...RequestOption,
) (*responses.PaginatedEventsResponse, *http.Response, error) {
	var result responses.PaginatedEventsResponse

	queryParams := cursorPageQuery(params.Limit, 100, params.After, params.Before)
	if params.ContactID != nil {
		queryParams.Set("contact_id", params.ContactID.String())
	}
	if params.Email != nil {
		queryParams.Set("email", *params.Email)
	}
	if params.ExternalID != nil {
		queryParams.Set("external_id", *params.ExternalID)
	}
	if params.Event != nil {
		queryParams.Set("event", *params.Event)
	}
	if params.FromTime != nil {
		queryParams.Set("from_time", params.FromTime.Format(time.RFC3339))
	}
	if params.ToTime != nil {
		queryParams.Set("to_time", params.ToTime.Format(time.RFC3339))
	}

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/events",
		PathParams:   map[string]string{"account_id": accountId.String()},
		QueryParams:  queryParams,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
SendEventBatch Send Events in a Batch

# Stores one through 100 custom events

Each event is checked alone, as SendEvent checks it, and a refused event does
not stop the others: read Stored, Failed, and each result's Outcome and
Reason, in the order of the request. An event that happened more than 72
hours ago is stored without dispatch, with the outcome
common.EventOutcomeStoredNotDispatched. An event that failed because of an
error in AhaSend is sent again in a new request, with a new key; an event
refused for its data fails again. A 400 is for a request that has no event
or more than 100.

A request with an Idempotency-Key stores its events at most once. Its 202 and
its 400 are stored for the key, and an identical retry with the same key
replays them, so send a corrected batch with a new key. A 409 with Idempotent-Replayed: false means a request with the
same key is still running; the error carries its Retry-After. A batch over
the account's rate limit gets 429 with Retry-After, which the client honours
when it retries.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param request SendEventBatchRequest - the events
	@param opts ...RequestOption - optional request options, including WithIdempotencyKey
	@return SendEventBatchResponse, *http.Response, error
*/
func (a *EventsAPIService) SendEventBatch(
	ctx context.Context,
	accountId uuid.UUID,
	request requests.SendEventBatchRequest,
	opts ...RequestOption,
) (*responses.SendEventBatchResponse, *http.Response, error) {
	var result responses.SendEventBatchResponse

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/events/batch",
		PathParams:   map[string]string{"account_id": accountId.String()},
		Body:         request,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
GetEventNames List Event Names

# Returns the account's custom event names, by name, each with the types of its fields and the day of its last event

The list holds the names that the account has stored events of and the names
that it saved. A name that was not saved leaves the list when its last event
is removed; a saved name stays until it is deleted. An account has at most
500 names, so the list has no pages.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return EventNamesResponse, *http.Response, error
*/
func (a *EventsAPIService) GetEventNames(
	ctx context.Context,
	accountId uuid.UUID,
	opts ...RequestOption,
) (*responses.EventNamesResponse, *http.Response, error) {
	var result responses.EventNamesResponse

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/events/names",
		PathParams:   map[string]string{"account_id": accountId.String()},
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
GetEventName Get Event Name

# Returns one custom event name of the account, with the types of its fields and the day of its last event

Pass the raw name; the SDK encodes it once in the path.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param name The event name
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return EventName, *http.Response, error
*/
func (a *EventsAPIService) GetEventName(
	ctx context.Context,
	accountId uuid.UUID,
	name string,
	opts ...RequestOption,
) (*responses.EventName, *http.Response, error) {
	var result responses.EventName

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/events/names/{name}",
		PathParams:   eventNamePathParams(accountId, name),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
SaveEventName Save Event Name

# Saves an event name with the types of the fields of its data, before the name's first event or after it

The types replace all the types that the name had; nil or empty Fields saves
the name without types. They hold for the events that come after the save:
stored events, and the data of runs, stay as they are. A new name is refused
when the account has 500 names, the saved ones included. Pass the raw name;
the SDK encodes it once in the path.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param name The event name
	@param request SaveEventNameRequest - the types of the name's fields
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return EventName, *http.Response, error
*/
func (a *EventsAPIService) SaveEventName(
	ctx context.Context,
	accountId uuid.UUID,
	name string,
	request requests.SaveEventNameRequest,
	opts ...RequestOption,
) (*responses.EventName, *http.Response, error) {
	var result responses.EventName

	config := RequestConfig{
		Method:       http.MethodPut,
		PathTemplate: "/v2/accounts/{account_id}/events/names/{name}",
		PathParams:   eventNamePathParams(accountId, name),
		Body:         request,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
DeleteEventName Delete Event Name

# Deletes an event name that has no last event day

Returns 409 while the name has a last event day (LastEventOn), and the
message says when it can be deleted, or when a name that was not saved
leaves the list by itself. An automation that names the event stays as it
is. Pass the raw name; the SDK encodes it once in the path.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param name The event name
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return SuccessResponse, *http.Response, error
*/
func (a *EventsAPIService) DeleteEventName(
	ctx context.Context,
	accountId uuid.UUID,
	name string,
	opts ...RequestOption,
) (*common.SuccessResponse, *http.Response, error) {
	var result common.SuccessResponse

	config := RequestConfig{
		Method:       http.MethodDelete,
		PathTemplate: "/v2/accounts/{account_id}/events/names/{name}",
		PathParams:   eventNamePathParams(accountId, name),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

// eventNamePathParams returns the path parameters of one event name.
func eventNamePathParams(accountId uuid.UUID, name string) map[string]string {
	return map[string]string{
		"account_id": accountId.String(),
		"name":       name,
	}
}
