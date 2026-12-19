package common

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// AutomationSchemaVersion is the version of the AutomationDefinition format.
// The API refuses any other version.
const AutomationSchemaVersion = 1

// Automation types.
//
//   - AutomationTypeMarketing: each email step sends a campaign template, or
//     an email that was made in the dashboard for the automation, on the
//     marketing path, with an unsubscribe link, to a contact who may get
//     marketing email.
//   - AutomationTypeTransactional: each email step sends a transactional
//     template, or an email that was made in the dashboard for the
//     automation, as a template message is sent.
//
// The type cannot change after the first publish.
const (
	AutomationTypeMarketing     = "marketing"
	AutomationTypeTransactional = "transactional"
)

// Automation states.
//
//   - AutomationStateDraft: nothing is published yet. Only test runs run.
//   - AutomationStateActive: the triggers start runs, and the runs advance.
//   - AutomationStatePaused: no run starts, and each live run holds in its
//     step until a resume.
//   - AutomationStateStopped: no run starts, and the live runs go on to their
//     end.
//
// An event while the automation is paused or stopped starts no run, also
// after a resume.
const (
	AutomationStateDraft   = "draft"
	AutomationStateActive  = "active"
	AutomationStatePaused  = "paused"
	AutomationStateStopped = "stopped"
)

// Automation version statuses.
//
//   - AutomationVersionDraft: the draft, which an update writes.
//   - AutomationVersionValidating: a draft whose publish waits for the
//     content checks of its emails. It is published when they pass, and is a
//     draft again, with a check note, when one fails. An update makes it a
//     draft again too.
//   - AutomationVersionPublished: the version that new runs start on.
//   - AutomationVersionRetired: a version that a later publish replaced. Its
//     live runs finish on it.
//
// A test run takes AutomationVersionDraft or AutomationVersionPublished.
const (
	AutomationVersionDraft      = "draft"
	AutomationVersionValidating = "validating"
	AutomationVersionPublished  = "published"
	AutomationVersionRetired    = "retired"
)

// Automation run statuses.
//
//   - AutomationRunStatusActive: live, in its step or waiting in it.
//   - AutomationRunStatusPaused: live and held in its step, because the
//     automation is paused.
//   - AutomationRunStatusCompleted: the run left a step by an exit with no
//     next step.
//   - AutomationRunStatusExited: an exit step, an exit rule, a built-in exit
//     of a marketing automation (the contact unsubscribed, complained or left
//     the run's list), or an email step whose contact could not get the email
//     and that has no not_sent step, ended the run.
//   - AutomationRunStatusFailed: a step failed for good.
//   - AutomationRunStatusCancelled: a cancel ended the run, or a test run
//     stayed in one step for 7 days.
//
// A simulation ends as AutomationRunStatusCompleted,
// AutomationRunStatusExited or AutomationRunStatusFailed, or as
// AutomationRunStatusActive when its step failed for now, which a live run
// would try again.
const (
	AutomationRunStatusActive    = "active"
	AutomationRunStatusPaused    = "paused"
	AutomationRunStatusCompleted = "completed"
	AutomationRunStatusExited    = "exited"
	AutomationRunStatusFailed    = "failed"
	AutomationRunStatusCancelled = "cancelled"
)

// Outcomes of a run's visit of a step.
//
//   - AutomationOutcomeDone: the run left the step by one of its exits.
//   - AutomationOutcomeSkipped: the run left the step by one of its exits
//     with nothing done, such as a list step for a contact who complained or
//     an update_contact step that changed nothing; the visit's detail says
//     why.
//   - AutomationOutcomeFailed: the step failed for good, which ended the run.
//   - AutomationOutcomeExited: an exit step, an exit rule, a built-in exit, an
//     email that the contact could not get, or a cancel ended the run in the
//     step; the visit's cause says which.
const (
	AutomationOutcomeDone    = "done"
	AutomationOutcomeSkipped = "skipped"
	AutomationOutcomeFailed  = "failed"
	AutomationOutcomeExited  = "exited"
)

// Causes of a visit with the outcome AutomationOutcomeExited: why the run
// ended. A visit with another outcome has no cause, and so do the visits from
// before AhaSend recorded causes.
//
//   - AutomationCauseUnsubscribed: the contact unsubscribed, which ends a run
//     of a marketing automation by its built-in exit.
//   - AutomationCauseComplained: the contact reported an email as spam, which
//     ends a run of a marketing automation by its built-in exit.
//   - AutomationCauseRemovedFromList: the contact left the run's list, which
//     ends a run of a marketing automation by its built-in exit.
//   - AutomationCauseExitRule: an exit rule of an event or of a segment; the
//     visit's event names its event, such as "order.cancelled" or
//     "segment.exited".
//   - AutomationCauseExitStep: an exit step.
//   - AutomationCauseNotSent: an email step whose contact could not get the
//     email, when the step's next names no step for AutomationNextNotSent.
//   - AutomationCauseCancelled: a cancel of the run, in the dashboard or by
//     CancelAutomationRun or CancelAutomationRuns, or a test run that stayed
//     in one step for 7 days.
const (
	AutomationCauseUnsubscribed    = "unsubscribed"
	AutomationCauseComplained      = "complained"
	AutomationCauseRemovedFromList = "removed_from_list"
	AutomationCauseExitRule        = "exit_rule"
	AutomationCauseExitStep        = "exit_step"
	AutomationCauseNotSent         = "not_sent"
	AutomationCauseCancelled       = "cancelled"
)

// Automation trigger types. An exit rule takes AutomationTriggerTypeEvent or
// AutomationTriggerTypeSegment as its type.
const (
	AutomationTriggerTypeEvent   = "event"
	AutomationTriggerTypeList    = "list"
	AutomationTriggerTypeSegment = "segment"
	AutomationTriggerTypeContact = "contact"
)

