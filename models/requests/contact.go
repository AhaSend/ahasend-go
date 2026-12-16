package requests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

// CreateContactRequest represents a request to create an account-global contact.
// Attribute keys are the account's contact fields, which the dashboard and
// ContactFieldsAPI manage.
//
// Language is the contact's language: a language tag such as "de" or "de-AT",
// or the English or native name of a language such as "German" or "Deutsch".
// The API stores the base language code, "de". Nil or "" gives the contact no
// language. Attributes["language"] is another name for Language; when both are
// set, they must give the same language.
type CreateContactRequest struct {
	Email string `json:"email"`
	// ExternalID is your own ID for the contact, unique in the account, at
	// most 255 characters. Nil or "" creates the contact without one. An ID
	// that another contact has returns 409.
	ExternalID   *string        `json:"external_id,omitempty"`
	FirstName    *string        `json:"first_name,omitempty"`
	LastName     *string        `json:"last_name,omitempty"`
	Language     *string        `json:"language,omitempty"`
	Status       *string        `json:"status,omitempty"`
	StatusReason *string        `json:"status_reason,omitempty"`
	Unsubscribed *bool          `json:"unsubscribed,omitempty"`
	Attributes   map[string]any `json:"attributes,omitempty"`
}

// Validate rejects null create attributes. Null attribute values have mutation
// semantics only for update and batch requests.
func (r CreateContactRequest) Validate() error {
	for key, value := range r.Attributes {
		encoded, err := json.Marshal(value)
		if err == nil && bytes.Equal(bytes.TrimSpace(encoded), []byte("null")) {
			return fmt.Errorf("attribute %q must not be null", key)
		}
	}

	return nil
}

// UpdateContactRequest represents a partial update to a contact. A nil field
// is omitted and leaves the stored value unchanged, apart from StatusReason;
// a pointer to "" clears a string field, and Unsubscribed set to false
// resubscribes the contact. A nil attribute value removes that attribute from
// the contact. Language takes the values of CreateContactRequest.Language.
type UpdateContactRequest struct {
	Email *string `json:"email,omitempty"`
	// ExternalID is your own ID for the contact, unique in the account, at
	// most 255 characters. Nil leaves it as it is, and a pointer to ""
	// removes it. An ID that another contact has returns 409.
	ExternalID *string `json:"external_id,omitempty"`
	FirstName  *string `json:"first_name,omitempty"`
	LastName   *string `json:"last_name,omitempty"`
	Language   *string `json:"language,omitempty"`
	Status     *string `json:"status,omitempty"`
	// StatusReason is why the contact has its status. Nil leaves it as it
	// is, except when Status is set and changes the contact's status or the
	// stored reason is one of AhaSend's email validation: the reason is then
	// empty.
	StatusReason *string        `json:"status_reason,omitempty"`
	Unsubscribed *bool          `json:"unsubscribed,omitempty"`
	Attributes   map[string]any `json:"attributes,omitempty"`
}

// BatchUpsertContactInput represents one contact in a batch upsert. A nil
// attribute value removes that attribute when the contact already exists.
// Language takes the values of CreateContactRequest.Language: nil leaves the
// language of an existing contact unchanged and gives a new contact none, and
// "" removes it.
type BatchUpsertContactInput struct {
	Email string `json:"email"`
	// ExternalID is your own ID for the contact, unique in the account, at
	// most 255 characters. Nil leaves it as it is and gives a new contact
	// none, and "" removes it. The input fails when another contact has the
	// ID, or another input of the batch has it too.
	ExternalID *string `json:"external_id,omitempty"`
	FirstName  *string `json:"first_name,omitempty"`
	LastName   *string `json:"last_name,omitempty"`
	Language   *string `json:"language,omitempty"`
	Status     *string `json:"status,omitempty"`
	// StatusReason is why the contact has its status. For a contact that
	// exists, nil leaves it as it is, except when Status is set and changes
	// the contact's status or the stored reason is one of AhaSend's email
	// validation: the reason is then empty.
	StatusReason *string        `json:"status_reason,omitempty"`
	Unsubscribed *bool          `json:"unsubscribed,omitempty"`
	Attributes   map[string]any `json:"attributes,omitempty"`
}

// BatchUpsertContactsRequest represents a synchronous batch upsert request.
type BatchUpsertContactsRequest struct {
	Data []BatchUpsertContactInput `json:"data"`
}

// GetContactsParams represents the filters and pagination cursors accepted by
// the contacts list endpoint.
type GetContactsParams struct {
	Limit  *int32
	After  *string
	Before *string
	Email  *string
	// ExternalID is an exact external ID filter.
	ExternalID *string
	Status     *string
	Subscribed *bool
	FromTime   *time.Time
	ToTime     *time.Time
}
