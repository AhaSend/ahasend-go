package requests

import (
	"time"

	"github.com/google/uuid"
)

// GetConsentRecordsParams represents the filters and pagination cursors
// accepted by the consent records endpoint. The filters go together: a record
// has all that they name. An ID that the account does not have gives an empty
// page, and the API refuses an ID of zeros only with a 400. A nil ID filters
// nothing, so check an ID from an answer that can be nil, such as ContactID of
// a waiting responses.FormSignup, before you pass it on: without a filter, the
// request reads the records of the whole account. After and Before cannot be
// combined.
type GetConsentRecordsParams struct {
	Limit  *int32
	After  *string
	Before *string
	// Email finds the records of one whole address. It is trimmed and
	// lowercased before it is compared, and "" filters nothing.
	Email *string
	// ContactID finds the records of one contact, also those from before the
	// contact got another address, and those of a deleted contact.
	ContactID *uuid.UUID
	// ListID finds the records that have this list, also when the consent for
	// it ended.
	ListID *uuid.UUID
	// FormID finds the records of one form.
	FormID *uuid.UUID
	// FromTime is the earliest time of the sign-up (CreatedAt), included. A
	// confirmation does not change that time, and a person can confirm for 21
	// days, so to read only the new records, go back 21 days before your last
	// read and leave out the records that you have.
	FromTime *time.Time
	// ToTime is the latest time of the sign-up (CreatedAt), included.
	ToTime *time.Time
}