// The changes that a trigger or an exit rule acts on.
//
//   - A list trigger takes AutomationOnSubscribed, AutomationOnUnsubscribed
//     or AutomationOnRemoved.
//   - A segment trigger and a segment exit rule take AutomationOnEntered or
//     AutomationOnExited.
//   - A contact trigger takes AutomationOnCreated.
const (
	AutomationOnSubscribed   = "subscribed"
	AutomationOnUnsubscribed = "unsubscribed"
	AutomationOnRemoved      = "removed"
	AutomationOnEntered      = "entered"
	AutomationOnExited       = "exited"
	AutomationOnCreated      = "created"
)

// Automation entry modes: whether a trigger starts a run for a contact and
// key.
//
//   - AutomationEntryOnce: one run ever per contact and key.
//   - AutomationEntryEveryTime: a new run whenever the contact has no live
//     run with the key.
//   - AutomationEntryAfter: a new run when the contact's last run with the
//     key ended at least the entry's duration ago.
const (
	AutomationEntryOnce      = "once"
	AutomationEntryEveryTime = "every_time"
	AutomationEntryAfter     = "after"
)

// Automation step types.
const (
	AutomationStepTypeSendEmail      = "send_email"
	AutomationStepTypeDelay          = "delay"
	AutomationStepTypeCondition      = "condition"
	AutomationStepTypeWaitForEvent   = "wait_for_event"
	AutomationStepTypeUpdateContact  = "update_contact"
	AutomationStepTypeAddToList      = "add_to_list"
	AutomationStepTypeRemoveFromList = "remove_from_list"
	AutomationStepTypeExit           = "exit"
)

// Automation step exits: the keys of a step's Next, and the exit that a
// visit names.
//
//   - A send_email step leaves by AutomationNextDefault when the email is
//     sent, and by AutomationNextNotSent when the contact cannot get it.
//   - A condition step leaves by AutomationNextTrue or AutomationNextFalse.
//   - A wait_for_event step leaves by AutomationNextReceived when the event
//     comes, and by AutomationNextTimeout when the time is up.
//   - The delay, update_contact, add_to_list and remove_from_list steps leave
//     by AutomationNextDefault.
//   - An exit step has no exits.
const (
	AutomationNextDefault  = "default"
	AutomationNextNotSent  = "not_sent"
	AutomationNextTrue     = "true"
	AutomationNextFalse    = "false"
	AutomationNextReceived = "received"
	AutomationNextTimeout  = "timeout"
)

// Automation match modes: whether all of a group's conditions must hold, or
// any of them.
const (
	AutomationMatchAll = "all"
	AutomationMatchAny = "any"
)

// AutomationFieldSegment is the condition field for a segment's members. It
// takes SegmentOpIn or SegmentOpNotIn and a segment ID.
const AutomationFieldSegment = "segment"

// AutomationDefinition represents the steps of an automation version, and
// what starts and ends its runs. Any one of the triggers starts a run, at the
// step Start. Each step names the next step of each of its exits in Next; an
// exit with no next step ends the run as completed. Steps cannot form a loop.
//
// The API refuses a definition with a fault of structure with 400, and a
// message that names each fault by its path, such as steps[2].next.timeout.
// The faults of structure are: a key that its object does not have; a value
// of a JSON type that its key never takes; a group nested deeper than one
// level; a schema version, or a type of a trigger, an exit rule or a step,
// that is missing or unknown; an exit that the step's type does not have; a
// step ID that is not valid or is used twice; a Start or a Next that names no
// step; a loop; a definition over its size; more steps, triggers or exit
// rules than allowed; and a step name or description over its length.
//
// Every other problem is saved with the draft: a draft can lack parts and
// hold values outside the bounds that the API takes, which
// Automation.Problems names. A publish, a test and a simulation refuse a
// definition with any problem. A publish also checks that each list,
// segment, template and domain that the definition names is one of the
// account's, that each sender domain is verified, and that no segment has
// failed.
type AutomationDefinition struct {
	// SchemaVersion is AutomationSchemaVersion.
	SchemaVersion int `json:"schema_version"`
	// Triggers start runs. Any one of them starts a run.
	Triggers []AutomationTrigger `json:"triggers,omitempty"`
	// Entry decides whether a trigger starts a run.
	Entry *AutomationEntry `json:"entry,omitempty"`
	// ExitOn holds rules that end the contact's live runs of the automation
	// as exited.
	ExitOn []AutomationExitRule `json:"exit_on,omitempty"`
	// Start is the ID of the step that a run starts at.
	Start string `json:"start,omitempty"`
	// Steps are the steps of the definition.
	Steps []AutomationStep `json:"steps,omitempty"`
}

// AutomationEntry represents whether a trigger starts a run. A run belongs to
// its contact and its key, and a contact has at most one live run of the
// automation per key.
type AutomationEntry struct {
	// Mode is one of the AutomationEntry constants.
	Mode string `json:"mode,omitempty"`
	// Duration is how long ago the contact's last run with the key must have
	// ended, for AutomationEntryAfter: a whole number and one of m, h, d or w,
	// such as "15m", "6h", "3d" or "2w".
	Duration string `json:"duration,omitempty"`
	// Key is where the run's key comes from: "trigger.event_id", for one run
	// per event, or a path under trigger.data, such as
	// "trigger.data.order_id" for one run per order. A text or a number there
	// is the key. Without Key, and when the trigger has no text or number at
	// the path, the key is empty.
	Key string `json:"key,omitempty"`
}

