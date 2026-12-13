package common

import "encoding/json"

// EventNameFields gives the fields of an event's data their types, by field
// name. A field is a key of the data itself, not of an object in it. Each
// type is one of the EventFieldType constants.
//
// When an event of the name comes, the value of each field with a type is
// stored as that type:
//
//   - EventFieldTypeString takes text, a number, true or false, and stores
//     text.
//   - EventFieldTypeNumber takes a number, or text that is a JSON number such
//     as "12.50", and stores a number.
//   - EventFieldTypeBoolean takes true, false, 1 or 0, or one of them as text
//     in any letter case such as "True", and stores true or false.
//   - EventFieldTypeDate takes a day such as "2026-12-08", and stores it as it
//     is, or an RFC 3339 time with its offset, and stores it in UTC.
//
// The API refuses an event with any other value in such a field. A field
// that is missing or null, and a field without a type, is stored as it is.
type EventNameFields map[string]string

// MarshalJSON writes the fields as a JSON object, and a nil map as {}, which
// saves the name without types.
func (f EventNameFields) MarshalJSON() ([]byte, error) {
	if f == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(map[string]string(f))
}

// Event field types, the values of EventNameFields.
const (
	EventFieldTypeString  = "string"
	EventFieldTypeNumber  = "number"
	EventFieldTypeBoolean = "boolean"
	EventFieldTypeDate    = "date"
)

// Event sources.
//
//   - EventSourceAPI: a custom event sent through the API.
//   - EventSourceSystem: one of AhaSend's own contact events, such as
//     "contact.created", which an account with an automation stores.
const (
	EventSourceAPI    = "api"
	EventSourceSystem = "system"
)

// Outcomes of one event of a batch.
//
//   - EventOutcomeStored: the event was stored and went to the automations
//     that listen for it.
//   - EventOutcomeStoredNotDispatched: the event was stored only, as an event
//     that happened more than 72 hours ago is.
//   - EventOutcomeFailed: the event was not stored, for the result's reason.
const (
	EventOutcomeStored              = "stored"
	EventOutcomeStoredNotDispatched = "stored_not_dispatched"
	EventOutcomeFailed              = "failed"
)
