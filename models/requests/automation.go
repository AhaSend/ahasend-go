package requests

import (
	"time"

	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/google/uuid"
)

// GetAutomationsParams represents the pagination cursors accepted by the
// automations endpoint. After and Before cannot be combined.
type GetAutomationsParams struct {
	Limit  *int32
	After  *string
	Before *string
}

// CreateAutomationRequest represents a request to create an automation. The
// automation starts in the draft state.
type CreateAutomationRequest struct {
	// Name is the automation name. Names are not unique within an account.
	Name string `json:"name"`
	// Type is common.AutomationTypeMarketing or
	// common.AutomationTypeTransactional.
	Type string `json:"type"`
	// Timezone is the IANA time zone, such as "Europe/Berlin", that the
	// relative times and days of the definition's conditions are read in. Nil
	// stores "UTC".
	Timezone *string `json:"timezone,omitempty"`
	// Definition is the first draft. Without it, the automation has no draft
	// until an update gives it one.
	Definition *common.AutomationDefinition `json:"definition,omitempty"`
}

// UpdateAutomationRequest represents a partial update to an automation. A nil
// field is omitted and keeps its value. Each update raises the automation's
// revision by one.
type UpdateAutomationRequest struct {
	// Name is the automation name.
	Name *string `json:"name,omitempty"`
	// Type is the automation's type. It cannot change after the first
	// publish.
	Type *string `json:"type,omitempty"`
	// Timezone is the IANA time zone that the relative times and days of the
	// definition's conditions are read in. A change needs no publish: it
	// applies at once, also to the steps that live runs still have to do.
	Timezone *string `json:"timezone,omitempty"`
	// Definition replaces the draft, or makes one when the automation has
	// none. A draft that waits for the content checks of a publish is a draft
	// again, and the checks of that publish count for nothing.
	Definition *common.AutomationDefinition `json:"definition,omitempty"`
}

// PreviewAutomationRequest represents a definition to preview, and the window
// of received times that the preview reads. Nothing is saved.
type PreviewAutomationRequest struct {
	// Type is the type of the automation that the definition is for.
	Type string `json:"type"`
	// Timezone is the IANA time zone that the relative times and days of the
	// definition's conditions are read in. Nil reads them in "UTC".
	Timezone *string `json:"timezone,omitempty"`
	// Definition is the definition to preview. The preview reads only its
	// triggers and its entry rule.
	Definition common.AutomationDefinition `json:"definition"`
	// FromTime is the start of the window, included. Nil starts it 30 days
	// before ToTime.
	FromTime *time.Time `json:"from_time,omitempty"`
	// ToTime is the end of the window, included. Nil, or a time after now,
	// ends it now.
	ToTime *time.Time `json:"to_time,omitempty"`
}

// SimulateAutomationRequest represents a definition to simulate for one
// contact of the account, without acting. Name the contact with exactly one
// of ContactID, Email and ExternalID, and the event either with EventID or
// with TriggerPosition and Data.
type SimulateAutomationRequest struct {
	// Type is the type of the automation that the definition is for.
	Type string `json:"type"`
	// Timezone is the IANA time zone that the relative times and days of the
	// definition's conditions are read in. Nil reads them in "UTC".
	Timezone *string `json:"timezone,omitempty"`
	// Definition is the definition to simulate.
	Definition common.AutomationDefinition `json:"definition"`
	// ContactID is the contact's ID.
	ContactID *uuid.UUID `json:"contact_id,omitempty"`
	// Email is the contact's email address.
	Email *string `json:"email,omitempty"`
	// ExternalID is your own ID of the contact.
	ExternalID *string `json:"external_id,omitempty"`
	// EventID is the ID of a stored event of the contact that starts the run.
	EventID *uuid.UUID `json:"event_id,omitempty"`
	// TriggerPosition is, without EventID, the position of the trigger in
	// the definition's triggers, from 0, that starts the run. Nil takes the
	// first trigger.
	TriggerPosition *int `json:"trigger_position,omitempty"`
	// Data is, without EventID, the event's data for an event trigger. It is
	// converted to the types of the event's name as a sent event is. The
	// trigger's filter does not apply.
	Data map[string]any `json:"data,omitempty"`
}

// TestAutomationRequest represents a test run for one contact of the
// account. Name the contact with exactly one of ContactID, Email and
// ExternalID. A test run acts for real on its contact, with its own clock.
type TestAutomationRequest struct {
	// Version is common.AutomationVersionDraft or
	// common.AutomationVersionPublished. A test of the draft runs on a copy
	// of it, so a later update does not change the run.
	Version string `json:"version"`
	// ContactID is the contact's ID.
	ContactID *uuid.UUID `json:"contact_id,omitempty"`
	// Email is the contact's email address.
	Email *string `json:"email,omitempty"`
	// ExternalID is your own ID of the contact.
	ExternalID *string `json:"external_id,omitempty"`
	// TriggerPosition is the position of the trigger in the version's
	// triggers, from 0, that starts the run. Nil takes the first trigger.
	TriggerPosition *int `json:"trigger_position,omitempty"`
	// Data is the event's data for an event trigger. It is converted to the
	// types of the event's name as a sent event is. The trigger's filter
	// does not apply to a test run.
	Data map[string]any `json:"data,omitempty"`
	// Sandbox makes each email of the run a sandbox message, which is not
	// delivered. Nil is false.
	Sandbox *bool `json:"sandbox,omitempty"`
}

// AutomationRunSkipWaitRequest represents the step that a test run waits in.
type AutomationRunSkipWaitRequest struct {
	// StepID is the ID of the step that the test run is at.
	StepID string `json:"step_id"`
}

// AutomationRunEventRequest represents the step that a test run waits in, and
// the data of the event that its wait_for_event step waits for.
type AutomationRunEventRequest struct {
	// StepID is the ID of the step that the test run is at.
	StepID string `json:"step_id"`
	// Data is the event's data. It is converted to the types of the event's
	// name as a sent event is, and must pass the step's filter.
	Data map[string]any `json:"data,omitempty"`
}

// GetAutomationVersionsParams represents the pagination cursors accepted by
// the automation versions endpoint. After and Before cannot be combined.
type GetAutomationVersionsParams struct {
	Limit  *int32
	After  *string
	Before *string
}

// GetAutomationStatisticsParams represents the window accepted by the
// automation statistics endpoint. Without FromTime the window has no start,
// and without ToTime it has no end.
type GetAutomationStatisticsParams struct {
	// FromTime is the start of the window, included.
	FromTime *time.Time
	// ToTime is the end of the window, included, after FromTime.
	ToTime *time.Time
}

// GetAutomationRunsParams represents the filter and pagination cursors
// accepted by the automation runs endpoint. After and Before cannot be
// combined.
type GetAutomationRunsParams struct {
	// Status is one of the common.AutomationRunStatus constants.
	Status *string
	Limit  *int32
	After  *string
	Before *string
}

// GetContactAutomationRunsParams represents the pagination cursors accepted
// by the contact's automation runs endpoint. After and Before cannot be
// combined.
type GetContactAutomationRunsParams struct {
	Limit  *int32
	After  *string
	Before *string
}
