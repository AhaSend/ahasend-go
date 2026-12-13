package requests

import (
	"time"

	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/google/uuid"
)

// SendEventRequest represents a custom event of one contact. Name the
// contact with ContactID alone, or with Email, ExternalID or both. An Email
// that the account does not have makes the contact, enabled and on no list,
// with the ExternalID when the event has one. An ExternalID that the account
// has names its contact, also when the Email is new, and an Email that the
// account has names its contact, also when the ExternalID is new. An event
// never changes a contact that exists.
type SendEventRequest struct {
	// Event is the event's name, such as "order.created": letters, digits,
	// dots, underscores, colons and hyphens, starting with a letter or a
	// digit. A name cannot start with "contact.", "segment.", "message.",
	// "domain." or "suppression.", which start the names of AhaSend's own
	// events. An account has at most 500 names. A value that changes from
	// event to event, such as an order ID, belongs in Data, not in the name.
	Event string `json:"event"`
	// ContactID is the contact's ID. It names the contact alone, without
	// Email and ExternalID.
	ContactID *uuid.UUID `json:"contact_id,omitempty"`
	// Email is the contact's email address. An email that the account does
	// not have makes the contact.
	Email *string `json:"email,omitempty"`
	// ExternalID is your own ID of the contact. An external ID that the
	// account does not have needs an Email too, to make the contact with it.
	// An Email and an ExternalID that name two different contacts are
	// refused.
	ExternalID *string `json:"external_id,omitempty"`
	// Data is the event's data. When the event's name is saved with types
	// for its fields, each of those fields is stored as its type, as
	// common.EventNameFields describes, and a value that does not fit is
	// refused.
	Data map[string]any `json:"data,omitempty"`
	// OccurredAt is when the event happened; the time that the API received
	// the event when nil. An event that happened more than 72 hours ago is
	// stored without dispatch: it starts, wakes and ends no run.
	OccurredAt *time.Time `json:"occurred_at,omitempty"`
}

// SendEventBatchRequest represents a batch of up to 100 custom events. Each
// event is checked alone, and a refused event does not stop the others.
type SendEventBatchRequest struct {
	Data []SendEventRequest `json:"data"`
}

// GetEventsParams represents the filters and pagination cursors accepted by
// the events endpoint. Name a contact with one of ContactID, Email and
// ExternalID, an event with Event, or both. After and Before cannot be
// combined.
type GetEventsParams struct {
	// ContactID is the ID of the events' contact.
	ContactID *uuid.UUID
	// Email is the email address of the events' contact.
	Email *string
	// ExternalID is your own ID of the events' contact.
	ExternalID *string
	// Event is the events' name.
	Event *string
	// FromTime is the earliest received time.
	FromTime *time.Time
	// ToTime is the latest received time.
	ToTime *time.Time
	Limit  *int32
	After  *string
	Before *string
}

// SaveEventNameRequest represents the types of the fields of an event name.
// They replace all the types that the name had, and hold for the events that
// come after the save.
type SaveEventNameRequest struct {
	// Fields gives each typed field of the event's data its type. Nil or an
	// empty map saves the name without types.
	Fields common.EventNameFields `json:"fields"`
}
