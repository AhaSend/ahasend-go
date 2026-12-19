package responses

import (
	"time"

	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/google/uuid"
)

// Automation represents a series of steps that runs for one contact at a
// time, with its published version and its draft. A field documented as nil
// is sent as null.
type Automation struct {
	Object    string    `json:"object"`
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt is when the automation was last changed.
	UpdatedAt time.Time `json:"updated_at"`
	// Name is the automation name. Names are not unique within an account.
	Name string `json:"name"`
	// Type is one of the common.AutomationType constants.
	Type string `json:"type"`
	// State is one of the common.AutomationState constants.
	State string `json:"state"`
	// Timezone is the IANA time zone that the relative times and days of the
	// definition's conditions are read in.
	Timezone string `json:"timezone"`
	// Revision is 1 for a new automation, and each update raises it by one.
	// Pass it to api.WithIfMatchRevision on an update or a publish, so that
	// a request made from an older revision is refused and does not
	// overwrite a save that it has not seen.
	Revision int64 `json:"revision"`
	// ActiveSince is when the automation last became active. A trigger from
	// before this time starts no run. It is nil until the first publish.
	ActiveSince *time.Time `json:"active_since"`
	// Published is the version that new runs start on, nil until the first
	// publish.
	Published *AutomationVersion `json:"published"`
	// Draft is the draft that an update writes and a publish publishes, nil
	// when the automation has none, as after a publish.
	Draft *AutomationVersion `json:"draft"`
	// Problems are the draft's problems: what it lacks, and what it holds
	// that a publish refuses, each with its path. It lists the first that
	// the checks find, and ProblemsTotal counts them all. A publish and a
	// test refuse a draft with any problem. Create, update and get give
	// them, an empty slice for a draft with none and for no draft; every
	// other answer gives nil.
	Problems []AutomationProblem `json:"problems"`
	// ProblemsTotal counts all the draft's problems, which can be more than
	// Problems lists. It is nil when Problems is nil.
	ProblemsTotal *int `json:"problems_total"`
}

// AutomationProblem represents one problem of a draft.
type AutomationProblem struct {
	// Path is where the problem is in the definition, such as
	// "steps[2].config.template_id".
	Path string `json:"path"`
	// Message says what is wrong there.
	Message string `json:"message"`
}

// AutomationVersion represents a version of an automation's definition.
type AutomationVersion struct {
	Object string    `json:"object"`
	ID     uuid.UUID `json:"id"`
	// Number is the version's number. A later version has a higher number.
	Number int `json:"number"`
	// Status is one of the common.AutomationVersion constants.
	Status string `json:"status"`
	// Definition is the version's definition. It is nil in a list of
	// automations, and set by every other operation that returns a version.
	Definition *common.AutomationDefinition `json:"definition,omitempty"`
	// CheckNote names the email step that did not pass the automated content
	// check of a publish, and what to do. It is nil on every other version.
	CheckNote *string   `json:"check_note"`
	CreatedAt time.Time `json:"created_at"`
	// PublishedAt is when the version was published, nil for a draft.
	PublishedAt *time.Time `json:"published_at"`
}

// PaginatedAutomationsResponse represents a page of automations.
type PaginatedAutomationsResponse struct {
	Object     string            `json:"object"`
	Data       []Automation      `json:"data"`
	Pagination ContactPagination `json:"pagination"`
}

// PaginatedAutomationVersionsResponse represents a page of automation
// versions, the newest first.
type PaginatedAutomationVersionsResponse struct {
	Object     string              `json:"object"`
	Data       []AutomationVersion `json:"data"`
	Pagination ContactPagination   `json:"pagination"`
}

// AutomationRun represents a run of an automation for one contact. A field
// documented as nil is sent as null.
type AutomationRun struct {
	Object string `json:"object"`
	// ID identifies the run. Runs sort by it, the newest first.
	ID           uuid.UUID `json:"id"`
	AutomationID uuid.UUID `json:"automation_id"`
	// VersionID is the version that the run runs on. A test run of the draft
	// runs on a copy of the draft, which the list of versions leaves out.
	VersionID uuid.UUID `json:"version_id"`
	ContactID uuid.UUID `json:"contact_id"`
	// Status is one of the common.AutomationRunStatus constants.
	Status string `json:"status"`
	// Reason says why the run ended, nil for a live run and for a completed
	// one.
	Reason *string `json:"reason"`
	// StepID is the step that the run is in, or that it ended in.
	StepID string `json:"step_id"`
	// Test is whether a test started the run. A test run acts for real on
	// its contact, and counts in no entry rule and no usage.
	Test bool `json:"test"`
	// Sandbox is whether the emails of a test run go to the sandbox. It is
	// false for every other run.
	Sandbox   bool      `json:"sandbox"`
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt is when the run last changed.
	UpdatedAt time.Time `json:"updated_at"`
	// EnteredStepAt is when the run reached its step.
	EnteredStepAt time.Time `json:"entered_step_at"`
	// WakeAt is when the run is next due; a paused run is due only after a
	// resume. It is nil when the run has ended, and while a test run waits on
	// its clock.
	WakeAt *time.Time `json:"wake_at"`
	// ClockAt is the time on a test run's clock. It starts at the time of the
	// start and moves only with a skip of the wait. A step that acts outside
	// AhaSend, such as an email, reads the real time; every other step reads
	// this clock. It is nil for a run that is not a test run.
	ClockAt *time.Time `json:"clock_at"`
	// ClockWakeAt is the time on a test run's clock at which its wait ends.
	// A test run that has it goes on only after a skip of the wait, or an
	// event that its wait_for_event step waits for. It is nil when the run
	// does not wait on its clock, and for a run that is not a test run.
	ClockWakeAt *time.Time `json:"clock_wake_at"`
	// EndedAt is when the run ended, nil while it is live.
	EndedAt *time.Time `json:"ended_at"`
	// Trigger is what started the run.
	Trigger AutomationRunTrigger `json:"trigger"`
}

