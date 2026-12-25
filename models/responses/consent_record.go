package responses

import (
	"time"

	"github.com/google/uuid"
)

// ConsentRecord represents the proof that a person agreed to get email. A
// value that the source does not give is nil, such as SignupIP when the API
// added the contact with a confirmation email.
type ConsentRecord struct {
	Object string    `json:"object"`
	ID     uuid.UUID `json:"id"`
	// Source is one of the common.ConsentRecordSource constants.
	Source string `json:"source"`
	// FormID is the form whose consent text and email were used, nil for
	// your own proof.
	FormID *uuid.UUID `json:"form_id"`
	// FormName is the name of the form at the time of the sign-up.
	FormName *string `json:"form_name"`
	// ContactID is the contact who joined.
	ContactID *uuid.UUID `json:"contact_id"`
	// ContactExists is whether the contact is still in the account. A
	// record stays when its contact is deleted.
	ContactExists bool `json:"contact_exists"`
	// Email is the address at the time of the sign-up.
	Email string `json:"email"`
	// Language is the language of the texts that the person saw, or of the
	// contact for your own proof. It is empty when it is not known.
	Language string `json:"language"`
	// ConsentText is the exact consent text that the person agreed to.
	ConsentText string `json:"consent_text"`
	// ConsentBox is whether the person ticked a box to agree.
	ConsentBox bool `json:"consent_box"`
	// PageURL is the page where the person signed up.
	PageURL *string `json:"page_url"`
	// SignedUpAt is when the person signed up, or agreed for your own proof.
	SignedUpAt time.Time `json:"signed_up_at"`
	// SignupIP is the IP address of the sign-up.
	SignupIP *string `json:"signup_ip"`
	// ConfirmationEmail is the confirmation email as it was sent, nil for a
	// record without one.
	ConfirmationEmail *ConsentRecordEmail `json:"confirmation_email"`
	// ConfirmedAt is when the person confirmed, or agreed for your own proof.
	// It is nil when they joined at once with single opt-in.
	ConfirmedAt *time.Time `json:"confirmed_at"`
	// ConfirmedIP is the IP address of the confirmation.
	ConfirmedIP *string `json:"confirmed_ip"`
	// Lists are the lists of the record, each with the end of its consent.
	Lists []ConsentRecordList `json:"lists"`
	// KeptUntil is the last day, in UTC, on which the record is kept, such as
	// "2029-12-31": the end of the third year after the year in which the
	// consent ended for its last list. It is nil while the consent holds for
	// a list.
	KeptUntil *string `json:"kept_until"`
	// CreatedAt is when the sign-up was stored, or your own proof. A
	// confirmation does not change it, so a record can be up to 21 days older
	// than the confirmation that made it.
	CreatedAt time.Time `json:"created_at"`
}

// ConsentRecordEmail is the confirmation email of a record as it was sent.
type ConsentRecordEmail struct {
	FromEmail string `json:"from_email"`
	// FromName is empty for none.
	FromName string `json:"from_name"`
	Subject  string `json:"subject"`
	// Text is the text part, with the person's confirm link replaced.
	Text string `json:"text"`
	// SentAt holds when the email went out: the first send, and each send
	// that the person asked for with "send again" on the page after a
	// sign-up of a form. When no send is known to have gone out, it holds
	// one time instead: when the first send was first tried, or when it was
	// queued if it was never tried. It is empty for a record with no send.
	SentAt []time.Time `json:"sent_at"`
}

// ConsentRecordList is one list of a consent record.
type ConsentRecordList struct {
	ListID uuid.UUID `json:"list_id"`
	// ListName is the name of the list at the time of the sign-up.
	ListName string `json:"list_name"`
	// EndedAt is when the consent for this list ended, nil while it holds.
	EndedAt *time.Time `json:"ended_at"`
	// EndReason is one of the common.ConsentEndReason constants, nil while
	// the consent holds.
	EndReason *string `json:"end_reason"`
}

// PaginatedConsentRecordsResponse represents a page of consent records.
type PaginatedConsentRecordsResponse struct {
	Object     string            `json:"object"`
	Data       []ConsentRecord   `json:"data"`
	Pagination ContactPagination `json:"pagination"`
}
