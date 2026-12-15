package common

// Consent record sources: how the person joined.
//
//   - ConsentRecordSourceForm: a sign-up form.
//   - ConsentRecordSourceAPI: an add through the API, with a confirmation
//     email or with your own proof.
//   - ConsentRecordSourcePreferencePage: the person chose a list on the page
//     of their lists.
const (
	ConsentRecordSourceForm           = "form"
	ConsentRecordSourceAPI            = "api"
	ConsentRecordSourcePreferencePage = "preference_page"
)

// How the consent for a list of a record ended: an unsubscribe from the list
// or from everything, a spam report, a change back to unconfirmed, a removal
// from the list, or the delete of the contact or of the list.
const (
	ConsentEndReasonUnsubscribed   = "unsubscribed"
	ConsentEndReasonComplained     = "complained"
	ConsentEndReasonUnconfirmed    = "unconfirmed"
	ConsentEndReasonRemoved        = "removed"
	ConsentEndReasonContactDeleted = "contact_deleted"
	ConsentEndReasonListDeleted    = "list_deleted"
)