// AutomationRunTrigger represents what started a run. Its fields are the
// trigger of the run data, which conditions and email variables read.
type AutomationRunTrigger struct {
	// Type is the common.AutomationTriggerType constant of the definition's
	// trigger that started the run.
	Type string `json:"type"`
	// Event is a custom event's name for an event trigger; the contact
	// event, such as "contact.subscribed", for a list or contact trigger; and
	// "segment.entered" or "segment.exited" for a segment trigger.
	Event string `json:"event"`
	// EventID is the stored event's ID, nil for a segment trigger and for a
	// test run.
	EventID *uuid.UUID `json:"event_id"`
	// OccurredAt is when the event happened.
	OccurredAt time.Time `json:"occurred_at"`
	// Data is the event's data, with its numbers written out in full. A list
	// or contact trigger has the data of the contact event's webhook, and a
	// segment trigger {"segment_id": "…"}.
	Data map[string]any `json:"data"`
}

// AutomationRunDetail represents a run with its step visits.
type AutomationRunDetail struct {
	AutomationRun
	// Visits are the steps that the run left or ended in, in the order of
	// Seq.
	Visits []AutomationStepVisit `json:"visits"`
}

// AutomationStepVisit represents a run's visit of one step, written when the
// run left the step or ended in it.
type AutomationStepVisit struct {
	StepID string `json:"step_id"`
	// StepType is the step's type, such as "send_email".
	StepType string `json:"step_type"`
	// Seq is the run's step counter at the visit. It grows by one each time
	// the run leaves a step.
	Seq int `json:"seq"`
	// EnteredAt is when the run reached the step.
	EnteredAt time.Time `json:"entered_at"`
	// LeftAt is when the run left the step, or ended in it.
	LeftAt time.Time `json:"left_at"`
	// ClockAt is the time on a test run's clock when the run left the step,
	// or ended in it, nil for a run that is not a test run.
	ClockAt *time.Time `json:"clock_at"`
	// Exit is the exit that the run left by, such as "default" or "timeout",
	// nil when the run ended in the step.
	Exit *string `json:"exit"`
	// Outcome is one of the common.AutomationOutcome constants.
	Outcome string `json:"outcome"`
	// Cause is why the run ended, one of the common.AutomationCause
	// constants, for the outcome common.AutomationOutcomeExited. It is nil for
	// every other outcome, and for the visits from before AhaSend recorded
	// causes.
	Cause *string `json:"cause"`
	// Event is the event name of the cause common.AutomationCauseExitRule,
	// such as "order.cancelled" or "segment.exited", nil for every other
	// cause.
	Event *string `json:"event"`
	// Detail is what the step reports of the visit, such as why an email was
	// not sent, nil when it reports nothing.
	Detail map[string]any `json:"detail"`
	// MessageID is the ID of the message that an email step sent, nil for
	// every other visit.
	MessageID *uuid.UUID `json:"message_id"`
}

// PaginatedAutomationRunsResponse represents a page of automation runs.
type PaginatedAutomationRunsResponse struct {
	Object     string            `json:"object"`
	Data       []AutomationRun   `json:"data"`
	Pagination ContactPagination `json:"pagination"`
}

// AutomationPreview represents the counts of a definition's triggers over a
// window of received times.
type AutomationPreview struct {
	Object string `json:"object"`
	// FromTime is the start of the window that the preview read, included.
	FromTime time.Time `json:"from_time"`
	// ToTime is the end of the window that the preview read, included.
	ToTime time.Time `json:"to_time"`
	// Triggers holds the counts of each trigger, in the order of the
	// definition's triggers.
	Triggers []AutomationTriggerPreview `json:"triggers"`
}

// AutomationTriggerPreview represents the counts of one trigger of a preview.
type AutomationTriggerPreview struct {
	// Position is the position of the trigger in the definition's triggers,
	// from 0.
	Position int `json:"position"`
	// Events counts the stored events of the window that the trigger matches
	// first, nil when the events were not read within 15 seconds.
	Events *int `json:"events"`
	// Runs counts the runs that those events would have started under the
	// entry rule, nil when the events were not read within 15 seconds.
	Runs *int `json:"runs"`
}

