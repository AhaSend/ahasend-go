package common

// Opt-in modes of a list and of a sign-up form.
//
//   - OptInSingle: a list adds a contact through the API as confirmed when no
//     status is named; a form adds people at once, without a confirmation
//     email. A form can turn it on only on a paid plan.
//   - OptInDouble: a list adds a contact through the API as unconfirmed and
//     sends the confirmation email of its form; a form sends a confirmation
//     email after each sign-up.
const (
	OptInSingle = "single"
	OptInDouble = "double"
)

// Form states. Only a publish, a turn on or off and an admin's block change
// the state.
//
//   - FormStateLive: the form shows its published version.
//   - FormStateOff: the form's page and embed say that sign-ups are closed.
const (
	FormStateOff  = "off"
	FormStateLive = "live"
)

// Form field sources: where the answer of a field goes. A field with the
// source FormFieldSourceContactField names the key of a contact field.
const (
	FormFieldSourceEmail        = "email"
	FormFieldSourceFirstName    = "first_name"
	FormFieldSourceLastName     = "last_name"
	FormFieldSourceContactField = "contact_field"
)

// Form field types: how a field asks. FormFieldTypeSelect shows the field's
// options as a list of choices. FormFieldTypeNumber, FormFieldTypeBoolean
// and FormFieldTypeDate follow from the type of the contact field.
const (
	FormFieldTypeText    = "text"
	FormFieldTypeSelect  = "select"
	FormFieldTypeNumber  = "number"
	FormFieldTypeBoolean = "boolean"
	FormFieldTypeDate    = "date"
)

// What follows a sign-up: the thank-you text, or a redirect to the form's
// redirect URL.
const (
	FormAfterMessage  = "message"
	FormAfterRedirect = "redirect"
)

// Form publish statuses, and FormPublishStatusBlocked for a form that an
// admin blocked.
//
//   - FormPublishStatusPublishing: the content check runs.
//   - FormPublishStatusFailed: the form did not pass the content check.
//   - FormPublishStatusNotRun: the content check could not run.
//   - FormPublishStatusChanged: the form changed while it was checked, so
//     nothing went online.
//   - FormPublishStatusBlocked: an admin blocked the form; it can't be
//     published or turned on.
const (
	FormPublishStatusPublishing = "publishing"
	FormPublishStatusFailed     = "failed"
	FormPublishStatusNotRun     = "not_run"
	FormPublishStatusChanged    = "changed"
	FormPublishStatusBlocked    = "blocked"
)

// Keys of the texts of a form's unsubscribe page. Only
// FormUnsubscribeTextOverline and FormUnsubscribeTextNote can be empty, which
// hides their line.
//
//   - FormUnsubscribeTextOverline: the short line above the heading, where
//     "{list}" shows the name of the list.
//   - FormUnsubscribeTextHeading: the heading of the page.
//   - FormUnsubscribeTextButton: the unsubscribe button.
//   - FormUnsubscribeTextNote: the line under the button.
//   - FormUnsubscribeTextEverything: the link that unsubscribes from
//     everything.
//   - FormUnsubscribeTextChoicesLine: the line above the lists.
//   - FormUnsubscribeTextSave: the button that saves the choice of lists.
//   - FormUnsubscribeTextDone: the heading after an unsubscribe.
const (
	FormUnsubscribeTextOverline    = "overline"
	FormUnsubscribeTextHeading     = "heading"
	FormUnsubscribeTextButton      = "button"
	FormUnsubscribeTextNote        = "note"
	FormUnsubscribeTextEverything  = "everything"
	FormUnsubscribeTextChoicesLine = "choices_line"
	FormUnsubscribeTextSave        = "save"
	FormUnsubscribeTextDone        = "done"
)

// Form sign-up sources: a person who sent the form, or a contact that the API
// added to a list with double opt-in.
const (
	FormSignupSourceForm = "form"
	FormSignupSourceAPI  = "api"
)

// Form sign-up statuses.
//
//   - FormSignupStatusWaiting: the person has not confirmed. The sign-up is
//     deleted after 21 days.
//   - FormSignupStatusJoined: the consent holds for a list of the sign-up. A
//     sign-up with single opt-in is joined at once.
//   - FormSignupStatusEnded: the consent ended for each list of the sign-up.
const (
	FormSignupStatusWaiting = "waiting"
	FormSignupStatusJoined  = "joined"
	FormSignupStatusEnded   = "ended"
)

// Statuses of the last confirmation email of a sign-up: it waits to go out,
// it went out, or it can't be sent.
const (
	FormSignupEmailStatusQueued = "queued"
	FormSignupEmailStatusSent   = "sent"
	FormSignupEmailStatusFailed = "failed"
)

// Where the picture of a form's page is: behind the form or beside it.
const (
	FormImagePlaceBehind = "behind"
	FormImagePlaceBeside = "beside"
)

// Sizes of a form's heading and logo.
const (
	FormSizeSmall  = "s"
	FormSizeMedium = "m"
	FormSizeLarge  = "l"
)

// How the texts of a form are aligned.
const (
	FormAlignCenter = "center"
	FormAlignLeft   = "left"
)

// Where the button of a form is next to the email address field.
const (
	FormButtonPlaceInside = "inside"
	FormButtonPlaceBeside = "beside"
	FormButtonPlaceBelow  = "below"
)

// Layouts of a form in an embed.
const (
	FormEmbedLayoutFull    = "full"
	FormEmbedLayoutCompact = "compact"
)
