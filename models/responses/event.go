package responses

import (
	"time"

	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/google/uuid"
)

// EventReceipt represents a stored event.
type EventReceipt struct {
	Object string `json:"object"`
	// ID is the stored event's ID.
	ID uuid.UUID `json:"id"`
	// ContactID is the event's contact, which the event made when the
	// account did not have it.
	ContactID uuid.UUID `json:"contact_id"`
	// Dispatched is whether the event went to the automations that listen
	// for it. It is false for an event that happened more than 72 hours ago,
	// which is stored only.
	Dispatched bool `json:"dispatched"`
}

// BatchEventResult represents the outcome of one event of a batch.
type BatchEventResult struct {
	// Position is the event's position in the request's Data, from 0.
	Position int `json:"position"`
	// Outcome is one of the common.EventOutcome constants.
	Outcome string `json:"outcome"`
	// ID is the stored event's ID, nil for a failed event.
	ID *uuid.UUID `json:"id,omitempty"`
	// Reason says why the event was not stored, empty unless it failed.
	Reason string `json:"reason,omitempty"`
}

// SendEventBatchResponse represents the counts and ordered outcomes of a
// batch of events.
type SendEventBatchResponse struct {
	Object string `json:"object"`
	// Stored counts the events stored, with or without dispatch.
	Stored int `json:"stored"`
	// Failed counts the events not stored.
	Failed int `json:"failed"`
	// Data holds one result per event, in the order of the request.
	Data []BatchEventResult `json:"data"`
}

// Event represents a stored event of a contact.
type Event struct {
	Object string    `json:"object"`
	ID     uuid.UUID `json:"id"`
	// Event is the event's name.
	Event     string    `json:"event"`
	ContactID uuid.UUID `json:"contact_id"`
	// Source is one of the common.EventSource constants.
	Source string `json:"source"`
	// OccurredAt is when the event happened.
	OccurredAt time.Time `json:"occurred_at"`
	// ReceivedAt is when the API received the event.
	ReceivedAt time.Time `json:"received_at"`
	// Data is the event's data, with its numbers written out in full, or nil
	// when it has none.
	Data map[string]any `json:"data"`
}

// PaginatedEventsResponse represents a page of events.
type PaginatedEventsResponse struct {
	Object     string            `json:"object"`
	Data       []Event           `json:"data"`
	Pagination ContactPagination `json:"pagination"`
}

// EventName represents a custom event name of the account: one that it has
// stored events of, one that it saved, or both.
type EventName struct {
	Object string `json:"object"`
	// Name is the event name.
	Name string `json:"name"`
	// Fields gives the typed fields of the name's events their types.
	Fields common.EventNameFields `json:"fields"`
	// LastEventOn is the day, in UTC, of the name's last event, such as
	// "2026-12-08". It is nil for a saved name that has had no event, or
	// whose last event is no longer kept. The day stays when the delete of a
	// contact removes the event.
	LastEventOn *string `json:"last_event_on"`
}

// EventNamesResponse represents all the custom event names of the account.
type EventNamesResponse struct {
	Object string      `json:"object"`
	Data   []EventName `json:"data"`
}