// AutomationTrigger represents what starts a run. Set exactly one field.
//
// A trigger whose type this SDK does not know decodes into Unknown as the API
// sent it, and is written back as it is.
type AutomationTrigger struct {
	Event   *AutomationEventTrigger
	List    *AutomationListTrigger
	Segment *AutomationSegmentTrigger
	Contact *AutomationContactTrigger
	Unknown json.RawMessage
}

// AutomationEventTrigger represents a custom event of the contact that starts
// a run, when the event's data matches Filter.
type AutomationEventTrigger struct {
	// Type is AutomationTriggerTypeEvent. Left empty, it is written as that.
	Type string `json:"type"`
	// Event is a custom event name, as an event is sent with.
	Event string `json:"event,omitempty"`
	// Filter holds conditions on the event's data, event.data.<path> only. No
	// filter starts a run for every such event.
	Filter *AutomationConditionGroup `json:"filter,omitempty"`
}

// AutomationListTrigger represents a change of the contact's membership of a
// list that starts a run: AutomationOnSubscribed when the contact gets a
// confirmed membership, as a new membership or by a confirmation;
// AutomationOnUnsubscribed when the membership becomes unsubscribed;
// AutomationOnRemoved when the membership is removed. Changes by the API, the
// dashboard, a recipient and AhaSend start runs; an import and a list copy
// start none.
type AutomationListTrigger struct {
	// Type is AutomationTriggerTypeList. Left empty, it is written as that.
	Type string `json:"type"`
	// ListID is the list's ID.
	ListID string `json:"list_id,omitempty"`
	// On is AutomationOnSubscribed, AutomationOnUnsubscribed or
	// AutomationOnRemoved.
	On string `json:"on,omitempty"`
}

// AutomationSegmentTrigger represents the contact entering or leaving a
// segment, which starts a run. A segment that is building starts no runs,
// and a run starts as late as the segment's members follow its rules.
type AutomationSegmentTrigger struct {
	// Type is AutomationTriggerTypeSegment. Left empty, it is written as
	// that.
	Type string `json:"type"`
	// SegmentID is the segment's ID.
	SegmentID string `json:"segment_id,omitempty"`
	// On is AutomationOnEntered or AutomationOnExited.
	On string `json:"on,omitempty"`
}

// AutomationContactTrigger represents a new contact, which starts a run. A
// contact made by an import starts none.
type AutomationContactTrigger struct {
	// Type is AutomationTriggerTypeContact. Left empty, it is written as
	// that.
	Type string `json:"type"`
	// On is AutomationOnCreated.
	On string `json:"on,omitempty"`
}

// MarshalJSON writes the one variant that is set, with its type when its Type
// is empty. It fails when no variant or more than one is set, Unknown
// included, and when the variant's Type holds another type.
func (t AutomationTrigger) MarshalJSON() ([]byte, error) {
	const kind = "automation trigger"
	if n := countSet(t.Event != nil, t.List != nil, t.Segment != nil, t.Contact != nil, len(t.Unknown) > 0); n != 1 {
		return nil, oneOfCountError(kind, n)
	}

	switch {
	case t.Event != nil:
		variant := *t.Event
		if err := fillVariantType(kind, &variant.Type, AutomationTriggerTypeEvent); err != nil {
			return nil, err
		}
		return json.Marshal(variant)
	case t.List != nil:
		variant := *t.List
		if err := fillVariantType(kind, &variant.Type, AutomationTriggerTypeList); err != nil {
			return nil, err
		}
		return json.Marshal(variant)
	case t.Segment != nil:
		variant := *t.Segment
		if err := fillVariantType(kind, &variant.Type, AutomationTriggerTypeSegment); err != nil {
			return nil, err
		}
		return json.Marshal(variant)
	case t.Contact != nil:
		variant := *t.Contact
		if err := fillVariantType(kind, &variant.Type, AutomationTriggerTypeContact); err != nil {
			return nil, err
		}
		return json.Marshal(variant)
	default:
		return t.Unknown, nil
	}
}

// UnmarshalJSON reads the object's type and decodes the object into the
// matching variant, or into Unknown when this SDK does not know the type. It
// fails on null, on an object without a string type, and on any other JSON.
func (t *AutomationTrigger) UnmarshalJSON(data []byte) error {
	typ, err := variantType("automation trigger", data)
	if err != nil {
		return err
	}

	var trigger AutomationTrigger
	switch typ {
	case AutomationTriggerTypeEvent:
		trigger.Event = &AutomationEventTrigger{}
		err = json.Unmarshal(data, trigger.Event)
	case AutomationTriggerTypeList:
		trigger.List = &AutomationListTrigger{}
		err = json.Unmarshal(data, trigger.List)
	case AutomationTriggerTypeSegment:
		trigger.Segment = &AutomationSegmentTrigger{}
		err = json.Unmarshal(data, trigger.Segment)
	case AutomationTriggerTypeContact:
		trigger.Contact = &AutomationContactTrigger{}
		err = json.Unmarshal(data, trigger.Contact)
	default:
		trigger.Unknown = append(json.RawMessage(nil), data...)
	}
	if err != nil {
		return err
	}

	*t = trigger
	return nil
}

// AutomationExitRule represents a rule that ends the contact's live runs of
// the automation as exited. Set exactly one field.
//
// A rule whose type this SDK does not know decodes into Unknown as the API
// sent it, and is written back as it is.
type AutomationExitRule struct {
	Event   *AutomationEventExitRule
	Segment *AutomationSegmentExitRule
	Unknown json.RawMessage
}

// AutomationEventExitRule represents a custom event of the contact, which
// ends the contact's live runs.
type AutomationEventExitRule struct {
	// Type is AutomationTriggerTypeEvent. Left empty, it is written as that.
	Type string `json:"type"`
	// Event is a custom event name, as an event is sent with.
	Event string `json:"event,omitempty"`
}

