package api

import (
	"context"
	"net/http"

	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/AhaSend/ahasend-go/models/responses"
	"github.com/google/uuid"
)

// FormsAPIService FormsAPI service
type FormsAPIService service

/*
GetForms List Forms

# Returns the account's sign-up forms in newest-first order

Query Parameters:
- `limit`: Maximum number of forms to return (1-100, default: 100)
- `after`: Cursor for the next page; cannot be combined with `before`
- `before`: Cursor for the previous page; cannot be combined with `after`

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param params GetFormsParams - query parameters
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return PaginatedFormsResponse, *http.Response, error
*/
func (a *FormsAPIService) GetForms(
	ctx context.Context,
	accountId uuid.UUID,
	params requests.GetFormsParams,
	opts ...RequestOption,
) (*responses.PaginatedFormsResponse, *http.Response, error) {
	var result responses.PaginatedFormsResponse

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/forms",
		PathParams:   map[string]string{"account_id": accountId.String()},
		QueryParams:  cursorPageQuery(params.Limit, 100, params.After, params.Before),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
CreateForm Create Form

# Creates a sign-up form from a name, its lists and its sender

The fields that the request leaves nil come from the account's Branding and
the first texts of the form's language. The form is off and not published:
publish it to put it online. With OptIn single on a paid plan, the API key
turns single opt-in on; without a paid plan the API answers 403. An account
has at most 100 forms.

Returns 400 with every problem by its path, such as a sender that is not on
a verified domain of the account. Returns 409 when the account has 100
forms. A 409 with Idempotent-Replayed: false means a request with the same
key is still running; the error carries its Retry-After. A 4xx answer is not
stored for the idempotency key, so a retry with the same key runs again.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param request CreateFormRequest - the form to create
	@param opts ...RequestOption - optional request options, including WithIdempotencyKey
	@return Form, *http.Response, error
*/
func (a *FormsAPIService) CreateForm(
	ctx context.Context,
	accountId uuid.UUID,
	request requests.CreateFormRequest,
	opts ...RequestOption,
) (*responses.Form, *http.Response, error) {
	var result responses.Form

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/forms",
		PathParams:   map[string]string{"account_id": accountId.String()},
		Body:         request,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
GetForm Get Form

# Returns a sign-up form, the link and the codes of its online version, the status of its last publish, and its numbers

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param formId Form ID
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return Form, *http.Response, error
*/
func (a *FormsAPIService) GetForm(
	ctx context.Context,
	accountId uuid.UUID,
	formId uuid.UUID,
	opts ...RequestOption,
) (*responses.Form, *http.Response, error) {
	var result responses.Form

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/forms/{form_id}",
		PathParams:   formPathParams(accountId, formId),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
UpdateForm Update Form

# Changes the fields of the draft that the request names

Each field of an object changes on its own and an array is replaced as a
whole (see UpdateFormRequest). A new Language first changes the texts that
are still the first texts of the old language into those of the new one.
Visitors see the change after the next publish. With OptIn single on a paid
plan, the API key turns single opt-in on; without a paid plan the API
answers 403. A form that has single opt-in keeps who turned it on.

Returns 400 with every problem by its path, and 409 while the form is being
changed. A 409 with Idempotent-Replayed: false means a request with the same
key is still running; the error carries its Retry-After. A 4xx answer is not
stored for the idempotency key, so a retry with the same key runs again.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param formId Form ID
	@param request UpdateFormRequest - the fields to change
	@param opts ...RequestOption - optional request options, including WithIdempotencyKey
	@return Form, *http.Response, error
*/
func (a *FormsAPIService) UpdateForm(
	ctx context.Context,
	accountId uuid.UUID,
	formId uuid.UUID,
	request requests.UpdateFormRequest,
	opts ...RequestOption,
) (*responses.Form, *http.Response, error) {
	var result responses.Form

	config := RequestConfig{
		Method:       http.MethodPut,
		PathTemplate: "/v2/accounts/{account_id}/forms/{form_id}",
		PathParams:   formPathParams(accountId, formId),
		Body:         request,
		Result:       &result,
		idempotent:   true,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
DeleteForm Delete Form

# Deletes a sign-up form

A sign-up of the form can still be confirmed after the delete. Returns 409
while a list uses the form for double opt-in, and the message names the
lists; change those lists first. It also returns 409 while the form is being
changed.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param formId Form ID
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return SuccessResponse, *http.Response, error
*/
func (a *FormsAPIService) DeleteForm(
	ctx context.Context,
	accountId uuid.UUID,
	formId uuid.UUID,
	opts ...RequestOption,
) (*common.SuccessResponse, *http.Response, error) {
	var result common.SuccessResponse

	config := RequestConfig{
		Method:       http.MethodDelete,
		PathTemplate: "/v2/accounts/{account_id}/forms/{form_id}",
		PathParams:   formPathParams(accountId, formId),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
PublishForm Publish Form

# Puts the draft online, after an automated content check when the form needs one

When the form needs no check, such as after a change of a color only, it
goes online at once. When its content failed the last check, the answer's
Publish.Status is failed at once, and no new check runs until the content
changes. Otherwise the answer's Publish.Status is publishing, and the form
goes online when it passes the check. No webhook marks the end
of the check; call GetForm to see it.

Returns 400 with every problem of the draft by its path, such as a missing
privacy link. Returns 409 for a form that an admin blocked, while the form is
being changed, and with the message "Forms need the key of the unsubscribe
links.". A 409 with Idempotent-Replayed: false means a request with the same
key is still running; the error carries its Retry-After. A 4xx answer is not
stored for the idempotency key, so a retry with the same key runs again.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param formId Form ID
	@param opts ...RequestOption - optional request options, including WithIdempotencyKey
	@return Form, *http.Response, error
*/
func (a *FormsAPIService) PublishForm(
	ctx context.Context,
	accountId uuid.UUID,
	formId uuid.UUID,
	opts ...RequestOption,
) (*responses.Form, *http.Response, error) {
	return a.formAction(ctx, accountId, formId, "publish", opts)
}

/*
TurnOnForm Turn On Form

# Makes a published form live again, with its published version

Returns 400 when the published version has problems, which the message names
by their paths; fix the draft and publish it again. Returns 409 for a form
that was never published or that an admin blocked, while the form is being
changed, and with the message "Forms need the key of the unsubscribe links.".
A 409 with Idempotent-Replayed: false means a request with the same key is
still running; the error carries its Retry-After. A 4xx answer is not stored
for the idempotency key, so a retry with the same key runs again.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param formId Form ID
	@param opts ...RequestOption - optional request options, including WithIdempotencyKey
	@return Form, *http.Response, error
*/
func (a *FormsAPIService) TurnOnForm(
	ctx context.Context,
	accountId uuid.UUID,
	formId uuid.UUID,
	opts ...RequestOption,
) (*responses.Form, *http.Response, error) {
	return a.formAction(ctx, accountId, formId, "turn-on", opts)
}

/*
TurnOffForm Turn Off Form

# Turns a form off: its page and its embed say that sign-ups are closed

Returns 409 while a list uses the form for double opt-in, and the message
names the lists; change those lists first. It also returns 409 while the
form is being changed. A 409 with Idempotent-Replayed: false means a request
with the same key is still running; the error carries its Retry-After. A 4xx
answer is not stored for the idempotency key, so a retry with the same key
runs again.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param formId Form ID
	@param opts ...RequestOption - optional request options, including WithIdempotencyKey
	@return Form, *http.Response, error
*/
func (a *FormsAPIService) TurnOffForm(
	ctx context.Context,
	accountId uuid.UUID,
	formId uuid.UUID,
	opts ...RequestOption,
) (*responses.Form, *http.Response, error) {
	return a.formAction(ctx, accountId, formId, "turn-off", opts)
}

// formAction posts the action of one form, such as "publish", which has no
// body and answers the form.
func (a *FormsAPIService) formAction(
	ctx context.Context,
	accountId uuid.UUID,
	formId uuid.UUID,
	action string,
	opts []RequestOption,
) (*responses.Form, *http.Response, error) {
	var result responses.Form

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/forms/{form_id}/" + action,
		PathParams:   formPathParams(accountId, formId),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

// formPathParams returns the path parameters of one form.
func formPathParams(accountId, formId uuid.UUID) map[string]string {
	return map[string]string{
		"account_id": accountId.String(),
		"form_id":    formId.String(),
	}
}
