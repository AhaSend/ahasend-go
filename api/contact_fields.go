package api

import (
	"context"
	"net/http"

	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/AhaSend/ahasend-go/models/responses"
	"github.com/google/uuid"
)

// ContactFieldsAPIService ContactFieldsAPI service
type ContactFieldsAPIService service

/*
GetContactFields List Contact Fields

# Returns every contact field of the account, in the order that the dashboard shows them

An account has at most 100 fields, so the list has no pages.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return ContactFieldsResponse, *http.Response, error
*/
func (a *ContactFieldsAPIService) GetContactFields(
	ctx context.Context,
	accountId uuid.UUID,
	opts ...RequestOption,
) (*responses.ContactFieldsResponse, *http.Response, error) {
	var result responses.ContactFieldsResponse

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/contact-fields",
		PathParams:   map[string]string{"account_id": accountId.String()},
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
CreateContactField Create Contact Field

# Adds a contact field to the account, so that contacts can hold values under its key in their attributes

A nil or empty label makes the key the label. The key and the type never
change.

Returns 409 when the key or the label clashes with another field's key or
label, while a field with the key is still being removed from the contacts,
or when the account has 100 fields. A 409 with
Idempotent-Replayed: false means a request with the same key is still
running; the error carries its Retry-After. Unlike most operations, a 4xx
answer is not stored for the idempotency key, so a retry with the same key
runs again.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param request CreateContactFieldRequest - the field to create
	@param opts ...RequestOption - optional request options, including WithIdempotencyKey
	@return ContactField, *http.Response, error
*/
func (a *ContactFieldsAPIService) CreateContactField(
	ctx context.Context,
	accountId uuid.UUID,
	request requests.CreateContactFieldRequest,
	opts ...RequestOption,
) (*responses.ContactField, *http.Response, error) {
	var result responses.ContactField

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/contact-fields",
		PathParams:   map[string]string{"account_id": accountId.String()},
		Body:         request,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
GetContactField Get Contact Field

# Returns one contact field of the account

Pass the raw key; the SDK encodes it once in the path.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param key The field's key
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return ContactField, *http.Response, error
*/
func (a *ContactFieldsAPIService) GetContactField(
	ctx context.Context,
	accountId uuid.UUID,
	key string,
	opts ...RequestOption,
) (*responses.ContactField, *http.Response, error) {
	var result responses.ContactField

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/contact-fields/{key}",
		PathParams:   contactFieldPathParams(accountId, key),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
UpdateContactField Update Contact Field

# Changes the label of a contact field

The label is the only property that changes: a field's key and type never
change. Returns 409 when the label clashes with another field's label or
key. Pass the raw key; the SDK encodes it once in the path.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param key The field's key
	@param request UpdateContactFieldRequest - the new label
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return ContactField, *http.Response, error
*/
func (a *ContactFieldsAPIService) UpdateContactField(
	ctx context.Context,
	accountId uuid.UUID,
	key string,
	request requests.UpdateContactFieldRequest,
	opts ...RequestOption,
) (*responses.ContactField, *http.Response, error) {
	var result responses.ContactField

	config := RequestConfig{
		Method:       http.MethodPut,
		PathTemplate: "/v2/accounts/{account_id}/contact-fields/{key}",
		PathParams:   contactFieldPathParams(accountId, key),
		Body:         request,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
DeleteContactField Delete Contact Field

# Deletes a contact field

The field goes at once, and its values are removed from every contact in the
background; until that is done, its key cannot be used for a new field.
Emails and templates that print the field are not checked: the value prints
empty. A field that a live segment, an automation or a sign-up form uses
cannot be deleted: the API returns 409, and the message names them. Pass the
raw key; the SDK encodes it once in the path.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param key The field's key
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return SuccessResponse, *http.Response, error
*/
func (a *ContactFieldsAPIService) DeleteContactField(
	ctx context.Context,
	accountId uuid.UUID,
	key string,
	opts ...RequestOption,
) (*common.SuccessResponse, *http.Response, error) {
	var result common.SuccessResponse

	config := RequestConfig{
		Method:       http.MethodDelete,
		PathTemplate: "/v2/accounts/{account_id}/contact-fields/{key}",
		PathParams:   contactFieldPathParams(accountId, key),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

// contactFieldPathParams returns the path parameters of one contact field.
func contactFieldPathParams(accountId uuid.UUID, key string) map[string]string {
	return map[string]string{
		"account_id": accountId.String(),
		"key":        key,
	}
}