// AutomationSegmentExitRule represents the contact entering or leaving a
// segment, which ends the contact's live runs.
type AutomationSegmentExitRule struct {
	// Type is AutomationTriggerTypeSegment. Left empty, it is written as
	// that.
	Type string `json:"type"`
	// SegmentID is the segment's ID.
	SegmentID string `json:"segment_id,omitempty"`
	// On is AutomationOnEntered or AutomationOnExited.
	On string `json:"on,omitempty"`
}

// MarshalJSON writes the one variant that is set, with its type when its Type
// is empty. It fails when no variant or more than one is set, Unknown
// included, and when the variant's Type holds another type.
func (r AutomationExitRule) MarshalJSON() ([]byte, error) {
	const kind = "automation exit rule"
	if n := countSet(r.Event != nil, r.Segment != nil, len(r.Unknown) > 0); n != 1 {
		return nil, oneOfCountError(kind, n)
	}

	switch {
	case r.Event != nil:
		variant := *r.Event
		if err := fillVariantType(kind, &variant.Type, AutomationTriggerTypeEvent); err != nil {
			return nil, err
		}
		return json.Marshal(variant)
	case r.Segment != nil:
		variant := *r.Segment
		if err := fillVariantType(kind, &variant.Type, AutomationTriggerTypeSegment); err != nil {
			return nil, err
		}
		return json.Marshal(variant)
	default:
		return r.Unknown, nil
	}
}

// UnmarshalJSON reads the object's type and decodes the object into the
// matching variant, or into Unknown when this SDK does not know the type. It
// fails on null, on an object without a string type, and on any other JSON.
func (r *AutomationExitRule) UnmarshalJSON(data []byte) error {
	typ, err := variantType("automation exit rule", data)
	if err != nil {
		return err
	}

	var rule AutomationExitRule
	switch typ {
	case AutomationTriggerTypeEvent:
		rule.Event = &AutomationEventExitRule{}
		err = json.Unmarshal(data, rule.Event)
	case AutomationTriggerTypeSegment:
		rule.Segment = &AutomationSegmentExitRule{}
		err = json.Unmarshal(data, rule.Segment)
	default:
		rule.Unknown = append(json.RawMessage(nil), data...)
	}
	if err != nil {
		return err
	}

	*r = rule
	return nil
}

// AutomationConditionGroup represents a group of conditions: the filter of a
// trigger or a wait_for_event step, and the config of a condition step. It
// holds conditions and nested groups, and a nested group holds conditions
// only. It has the limits of a SegmentDefinition.
type AutomationConditionGroup struct {
	// Match is AutomationMatchAll or AutomationMatchAny.
	Match string `json:"match,omitempty"`
	// Conditions holds conditions and nested groups.
	Conditions []AutomationConditionRule `json:"conditions,omitempty"`
}

// AutomationNestedConditionGroup represents a group of conditions inside an
// AutomationConditionGroup. A nested group cannot hold another group.
type AutomationNestedConditionGroup struct {
	// Match is AutomationMatchAll or AutomationMatchAny.
	Match string `json:"match,omitempty"`
	// Conditions holds the group's conditions. It is always written, a nil
	// slice as [], so that the API reads the group as a group.
	Conditions []AutomationCondition `json:"conditions"`
}

// MarshalJSON writes the group with its conditions, a nil slice as [], and
// with its match when it is not empty.
func (g AutomationNestedConditionGroup) MarshalJSON() ([]byte, error) {
	type group struct {
		Match      string                `json:"match,omitempty"`
		Conditions []AutomationCondition `json:"conditions"`
	}

	conditions := g.Conditions
	if conditions == nil {
		conditions = []AutomationCondition{}
	}
	return json.Marshal(group{Match: g.Match, Conditions: conditions})
}

// AutomationConditionRule represents one entry of an
// AutomationConditionGroup: a condition or a nested group. Set exactly one of
// Condition and Group.
type AutomationConditionRule struct {
	Condition *AutomationCondition
	Group     *AutomationNestedConditionGroup
}

// MarshalJSON writes the condition or the group that is set. It fails when
// both or neither are set.
func (r AutomationConditionRule) MarshalJSON() ([]byte, error) {
	switch {
	case r.Condition != nil && r.Group != nil:
		return nil, errors.New("automation condition rule: set Condition or Group, not both")
	case r.Condition != nil:
		return json.Marshal(r.Condition)
	case r.Group != nil:
		return json.Marshal(r.Group)
	default:
		return nil, errors.New("automation condition rule: set Condition or Group")
	}
}

// UnmarshalJSON reads an object as a group when its conditions key is present
// and not null, or when its match key is present, not null and not "", and
// reads any other object as a condition, as the API does. It fails on null.
func (r *AutomationConditionRule) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return errors.New("automation condition rule: null is not a condition or a group")
	}

	var keys map[string]json.RawMessage
	if err := json.Unmarshal(data, &keys); err != nil {
		return err
	}

	if isGroup(keys) {
		var group AutomationNestedConditionGroup
		if err := json.Unmarshal(data, &group); err != nil {
			return err
		}
		*r = AutomationConditionRule{Group: &group}
		return nil
	}

	var condition AutomationCondition
	if err := json.Unmarshal(data, &condition); err != nil {
		return err
	}
	*r = AutomationConditionRule{Condition: &condition}
	return nil
}

// isGroup reports whether the keys of a condition rule make it a group.
func isGroup(keys map[string]json.RawMessage) bool {
	if conditions, ok := keys["conditions"]; ok && !isJSONNull(conditions) {
		return true
	}
	match, ok := keys["match"]
	if !ok || isJSONNull(match) {
		return false
	}
	return !bytes.Equal(bytes.TrimSpace(match), []byte(`""`))
}

