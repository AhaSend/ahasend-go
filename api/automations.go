package api

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/AhaSend/ahasend-go/models/responses"
	"github.com/google/uuid"
)

// AutomationsAPIService AutomationsAPI service
type AutomationsAPIService service

/*
GetAutomations List Automations

# Returns the account's automations in newest-first order

Each automation has its published version and its draft, both without their
Definition; GetAutomation returns the definitions.

Query Parameters:
- `limit`: Maximum number of automations to return (1-100, default: 100)
- `after`: Cursor for the next page; cannot be combined with `before`
- `before`: Cursor for the previous page; cannot be combined with `after`

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param params GetAutomationsParams - query parameters
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return PaginatedAutomationsResponse, *http.Response, error
*/
func (a *AutomationsAPIService) GetAutomations(
	ctx context.Context,
	accountId uuid.UUID,
	params requests.GetAutomationsParams,
	opts ...RequestOption,
) (*responses.PaginatedAutomationsResponse, *http.Response, error) {
	var result responses.PaginatedAutomationsResponse

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/automations",
		PathParams:   map[string]string{"account_id": accountId.String()},
		QueryParams:  cursorPageQuery(params.Limit, 100, params.After, params.Before),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
CreateAutomation Create Automation

# Creates an automation in the state draft, with its first draft when the request has a definition

PublishAutomation makes it active. A draft can be unfinished: a definition
with no fault of structure is saved, and the answer's Problems names what
the draft lacks or holds that a publish refuses. A definition with a fault
of structure is a 400.

Returns 409 when the account already has 100 automations, when the
automation could not be written now ("The automation is being changed. Try
again in a moment."), which changes nothing, or while a request with the
same idempotency key is still running. That last case has
Idempotent-Replayed: false, and the error carries its Retry-After. Unlike
most operations, a 4xx answer is not stored for the idempotency key, so a
retry with the same key runs again.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param request CreateAutomationRequest - the automation to create
	@param opts ...RequestOption - optional request options, including WithIdempotencyKey
	@return Automation, *http.Response, error
*/
func (a *AutomationsAPIService) CreateAutomation(
	ctx context.Context,
	accountId uuid.UUID,
	request requests.CreateAutomationRequest,
	opts ...RequestOption,
) (*responses.Automation, *http.Response, error) {
	var result responses.Automation

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/automations",
		PathParams:   map[string]string{"account_id": accountId.String()},
		Body:         request,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
PreviewAutomation Preview Automation

# Counts, per trigger of a definition, the account's stored events of a window that the trigger matches, and the runs that the entry rule would have started from them

Nothing is saved. The preview reads only the definition's triggers and its
entry rule, so its steps, its Start and its exit rules can be unfinished.
The window is at most 30 days, and ends now by default. Counts that are not
read within 15 seconds are nil. It needs the contacts:read scope as well as
automations:read.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param request PreviewAutomationRequest - the definition and the window
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return AutomationPreview, *http.Response, error
*/
func (a *AutomationsAPIService) PreviewAutomation(
	ctx context.Context,
	accountId uuid.UUID,
	request requests.PreviewAutomationRequest,
	opts ...RequestOption,
) (*responses.AutomationPreview, *http.Response, error) {
	var result responses.AutomationPreview

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/automations/preview",
		PathParams:   map[string]string{"account_id": accountId.String()},
		Body:         request,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
SimulateAutomation Simulate Automation

# Runs a definition for one contact of the account without acting

It stores no run, sends no email and changes no contact or list, and the
clock jumps over each wait. The definition is not saved, and a definition
with any problem is refused. Conditions read the contact as it is now. It
needs the contacts:read scope as well as automations:read.

It answers 503 when the contact's events are not read within 15 seconds,
which the client retries as any 5xx.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param request SimulateAutomationRequest - the definition, the contact and the event
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return AutomationSimulation, *http.Response, error
*/
func (a *AutomationsAPIService) SimulateAutomation(
	ctx context.Context,
	accountId uuid.UUID,
	request requests.SimulateAutomationRequest,
	opts ...RequestOption,
) (*responses.AutomationSimulation, *http.Response, error) {
	var result responses.AutomationSimulation

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/automations/simulate",
		PathParams:   map[string]string{"account_id": accountId.String()},
		Body:         request,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
GetAutomation Get Automation

# Returns one automation with its published version, its draft and the draft's problems

The problems are checked against the account's lists, campaigns and contact
fields as they are now.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return Automation, *http.Response, error
*/
func (a *AutomationsAPIService) GetAutomation(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	opts ...RequestOption,
) (*responses.Automation, *http.Response, error) {
	var result responses.Automation

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}",
		PathParams:   automationPathParams(accountId, automationId),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
UpdateAutomation Update Automation

# Changes the fields that the request names and keeps the others

A definition replaces the draft, or makes one when the automation has none,
so an update of only the name, the type or the time zone writes no draft.
The published version does not change; PublishAutomation publishes the
draft. A draft that waits for the content checks of a publish is a draft
again. Each update raises the automation's Revision by one. A definition
with no fault of structure is saved, and the answer's Problems names the
draft's problems.

With WithIfMatchRevision, a revision that is not the automation's current
one is refused with 412 (ErrorTypePreconditionFailed), and nothing changes.
Returns 409 when the automation could not be written now, which changes
nothing; retry the request.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param request UpdateAutomationRequest - the fields to change
	@param opts ...RequestOption - optional request options, including WithIfMatchRevision
	@return Automation, *http.Response, error
*/
func (a *AutomationsAPIService) UpdateAutomation(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	request requests.UpdateAutomationRequest,
	opts ...RequestOption,
) (*responses.Automation, *http.Response, error) {
	var result responses.Automation

	config := RequestConfig{
		Method:       http.MethodPut,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}",
		PathParams:   automationPathParams(accountId, automationId),
		Body:         request,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
DeleteAutomation Delete Automation

# Deletes an automation that has no live runs

Returns 409 while the automation has live runs, test runs included: cancel
its runs, or wait for them to end, first. It also returns 409 when the
automation could not be written now, which changes nothing. A publish whose
content checks still run ends with it. A second delete returns 404.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return SuccessResponse, *http.Response, error
*/
func (a *AutomationsAPIService) DeleteAutomation(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	opts ...RequestOption,
) (*common.SuccessResponse, *http.Response, error) {
	var result common.SuccessResponse

	config := RequestConfig{
		Method:       http.MethodDelete,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}",
		PathParams:   automationPathParams(accountId, automationId),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
PublishAutomation Publish Automation

# Publishes the draft: new runs start on it, and the version it replaces is retired, with its live runs finishing on it

The first publish makes a draft automation active; a later publish changes
the version and not the state. A draft with any of the problems that
GetAutomation names is refused with 400.

It answers 200 when the draft is published. A marketing automation with an
email step answers 202 instead: the draft is validating and waits for the
content checks of its emails, while the published version stays in use. When
an email does not pass, the draft is a draft again, and its CheckNote says
which step it is and what to do. A publish leaves the automation's Revision.

With WithIfMatchRevision, a revision that is not the automation's current
one is refused with 412 (ErrorTypePreconditionFailed), and nothing changes.
Returns 409 when the automation has no draft, and when it could not be
written now, which changes nothing.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param opts ...RequestOption - optional request options, including WithIfMatchRevision
	@return Automation, *http.Response, error
*/
func (a *AutomationsAPIService) PublishAutomation(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	opts ...RequestOption,
) (*responses.Automation, *http.Response, error) {
	var result responses.Automation

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}/publish",
		PathParams:   automationPathParams(accountId, automationId),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
PauseAutomation Pause Automation

# Makes an active or stopped automation paused

No run starts, and each live run holds in its step until a resume. An event
while the automation is paused starts no run, also after the resume. Returns
409 for an automation in another state, and when the automation could not be
written now, which changes nothing.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return Automation, *http.Response, error
*/
func (a *AutomationsAPIService) PauseAutomation(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	opts ...RequestOption,
) (*responses.Automation, *http.Response, error) {
	var result responses.Automation

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}/pause",
		PathParams:   automationPathParams(accountId, automationId),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
ResumeAutomation Resume Automation

# Makes a paused or stopped automation active from now on

The runs that the pause held go on, spread over time. An event from before
the resume starts no run. Returns 409 for an automation in another state,
and when the automation could not be written now, which changes nothing.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return Automation, *http.Response, error
*/
func (a *AutomationsAPIService) ResumeAutomation(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	opts ...RequestOption,
) (*responses.Automation, *http.Response, error) {
	var result responses.Automation

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}/resume",
		PathParams:   automationPathParams(accountId, automationId),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
StopAutomation Stop Automation

# Makes an active or paused automation stopped

No run starts, and the live runs, also the ones that a pause held, go on to
their end. Returns 409 for an automation in another state, and when the
automation could not be written now, which changes nothing.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return Automation, *http.Response, error
*/
func (a *AutomationsAPIService) StopAutomation(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	opts ...RequestOption,
) (*responses.Automation, *http.Response, error) {
	var result responses.Automation

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}/stop",
		PathParams:   automationPathParams(accountId, automationId),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
CancelAutomationRuns Cancel Automation Runs

# Ends every live run of the automation as cancelled, test runs included

It answers 202, and the runs end shortly after. The state of the automation
does not change. Returns 409 when the automation could not be written now,
which changes nothing.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return SuccessResponse, *http.Response, error
*/
func (a *AutomationsAPIService) CancelAutomationRuns(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	opts ...RequestOption,
) (*common.SuccessResponse, *http.Response, error) {
	var result common.SuccessResponse

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}/cancel-runs",
		PathParams:   automationPathParams(accountId, automationId),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
GetAutomationVersions List Automation Versions

# Returns the automation's versions, the newest first

The versions are its draft, its published version and the versions that a
publish retired. The copies of a draft that test runs use are left out.

Query Parameters:
- `limit`: Maximum number of versions to return (1-20, default: 20)
- `after`: Cursor for the next page; cannot be combined with `before`
- `before`: Cursor for the previous page; cannot be combined with `after`

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param params GetAutomationVersionsParams - query parameters
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return PaginatedAutomationVersionsResponse, *http.Response, error
*/
func (a *AutomationsAPIService) GetAutomationVersions(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	params requests.GetAutomationVersionsParams,
	opts ...RequestOption,
) (*responses.PaginatedAutomationVersionsResponse, *http.Response, error) {
	var result responses.PaginatedAutomationVersionsResponse

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}/versions",
		PathParams:   automationPathParams(accountId, automationId),
		QueryParams:  cursorPageQuery(params.Limit, 20, params.After, params.Before),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
GetAutomationStatistics Get Automation Statistics

# Returns the numbers of each step of the automation, of all its runs that are not test runs

The numbers are the step's visits by exit, outcome and cause, the runs in
the step now, the runs that entered it, and for a send_email step the email
counts of its emails. With FromTime or ToTime, each number but the runs in
the step now counts what happened in that window.

Any count, Exits and Messages is nil when it is not read within 15 seconds,
and Messages is also nil for a step that is not send_email, so check each for
nil on every step.

Query Parameters:
- `from_time`: The start of the window, included, in RFC3339
- `to_time`: The end of the window, included, in RFC3339

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param params GetAutomationStatisticsParams - query parameters
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return AutomationStatistics, *http.Response, error
*/
func (a *AutomationsAPIService) GetAutomationStatistics(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	params requests.GetAutomationStatisticsParams,
	opts ...RequestOption,
) (*responses.AutomationStatistics, *http.Response, error) {
	var result responses.AutomationStatistics

	queryParams := url.Values{}
	if params.FromTime != nil {
		queryParams.Set("from_time", params.FromTime.Format(time.RFC3339))
	}
	if params.ToTime != nil {
		queryParams.Set("to_time", params.ToTime.Format(time.RFC3339))
	}

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}/statistics",
		PathParams:   automationPathParams(accountId, automationId),
		QueryParams:  queryParams,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
TestAutomation Test Automation

# Starts a test run of the draft or the published version for one contact of the account

A test run acts for real on its contact, also when the automation is not
active. It has a clock of its own that only SkipAutomationRunWait moves, so
no delay and no time-out of a test run ends by itself; SendAutomationRunEvent
gives a run that waits for an event that event. A test of the draft runs on
a copy of it, so a later UpdateAutomation does not change the run. Sandbox
makes each email of the run a sandbox message, which is not delivered. The
answer holds the data of the trigger, so it needs the contacts:read scope as
well as automations:write.

Returns 409 when the version to test is missing, when the run could not
start for the contact, or while a request with the same idempotency key is
still running. That last case has Idempotent-Replayed: false, and the error
carries its Retry-After. Unlike most operations, a 4xx answer is not stored
for the idempotency key, so a retry with the same key runs again.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param request TestAutomationRequest - the version, the contact and the event
	@param opts ...RequestOption - optional request options, including WithIdempotencyKey
	@return AutomationRun, *http.Response, error
*/
func (a *AutomationsAPIService) TestAutomation(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	request requests.TestAutomationRequest,
	opts ...RequestOption,
) (*responses.AutomationRun, *http.Response, error) {
	var result responses.AutomationRun

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}/test",
		PathParams:   automationPathParams(accountId, automationId),
		Body:         request,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
GetAutomationRuns List Automation Runs

# Returns the automation's runs, test runs included, the newest first

A run is kept 30 days after it ends. Runs hold the data of their triggers,
so it needs the contacts:read scope as well as automations:read.

Query Parameters:
- `status`: Only the runs in this status
- `limit`: Maximum number of runs to return (1-100, default: 100)
- `after`: Cursor for the next page; cannot be combined with `before`
- `before`: Cursor for the previous page; cannot be combined with `after`

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param params GetAutomationRunsParams - query parameters
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return PaginatedAutomationRunsResponse, *http.Response, error
*/
func (a *AutomationsAPIService) GetAutomationRuns(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	params requests.GetAutomationRunsParams,
	opts ...RequestOption,
) (*responses.PaginatedAutomationRunsResponse, *http.Response, error) {
	var result responses.PaginatedAutomationRunsResponse

	queryParams := cursorPageQuery(params.Limit, 100, params.After, params.Before)
	if params.Status != nil {
		queryParams.Set("status", *params.Status)
	}

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}/runs",
		PathParams:   automationPathParams(accountId, automationId),
		QueryParams:  queryParams,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
GetAutomationRun Get Automation Run

# Returns one run of the automation with its step visits

A run holds the data of its trigger, so it needs the contacts:read scope as
well as automations:read.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param runId Run ID
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return AutomationRunDetail, *http.Response, error
*/
func (a *AutomationsAPIService) GetAutomationRun(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	runId uuid.UUID,
	opts ...RequestOption,
) (*responses.AutomationRunDetail, *http.Response, error) {
	var result responses.AutomationRunDetail

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}/runs/{run_id}",
		PathParams:   automationRunPathParams(accountId, automationId, runId),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
CancelAutomationRun Cancel Automation Run

# Ends one live run of the automation as cancelled

Returns 409 when the run has ended.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param runId Run ID
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return SuccessResponse, *http.Response, error
*/
func (a *AutomationsAPIService) CancelAutomationRun(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	runId uuid.UUID,
	opts ...RequestOption,
) (*common.SuccessResponse, *http.Response, error) {
	var result common.SuccessResponse

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}/runs/{run_id}/cancel",
		PathParams:   automationRunPathParams(accountId, automationId, runId),
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
SkipAutomationRunWait Skip Automation Run Wait

# Moves the clock of a test run that waits on its clock to the end of that wait, and the run goes on

A delay step leaves, and a wait_for_event step leaves by timeout. The request
names the step that the run waits in, so a request that is sent again after
the run moved on changes nothing. Returns 409 when the run is not an active
test run at that step that waits on its clock.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param runId Run ID
	@param request AutomationRunSkipWaitRequest - the step that the run waits in
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return SuccessResponse, *http.Response, error
*/
func (a *AutomationsAPIService) SkipAutomationRunWait(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	runId uuid.UUID,
	request requests.AutomationRunSkipWaitRequest,
	opts ...RequestOption,
) (*common.SuccessResponse, *http.Response, error) {
	var result common.SuccessResponse

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}/runs/{run_id}/skip-wait",
		PathParams:   automationRunPathParams(accountId, automationId, runId),
		Body:         request,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
SendAutomationRunEvent Send Automation Run Event

# Gives a test run at a wait_for_event step that has not received its event that event, and the run goes on by received

The event is for this run alone: it is not stored and starts, wakes or ends
no other run. The request names the step that the run waits in, so a request
that is sent again after the run moved on changes nothing. Returns 409 when
the run is not an active test run at that step, when the step is not a
wait_for_event step, or when the step has received its event already.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param automationId Automation ID
	@param runId Run ID
	@param request AutomationRunEventRequest - the step that the run waits in, and the event's data
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return SuccessResponse, *http.Response, error
*/
func (a *AutomationsAPIService) SendAutomationRunEvent(
	ctx context.Context,
	accountId uuid.UUID,
	automationId uuid.UUID,
	runId uuid.UUID,
	request requests.AutomationRunEventRequest,
	opts ...RequestOption,
) (*common.SuccessResponse, *http.Response, error) {
	var result common.SuccessResponse

	config := RequestConfig{
		Method:       http.MethodPost,
		PathTemplate: "/v2/accounts/{account_id}/automations/{automation_id}/runs/{run_id}/event",
		PathParams:   automationRunPathParams(accountId, automationId, runId),
		Body:         request,
		Result:       &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

/*
GetContactAutomationRuns List a Contact's Automation Runs

# Returns the runs of one contact in every automation that is not deleted, test runs included, the newest first

A run is kept 30 days after it ends. It reads a contact, so it needs the
contacts:read scope as well as automations:read. Pass the raw email; the SDK
encodes it once in the path.

Query Parameters:
- `limit`: Maximum number of runs to return (1-100, default: 100)
- `after`: Cursor for the next page; cannot be combined with `before`
- `before`: Cursor for the previous page; cannot be combined with `after`

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param accountId Account ID
	@param idOrEmail Contact UUID or raw email address
	@param params GetContactAutomationRunsParams - query parameters
	@param opts ...RequestOption - optional request options (timeout, retry, headers, etc.)
	@return PaginatedAutomationRunsResponse, *http.Response, error
*/
func (a *AutomationsAPIService) GetContactAutomationRuns(
	ctx context.Context,
	accountId uuid.UUID,
	idOrEmail string,
	params requests.GetContactAutomationRunsParams,
	opts ...RequestOption,
) (*responses.PaginatedAutomationRunsResponse, *http.Response, error) {
	var result responses.PaginatedAutomationRunsResponse

	config := RequestConfig{
		Method:       http.MethodGet,
		PathTemplate: "/v2/accounts/{account_id}/contacts/{id_or_email}/automation-runs",
		PathParams: map[string]string{
			"account_id":  accountId.String(),
			"id_or_email": idOrEmail,
		},
		QueryParams: cursorPageQuery(params.Limit, 100, params.After, params.Before),
		Result:      &result,
	}
	applyRequestOptions(&config, opts)

	resp, err := a.client.Execute(ctx, config)
	return &result, resp, err
}

// automationPathParams returns the path parameters of one automation.
func automationPathParams(accountId, automationId uuid.UUID) map[string]string {
	return map[string]string{
		"account_id":    accountId.String(),
		"automation_id": automationId.String(),
	}
}

// automationRunPathParams returns the path parameters of one run of an
// automation.
func automationRunPathParams(accountId, automationId, runId uuid.UUID) map[string]string {
	return map[string]string{
		"account_id":    accountId.String(),
		"automation_id": automationId.String(),
		"run_id":        runId.String(),
	}
}