// AutomationSimulation represents what a simulated run did.
type AutomationSimulation struct {
	Object string `json:"object"`
	// Status is how the run ended, as for a run, or
	// common.AutomationRunStatusActive for a run whose step failed for now,
	// which a live run would try again.
	Status string `json:"status"`
	// Reason says why the run ended, or why its step failed for now, nil for
	// a completed run.
	Reason *string `json:"reason"`
	// Steps are the steps that the run left or ended in, in order.
	Steps []AutomationSimulatedStep `json:"steps"`
	// Data is the run data at the end, which conditions and email variables
	// read.
	Data map[string]any `json:"data"`
}

// AutomationSimulatedStep represents a simulated run's visit of one step.
type AutomationSimulatedStep struct {
	StepID string `json:"step_id"`
	// StepType is the step's type, such as "send_email".
	StepType string `json:"step_type"`
	// EnteredAt is when the run reached the step.
	EnteredAt time.Time `json:"entered_at"`
	// LeftAt is when the run left the step, or ended in it.
	LeftAt time.Time `json:"left_at"`
	// Exit is the exit that the run left by, nil when the run ended in the
	// step.
	Exit *string `json:"exit"`
	// Outcome is one of the common.AutomationOutcome constants.
	Outcome string `json:"outcome"`
	// Cause is why the run would end, one of the common.AutomationCause
	// constants, for the outcome common.AutomationOutcomeExited, nil for every
	// other outcome.
	Cause *string `json:"cause"`
	// Event is the event name of the cause common.AutomationCauseExitRule,
	// such as "order.cancelled" or "segment.exited", nil for every other
	// cause.
	Event *string `json:"event"`
	// Detail is what the step would have done, such as the email that it
	// would have sent, nil when it reports nothing.
	Detail map[string]any `json:"detail"`
}

// AutomationStatistics represents the numbers of each step of an automation,
// of its runs that are not test runs.
type AutomationStatistics struct {
	Object       string    `json:"object"`
	AutomationID uuid.UUID `json:"automation_id"`
	// Steps holds the steps of the published version in its order, then by
	// ID the steps that only runs, visits and email counts of other versions
	// name.
	Steps []AutomationStepStatistics `json:"steps"`
}

// AutomationStepStatistics represents the numbers of one step. A number that
// was not read within 15 seconds is nil, so check each for nil on every
// step.
type AutomationStepStatistics struct {
	StepID string `json:"step_id"`
	// StepType is the step's type, such as "send_email", nil for a step that
	// only runs name, which the published version does not have.
	StepType *string `json:"step_type"`
	// Entered counts the runs that entered the step: without a window, the
	// visits and InStep; with one, the visits and the runs in the step now
	// that entered it in the window.
	Entered *int `json:"entered"`
	// InStep counts the live runs in the step now, active or paused, which no
	// window bounds.
	InStep *int `json:"in_step"`
	// Exits counts the visits of the step by exit, outcome and cause; with a
	// window, those that left the step in it. It is nil when not read in
	// time.
	Exits []AutomationExitCount `json:"exits"`
	// Messages holds the email counts of a send_email step. It is nil for
	// every other step, and when not read in time.
	Messages *AutomationMessageCounts `json:"messages"`
}

// AutomationExitCount represents the visits of a step with one exit, outcome
// and cause.
type AutomationExitCount struct {
	// Exit is the exit that the runs left by, nil for the runs that ended in
	// the step.
	Exit *string `json:"exit"`
	// Outcome is one of the common.AutomationOutcome constants.
	Outcome string `json:"outcome"`
	// Cause is why the runs ended, one of the common.AutomationCause
	// constants, for the outcome common.AutomationOutcomeExited. It is nil for
	// every other outcome, and for the visits from before AhaSend recorded
	// causes.
	Cause *string `json:"cause"`
	// Event is the event name of the cause common.AutomationCauseExitRule,
	// such as "order.cancelled" or "segment.exited", nil for every other
	// cause.
	Event *string `json:"event"`
	// Count counts the visits with this exit, outcome and cause.
	Count int `json:"count"`
}

// AutomationMessageCounts represents the email counts of a send_email step,
// of the emails of its runs that are not test runs. Each count has the name of
// its count in EmailStatisticsTotals. Opens and clicks count events, so one
// email can add more than one, and are not fully accurate: AhaSend makes a
// reasonable effort to filter out bots and scanners.
type AutomationMessageCounts struct {
	ReceptionCount  int64 `json:"reception_count"`
	DeliveredCount  int64 `json:"delivered_count"`
	BouncedCount    int64 `json:"bounced_count"`
	SuppressedCount int64 `json:"suppressed_count"`
	ComplainedCount int64 `json:"complained_count"`
	// UnsubscribedCount counts the recipients who unsubscribed through the
	// unsubscribe link of an email of the step or their mail program's
	// unsubscribe button. A recipient counts once for each email, unless they
	// subscribe again and unsubscribe again.
	UnsubscribedCount int64 `json:"unsubscribed_count"`
	OpenedCount       int64 `json:"opened_count"`
	ClickedCount      int64 `json:"clicked_count"`
}