// AutomationCondition represents one rule. Field names what it reads:
//
//   - A field of a segment condition (SegmentCondition): a SegmentField
//     constant, or "attributes.<key>" for a contact field of the account. It
//     takes the operators and values of a segment condition, and reads the
//     run's contact as it is when the step runs.
//   - AutomationFieldSegment, with SegmentOpIn or SegmentOpNotIn and a
//     segment ID: whether the contact is a member of the segment.
//   - A path in the run data: "trigger.type", "trigger.event",
//     "trigger.event_id", "trigger.occurred_at" or a path under
//     "trigger.data"; "events.<step_id>.<path>", the event that a
//     wait_for_event step received; or "steps.<step_id>.<path>", what a step
//     returned.
//   - "event.data.<path>": the data of the incoming event. Only the filter of
//     an event trigger or of a wait_for_event step holds these conditions,
//     and a filter holds no others.
//
// A run-data or event.data condition takes the operators for the JSON type
// of its value: for a text SegmentOpEqual, SegmentOpNotEqual and the
// contains, begins-with and ends-with operators and their negations; for a
// number SegmentOpEqual, SegmentOpNotEqual, SegmentOpLess,
// SegmentOpLessOrEqual, SegmentOpGreater and SegmentOpGreaterOrEqual; and
// with no value SegmentOpIsTrue, SegmentOpIsFalse, SegmentOpIsNull and
// SegmentOpIsNotNull. A date in the data is a text. SegmentOpIsNull holds for
// a path that is missing or null. Under any other operator, a path that is
// missing, or that holds a value of another JSON type, makes a negated
// operator true and every other operator false.
type AutomationCondition struct {
	// Field names what the condition reads.
	Field string `json:"field,omitempty"`
	// Op is a SegmentOp constant that applies to Field.
	Op string `json:"op,omitempty"`
	// Value is the value that Op compares with, nil for an operator that
	// takes none. SegmentFieldCampaignCount takes a Count value, and only an
	// event.data condition in the filter of a wait_for_event step takes a
	// Path value.
	Value *AutomationValue `json:"value,omitempty"`
}

// AutomationValue represents the value of an AutomationCondition or of a
// field of an AutomationUpdateContactConfig: a JSON string, number or
// boolean, an AutomationCampaignCount, or an AutomationPathValue. Set exactly
// one field. A condition with no value, and a field that an update_contact
// step clears, have a nil *AutomationValue.
//
// Count applies to SegmentFieldCampaignCount conditions. Path applies to the
// filters of wait_for_event steps and to the fields of update_contact steps.
//
// A JSON number outside the range of float64, which only hand-written JSON
// can store in a draft, does not decode, and the error names the number.
type AutomationValue struct {
	String *string
	Number *float64
	Bool   *bool
	Count  *AutomationCampaignCount
	Path   *AutomationPathValue
}

// MarshalJSON writes the field that is set. It fails when no field or more
// than one is set.
func (v AutomationValue) MarshalJSON() ([]byte, error) {
	if countSet(v.String != nil, v.Number != nil, v.Bool != nil, v.Count != nil, v.Path != nil) != 1 {
		return nil, errors.New("automation value: set exactly one of String, Number, Bool, Count and Path")
	}

	switch {
	case v.String != nil:
		return json.Marshal(*v.String)
	case v.Number != nil:
		return json.Marshal(*v.Number)
	case v.Bool != nil:
		return json.Marshal(*v.Bool)
	case v.Count != nil:
		return json.Marshal(v.Count)
	default:
		return json.Marshal(v.Path)
	}
}

// UnmarshalJSON reads a JSON string, number or boolean into String, Number or
// Bool, an object with a path key into Path, and any other object into Count.
// It fails on an array.
func (v *AutomationValue) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return errors.New("automation value: empty JSON")
	}

	var value AutomationValue
	var err error
	switch trimmed[0] {
	case 'n':
		if !bytes.Equal(trimmed, []byte("null")) {
			return errors.New("automation value: invalid JSON")
		}
		return nil
	case '"':
		var s string
		err = json.Unmarshal(trimmed, &s)
		value.String = &s
	case 't', 'f':
		var b bool
		err = json.Unmarshal(trimmed, &b)
		value.Bool = &b
	case '[':
		return errors.New("automation value: an array is not a value")
	case '{':
		var keys map[string]json.RawMessage
		if err = json.Unmarshal(trimmed, &keys); err != nil {
			return err
		}
		if _, ok := keys["path"]; ok {
			var path AutomationPathValue
			err = json.Unmarshal(trimmed, &path)
			value.Path = &path
		} else {
			var count AutomationCampaignCount
			err = json.Unmarshal(trimmed, &count)
			value.Count = &count
		}
	default:
		var n float64
		err = json.Unmarshal(trimmed, &n)
		value.Number = &n
	}
	if err != nil {
		return err
	}

	*v = value
	return nil
}

// AutomationPathValue represents a value read from the run data, such as
// {"path": "trigger.data.order_id"}. The filter of a wait_for_event step uses
// it to compare the incoming event's data with the run data, and an
// update_contact step uses it to write a value of the run data.
type AutomationPathValue struct {
	// Path is a path in the run data.
	Path string `json:"path,omitempty"`
}

// AutomationCampaignCount represents the value of a SegmentFieldCampaignCount
// condition, as a SegmentCampaignCount does: a number of campaigns sent since
// a time. A draft can lack Count or Since, which Automation.Problems names.
type AutomationCampaignCount struct {
	// Count is the number of campaigns. The API takes a whole number from 1
	// to 1000, or from 2 for SegmentOpReceivedFewerThan, and names any other
	// value that a draft holds as a problem. Nil leaves it out.
	Count *float64 `json:"count,omitempty"`
	// Since is when the window starts: "M days ago", "M weeks ago",
	// "M months ago" or "M years ago". It starts at the beginning of its day
	// in the automation's time zone.
	Since string `json:"since,omitempty"`
}

