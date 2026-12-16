package requests

import (
	"time"

	"github.com/google/uuid"
)

// Membership subscription statuses. Every status can be read and filtered on;
// only confirmed, unconfirmed, and unsubscribed can be written. complained is
// the mailbox provider's verdict, and a membership holding it cannot be changed.
const (
	ListContactStatusUnconfirmed  = "unconfirmed"
	ListContactStatusConfirmed    = "confirmed"
	ListContactStatusUnsubscribed = "unsubscribed"
	ListContactStatusComplained   = "complained"
)

// CreateListRequest represents a request to create a contact list. An omitted
// description stores an empty one, and omitted tags store an empty array.
type CreateListRequest struct {
	Name        string   `json:"name"`
	Description *string  `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	// OptIn is common.OptInSingle or common.OptInDouble. Nil stores single.
	// A double opt-in list needs FormID.
	OptIn *string `json:"opt_in,omitempty"`
	// FormID is a live sign-up form of the account, for a double opt-in
	// list. A form on a single opt-in list, or double opt-in without a form,
	// is a 400; a form that the account does not have, or a deleted one, is
	// a 400, and one that is not live a 409.
	FormID *uuid.UUID `json:"form_id,omitempty"`
}

// UpdateListRequest represents a partial update to a contact list. A nil
// field is omitted and leaves the stored value unchanged. A pointer to ""
// clears the description, and a pointer to an empty slice clears the tags;
// a non-empty slice replaces them.
type UpdateListRequest struct {
	Name        *string   `json:"name,omitempty"`
	Description *string   `json:"description,omitempty"`
	Tags        *[]string `json:"tags,omitempty"`
	// OptIn is common.OptInSingle or common.OptInDouble. A change to single
	// clears the form. Double opt-in without a form, from this request or
	// stored on the list, is a 400.
	OptIn *string `json:"opt_in,omitempty"`
	// FormID names the form of a double opt-in list. A form on a single
	// opt-in list is a 400, also when single is the stored value; a form
	// that the account does not have, or a deleted one, is a 400, and one
	// that is not live a 409. The form is checked only when the request
	// changes OptIn or FormID, so a list whose form an admin turned off can
	// still get a new name. To drop the form, set OptIn to single.
	FormID *uuid.UUID `json:"form_id,omitempty"`
}

// UpsertListContactRequest adds a contact to a list or updates its membership.
// A nil SubscriptionStatus names no status: a new membership is confirmed on
// a single opt-in list and unconfirmed on a double opt-in list, and an
// existing one keeps its status. complained cannot be written. On a double
// opt-in list, a nil or unconfirmed status can send a confirmation email;
// "Lists" in the README gives the rules.
type UpsertListContactRequest struct {
	SubscriptionStatus *string `json:"subscription_status,omitempty"`
	// Consent is your own proof that the person agreed, for a request whose
	// SubscriptionStatus is confirmed; with another status the API refuses
	// it with 400. It becomes a consent record of the list when the
	// membership is confirmed after the write. A Consent for a contact who
	// unsubscribed from everything is a 409.
	Consent *ListContactConsent `json:"consent,omitempty"`
}

// ListContactConsent is your own proof that a person agreed to get email
// from a list. The same contact, list, time and text make one consent
// record, and a repeat answers with its ID.
type ListContactConsent struct {
	// GivenAt is when the person agreed: from 2000-01-01T00:00:00Z to one
	// minute after the time of the request.
	GivenAt time.Time `json:"given_at"`
	// Text is the exact text that the person agreed to, 1 to 5,000
	// characters without NUL characters. A text of only spaces is refused.
	Text string `json:"text"`
	// PageURL is the http or https address, at most 2,000 characters, of the
	// page where the person agreed.
	PageURL *string `json:"page_url,omitempty"`
	// IP is the IPv4 or IPv6 address from which the person agreed.
	IP *string `json:"ip,omitempty"`
}

// BatchAddListContactInput names one existing contact by exactly one of Email
// or ID. An entry naming neither or both is reported invalid in the response.
type BatchAddListContactInput struct {
	Email *string    `json:"email,omitempty"`
	ID    *uuid.UUID `json:"id,omitempty"`
	// SubscriptionStatus is the status of a new membership: confirmed,
	// unconfirmed or unsubscribed. Nil names none, which is confirmed on a
	// single opt-in list and unconfirmed on a double opt-in list. An existing
	// membership never changes. On a double opt-in list, a nil or unconfirmed
	// status can send a confirmation email; "Lists" in the README gives the
	// rules.
	SubscriptionStatus *string `json:"subscription_status,omitempty"`
	// Consent is your own proof that the person agreed, as on
	// UpsertListContactRequest. An entry with a Consent that is wrong, that
	// stands beside another status than confirmed, or that is for a contact
	// who unsubscribed from everything, is reported invalid.
	Consent *ListContactConsent `json:"consent,omitempty"`
}

// BatchAddListContactsRequest adds up to 1,000 existing contacts to one list.
type BatchAddListContactsRequest struct {
	Data []BatchAddListContactInput `json:"data"`
}

// GetListsParams represents the filters and pagination cursors accepted by
// the lists endpoint.
type GetListsParams struct {
	Limit  *int32
	After  *string
	Before *string
	Name   *string
}

// GetListContactsParams represents the filters and pagination cursors
// accepted by the list members endpoint. IncludeContacts embeds each whole
// contact and additionally requires the contacts:read scope.
type GetListContactsParams struct {
	Limit              *int32
	After              *string
	Before             *string
	SubscriptionStatus *string
	Email              *string
	IncludeContacts    *bool
}

// GetContactListsParams represents the filters and pagination cursors
// accepted by the contact's lists endpoint.
type GetContactListsParams struct {
	Limit              *int32
	After              *string
	Before             *string
	SubscriptionStatus *string
}