// AutomationStep represents one step of a definition. Set exactly one field.
// The step's type decides its config and the exits of its Next.
//
// A step whose type this SDK does not know decodes into Unknown as the API
// sent it, and is written back as it is.
type AutomationStep struct {
	SendEmail      *AutomationSendEmailStep
	Delay          *AutomationDelayStep
	Condition      *AutomationConditionStep
	WaitForEvent   *AutomationWaitForEventStep
	UpdateContact  *AutomationUpdateContactStep
	AddToList      *AutomationAddToListStep
	RemoveFromList *AutomationRemoveFromListStep
	Exit           *AutomationExitStep
	Unknown        json.RawMessage
}

// MarshalJSON writes the one variant that is set, with its type when its Type
// is empty. It fails when no variant or more than one is set, Unknown
// included, and when the variant's Type holds another type.
func (s AutomationStep) MarshalJSON() ([]byte, error) {
	const kind = "automation step"
	n := countSet(
		s.SendEmail != nil,
		s.Delay != nil,
		s.Condition != nil,
		s.WaitForEvent != nil,
		s.UpdateContact != nil,
		s.AddToList != nil,
		s.RemoveFromList != nil,
		s.Exit != nil,
		len(s.Unknown) > 0,
	)
	if n != 1 {
		return nil, oneOfCountError(kind, n)
	}

	switch {
	case s.SendEmail != nil:
		variant := *s.SendEmail
		if err := fillVariantType(kind, &variant.Type, AutomationStepTypeSendEmail); err != nil {
			return nil, err
		}
		return json.Marshal(variant)
	case s.Delay != nil:
		variant := *s.Delay
		if err := fillVariantType(kind, &variant.Type, AutomationStepTypeDelay); err != nil {
			return nil, err
		}
		return json.Marshal(variant)
	case s.Condition != nil:
		variant := *s.Condition
		if err := fillVariantType(kind, &variant.Type, AutomationStepTypeCondition); err != nil {
			return nil, err
		}
		return json.Marshal(variant)
	case s.WaitForEvent != nil:
		variant := *s.WaitForEvent
		if err := fillVariantType(kind, &variant.Type, AutomationStepTypeWaitForEvent); err != nil {
			return nil, err
		}
		return json.Marshal(variant)
	case s.UpdateContact != nil:
		variant := *s.UpdateContact
		if err := fillVariantType(kind, &variant.Type, AutomationStepTypeUpdateContact); err != nil {
			return nil, err
		}
		return json.Marshal(variant)
	case s.AddToList != nil:
		variant := *s.AddToList
		if err := fillVariantType(kind, &variant.Type, AutomationStepTypeAddToList); err != nil {
			return nil, err
		}
		return json.Marshal(variant)
	case s.RemoveFromList != nil:
		variant := *s.RemoveFromList
		if err := fillVariantType(kind, &variant.Type, AutomationStepTypeRemoveFromList); err != nil {
			return nil, err
		}
		return json.Marshal(variant)
	case s.Exit != nil:
		variant := *s.Exit
		if err := fillVariantType(kind, &variant.Type, AutomationStepTypeExit); err != nil {
			return nil, err
		}
		return json.Marshal(variant)
	default:
		return s.Unknown, nil
	}
}

// UnmarshalJSON reads the object's type and decodes the object into the
// matching variant, or into Unknown when this SDK does not know the type. It
// fails on null, on an object without a string type, and on any other JSON.
func (s *AutomationStep) UnmarshalJSON(data []byte) error {
	typ, err := variantType("automation step", data)
	if err != nil {
		return err
	}

	var step AutomationStep
	switch typ {
	case AutomationStepTypeSendEmail:
		step.SendEmail = &AutomationSendEmailStep{}
		err = json.Unmarshal(data, step.SendEmail)
	case AutomationStepTypeDelay:
		step.Delay = &AutomationDelayStep{}
		err = json.Unmarshal(data, step.Delay)
	case AutomationStepTypeCondition:
		step.Condition = &AutomationConditionStep{}
		err = json.Unmarshal(data, step.Condition)
	case AutomationStepTypeWaitForEvent:
		step.WaitForEvent = &AutomationWaitForEventStep{}
		err = json.Unmarshal(data, step.WaitForEvent)
	case AutomationStepTypeUpdateContact:
		step.UpdateContact = &AutomationUpdateContactStep{}
		err = json.Unmarshal(data, step.UpdateContact)
	case AutomationStepTypeAddToList:
		step.AddToList = &AutomationAddToListStep{}
		err = json.Unmarshal(data, step.AddToList)
	case AutomationStepTypeRemoveFromList:
		step.RemoveFromList = &AutomationRemoveFromListStep{}
		err = json.Unmarshal(data, step.RemoveFromList)
	case AutomationStepTypeExit:
		step.Exit = &AutomationExitStep{}
		err = json.Unmarshal(data, step.Exit)
	default:
		step.Unknown = append(json.RawMessage(nil), data...)
	}
	if err != nil {
		return err
	}

	*s = step
	return nil
}

// AutomationSendEmailStep represents a step that sends one email to the run's
// contact. It leaves by AutomationNextDefault when the email is sent, and by
// AutomationNextNotSent when the contact cannot get it; with no not_sent step
// the run then ends as exited.
type AutomationSendEmailStep struct {
	// ID is the step's ID: 1 to 64 characters of a-z, 0-9, _ and -, unique in
	// the definition. The same ID in a later version is the same step.
	ID string `json:"id"`
	// Name is a plain-text label for the step. It changes nothing that a run
	// does.
	Name string `json:"name,omitempty"`
	// Description says what the step is for, in plain text. It changes
	// nothing that a run does.
	Description string `json:"description,omitempty"`
	// Type is AutomationStepTypeSendEmail. Left empty, it is written as that.
	Type string `json:"type"`
	// Config is the email.
	Config *AutomationSendEmailConfig `json:"config,omitempty"`
	// Next maps AutomationNextDefault and AutomationNextNotSent to the ID of
	// the next step. An exit with no next step ends the run as completed.
	Next map[string]string `json:"next,omitempty"`
}

// AutomationSendEmailConfig represents the email of a send_email step.
//
//   - A marketing automation sends a campaign template. A publish copies its
//     design into the version, so a later change of the template reaches the
//     automation at its next publish. The step needs Subject and PreviewText.
//   - A transactional automation sends the published version of a
//     transactional template at the time of the send. Subject and
//     PreviewText replace the template's.
//   - Either can send an email that was made in the dashboard for the
//     automation. A publish copies its design into the version, and the step
//     needs Subject.
//
// The email gets the variables of the contact that a campaign email gets, and
// the run data as trigger, events and steps, such as
// {{ trigger.data.order_id }}. No value can be blank or start or end with a
// space or a line break; leave an optional field empty instead.
type AutomationSendEmailConfig struct {
	// TemplateID is a campaign template in a marketing automation, or a
	// transactional template in a transactional one. It can also name an
	// email that was made in the dashboard for the automation.
	TemplateID string `json:"template_id,omitempty"`
	// DomainID is the ID of the sender domain, a verified domain of the
	// account.
	DomainID string `json:"domain_id,omitempty"`
	// From is the part of the sender's address before the @, such as "hello".
	From string `json:"from,omitempty"`
	// FromName is the sender's name.
	FromName string `json:"from_name,omitempty"`
	// ReplyTo is a reply-to address.
	ReplyTo string `json:"reply_to,omitempty"`
	// ReplyToName is the name of ReplyTo, which it needs.
	ReplyToName string `json:"reply_to_name,omitempty"`
	// Subject is the email's subject.
	Subject string `json:"subject,omitempty"`
	// PreviewText is the email's preview text.
	PreviewText string `json:"preview_text,omitempty"`
}

// AutomationDelayStep represents a step that waits Config.Duration from when
// the run reached it, and leaves by AutomationNextDefault.
type AutomationDelayStep struct {
	// ID is the step's ID, as AutomationSendEmailStep.ID describes it.
	ID string `json:"id"`
	// Name is a plain-text label for the step.
	Name string `json:"name,omitempty"`
	// Description says what the step is for, in plain text.
	Description string `json:"description,omitempty"`
	// Type is AutomationStepTypeDelay. Left empty, it is written as that.
	Type string `json:"type"`
	// Config is the delay.
	Config *AutomationDelayConfig `json:"config,omitempty"`
	// Next maps AutomationNextDefault to the ID of the next step.
	Next map[string]string `json:"next,omitempty"`
}

// AutomationDelayConfig represents the wait of a delay step.
type AutomationDelayConfig struct {
	// Duration is a whole number and one of m, h, d or w, such as "15m",
	// "6h", "3d" or "2w".
	Duration string `json:"duration,omitempty"`
}

// AutomationConditionStep represents a step that checks its conditions once,
// when the run reaches it, and leaves by AutomationNextTrue or
// AutomationNextFalse.
type AutomationConditionStep struct {
	// ID is the step's ID, as AutomationSendEmailStep.ID describes it.
	ID string `json:"id"`
	// Name is a plain-text label for the step.
	Name string `json:"name,omitempty"`
	// Description says what the step is for, in plain text.
	Description string `json:"description,omitempty"`
	// Type is AutomationStepTypeCondition. Left empty, it is written as that.
	Type string `json:"type"`
	// Config holds the conditions, on the contact, its segments and the run
	// data.
	Config *AutomationConditionGroup `json:"config,omitempty"`
	// Next maps AutomationNextTrue and AutomationNextFalse to the ID of the
	// next step.
	Next map[string]string `json:"next,omitempty"`
}

// AutomationWaitForEventStep represents a step that waits for a custom event
// of the run's contact. It leaves by AutomationNextReceived when such an
// event comes and matches the filter, with the event in the run data as
// events.<step_id>, and by AutomationNextTimeout when the time is up.
type AutomationWaitForEventStep struct {
	// ID is the step's ID, as AutomationSendEmailStep.ID describes it.
	ID string `json:"id"`
	// Name is a plain-text label for the step.
	Name string `json:"name,omitempty"`
	// Description says what the step is for, in plain text.
	Description string `json:"description,omitempty"`
	// Type is AutomationStepTypeWaitForEvent. Left empty, it is written as
	// that.
	Type string `json:"type"`
	// Config is the event to wait for.
	Config *AutomationWaitForEventConfig `json:"config,omitempty"`
	// Next maps AutomationNextReceived and AutomationNextTimeout to the ID of
	// the next step.
	Next map[string]string `json:"next,omitempty"`
}

// AutomationWaitForEventConfig represents the event that a wait_for_event
// step waits for.
type AutomationWaitForEventConfig struct {
	// Event is a custom event name, as an event is sent with.
	Event string `json:"event,omitempty"`
	// Timeout is how long the step waits: a whole number and one of m, h, d
	// or w, such as "3d".
	Timeout string `json:"timeout,omitempty"`
	// Filter holds conditions on the event's data, event.data.<path> only,
	// whose values may be a Path value.
	Filter *AutomationConditionGroup `json:"filter,omitempty"`
}

// AutomationUpdateContactStep represents a step that writes fields of the
// run's contact, as a contact update does, and leaves by
// AutomationNextDefault. The change sends its contact webhooks and updates
// the contact's segments.
type AutomationUpdateContactStep struct {
	// ID is the step's ID, as AutomationSendEmailStep.ID describes it.
	ID string `json:"id"`
	// Name is a plain-text label for the step.
	Name string `json:"name,omitempty"`
	// Description says what the step is for, in plain text.
	Description string `json:"description,omitempty"`
	// Type is AutomationStepTypeUpdateContact. Left empty, it is written as
	// that.
	Type string `json:"type"`
	// Config is the fields to write.
	Config *AutomationUpdateContactConfig `json:"config,omitempty"`
	// Next maps AutomationNextDefault to the ID of the next step.
	Next map[string]string `json:"next,omitempty"`
}

// AutomationUpdateContactConfig represents the fields that an update_contact
// step writes.
type AutomationUpdateContactConfig struct {
	// Fields maps each field to write to its value: "first_name" and
	// "last_name" to a text, and "attributes.<key>", for a contact field of
	// the account, to a value of the field's type. A nil value is written as
	// null, which clears the field. Any value can instead be a Path value,
	// the value at that path in the run data.
	Fields map[string]*AutomationValue `json:"fields,omitempty"`
}

// AutomationAddToListStep represents a step that adds the run's contact to a
// list as confirmed, with no confirmation email, also on a double opt-in
// list. A contact already on the list keeps its status. The step leaves by
// AutomationNextDefault.
type AutomationAddToListStep struct {
	// ID is the step's ID, as AutomationSendEmailStep.ID describes it.
	ID string `json:"id"`
	// Name is a plain-text label for the step.
	Name string `json:"name,omitempty"`
	// Description says what the step is for, in plain text.
	Description string `json:"description,omitempty"`
	// Type is AutomationStepTypeAddToList. Left empty, it is written as that.
	Type string `json:"type"`
	// Config is the list.
	Config *AutomationAddToListConfig `json:"config,omitempty"`
	// Next maps AutomationNextDefault to the ID of the next step.
	Next map[string]string `json:"next,omitempty"`
}

// AutomationAddToListConfig represents the list of an add_to_list step.
type AutomationAddToListConfig struct {
	// ListID is the list's ID.
	ListID string `json:"list_id,omitempty"`
}

// AutomationRemoveFromListStep represents a step that removes the run's
// contact from a list, and leaves by AutomationNextDefault. A contact that
// unsubscribed from the list, or reported it as spam, stays on it, so that
// the list keeps their choice, and the visit is skipped.
type AutomationRemoveFromListStep struct {
	// ID is the step's ID, as AutomationSendEmailStep.ID describes it.
	ID string `json:"id"`
	// Name is a plain-text label for the step.
	Name string `json:"name,omitempty"`
	// Description says what the step is for, in plain text.
	Description string `json:"description,omitempty"`
	// Type is AutomationStepTypeRemoveFromList. Left empty, it is written as
	// that.
	Type string `json:"type"`
	// Config is the list.
	Config *AutomationRemoveFromListConfig `json:"config,omitempty"`
	// Next maps AutomationNextDefault to the ID of the next step.
	Next map[string]string `json:"next,omitempty"`
}

// AutomationRemoveFromListConfig represents the list of a remove_from_list
// step.
type AutomationRemoveFromListConfig struct {
	// ListID is the list's ID.
	ListID string `json:"list_id,omitempty"`
}

// AutomationExitStep represents a step that ends the run as exited, with
// Config.Reason. It has no exits.
type AutomationExitStep struct {
	// ID is the step's ID, as AutomationSendEmailStep.ID describes it.
	ID string `json:"id"`
	// Name is a plain-text label for the step.
	Name string `json:"name,omitempty"`
	// Description says what the step is for, in plain text.
	Description string `json:"description,omitempty"`
	// Type is AutomationStepTypeExit. Left empty, it is written as that.
	Type string `json:"type"`
	// Config is the run's reason.
	Config *AutomationExitConfig `json:"config,omitempty"`
}

// AutomationExitConfig represents the reason of an exit step.
type AutomationExitConfig struct {
	// Reason is the run's reason.
	Reason string `json:"reason,omitempty"`
}

// countSet returns how many of the flags are true.
func countSet(flags ...bool) int {
	n := 0
	for _, set := range flags {
		if set {
			n++
		}
	}
	return n
}

// oneOfCountError describes a one-of wrapper with n variants set, where it
// takes one.
func oneOfCountError(kind string, n int) error {
	if n == 0 {
		return fmt.Errorf("%s: set one variant", kind)
	}
	return fmt.Errorf("%s: set one variant, not %d", kind, n)
}

// fillVariantType sets an empty variant type to want, and fails when it holds
// another type.
func fillVariantType(kind string, typ *string, want string) error {
	switch *typ {
	case "":
		*typ = want
		return nil
	case want:
		return nil
	default:
		return fmt.Errorf("%s: the %s variant has the type %q", kind, want, *typ)
	}
}

// variantType returns the string type of a JSON object. It fails on null, on
// an object without a string type, and on any other JSON.
func variantType(kind string, data []byte) (string, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return "", fmt.Errorf("%s: %w", kind, err)
	}
	if fields == nil {
		return "", fmt.Errorf("%s: null is not an object", kind)
	}

	raw, ok := fields["type"]
	if !ok || isJSONNull(raw) {
		return "", fmt.Errorf("%s: the object has no type", kind)
	}
	var typ string
	if err := json.Unmarshal(raw, &typ); err != nil {
		return "", fmt.Errorf("%s: the type is not a string", kind)
	}
	return typ, nil
}

// isJSONNull reports whether a raw JSON value is null.
func isJSONNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}
