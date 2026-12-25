package responses

import (
	"time"

	"github.com/google/uuid"
)

// Form represents a sign-up form: its draft, the link and the codes of the
// version that a website shows, and the status of its last publish. The
// fields that a create or an update writes (PageName, Name, Language,
// ListIDs, LetChoose, From, Content, Design, OptIn, Texts, Translations,
// UnsubscribePage, After and RedirectURL) are those of the draft, which
// visitors see after the next publish. URLs, EmbedCode and HTMLCode are those
// of the published version, and of the draft before the first publish.
// AhaSend sets the other fields. A field documented as nil is sent as null.
type Form struct {
	Object string    `json:"object"`
	ID     uuid.UUID `json:"id"`
	// PageName is the name of the form's page in its address on the
	// domain's own subscription host. A new form gets one from its name.
	PageName string `json:"page_name"`
	// Name is the name of the form, which only the account sees.
	Name string `json:"name"`
	// Language is the default language of the form, a code such as "en" or
	// "de". Content, Texts and UnsubscribePage.Texts are in it, and the texts
	// of the other languages are in Translations.
	Language string `json:"language"`
	// State is common.FormStateLive or common.FormStateOff.
	State string `json:"state"`
	// ListIDs are the lists that a sign-up joins, at most 50.
	ListIDs []uuid.UUID `json:"list_ids"`
	// LetChoose is whether the form shows its lists and people tick the ones
	// they want.
	LetChoose bool `json:"let_choose"`
	// From is the sender of the confirmation email.
	From FormSender `json:"from"`
	// Content is what people see on the form itself.
	Content FormContent `json:"content"`
	// Design is how the form and its pages look.
	Design FormDesign `json:"design"`
	// OptIn is common.OptInDouble or common.OptInSingle.
	OptIn string `json:"opt_in"`
	// SingleAcceptedBy is the name of the person, or the label of the API
	// key, that turned single opt-in on. It is empty for double opt-in.
	SingleAcceptedBy string `json:"single_accepted_by"`
	// SingleAcceptedAt is when single opt-in was turned on, nil for double
	// opt-in.
	SingleAcceptedAt *time.Time `json:"single_accepted_at"`
	// Texts are the texts of the steps after a sign-up.
	Texts FormTexts `json:"texts"`
	// Translations are the texts of the form's other languages, by language
	// code. They are at most nine, as a form has at most 10 languages.
	Translations map[string]FormTranslation `json:"translations"`
	// UnsubscribePage is the unsubscribe page of the form's lists.
	UnsubscribePage FormUnsubscribePage `json:"unsubscribe_page"`
	// After is what follows a sign-up: common.FormAfterMessage or
	// common.FormAfterRedirect.
	After string `json:"after"`
	// RedirectURL is the address that people go to after a sign-up, for
	// common.FormAfterRedirect.
	RedirectURL string `json:"redirect_url"`
	// URLs are the addresses of the form's page and of its embed script.
	URLs FormURLs `json:"urls"`
	// EmbedCode is the script that shows the form on a website.
	EmbedCode string `json:"embed_code"`
	// HTMLCode is the HTML of the form in its default language, which posts to
	// its page.
	HTMLCode string `json:"html_code"`
	// UnpublishedChanges is whether the draft has changes that are not
	// published. It is always true before the first publish.
	UnpublishedChanges bool `json:"unpublished_changes"`
	// PublishedAt is when the form was last published, nil before the first
	// publish.
	PublishedAt *time.Time `json:"published_at"`
	// Publish is the status of the last publish, or
	// common.FormPublishStatusBlocked for a form that an admin blocked. It is
	// nil when the last publish went through, there was none, or the form was
	// turned off since, and the form is not blocked.
	Publish *FormPublish `json:"publish"`
	// Signups is the number of sign-ups since the form was made.
	Signups int `json:"signups"`
	// Confirmations is the number of sign-ups that were confirmed.
	Confirmations int       `json:"confirmations"`
	CreatedAt     time.Time `json:"created_at"`
	// UpdatedAt is when the form was last changed.
	UpdatedAt time.Time `json:"updated_at"`
}

// FormSender is the sender of a form's confirmation email.
type FormSender struct {
	// Email is on a verified domain of the account, and sets the form's
	// domain.
	Email string `json:"email"`
	Name  string `json:"name"`
}

// FormContent is what people see on a form itself.
type FormContent struct {
	// ShowLogo is whether the form shows the logo of the design.
	ShowLogo bool `json:"show_logo"`
	// Overline is the short text above the heading.
	Overline string `json:"overline"`
	Heading  string `json:"heading"`
	// Text is the text below the heading.
	Text string `json:"text"`
	// Fields are the fields of the form, in order, at most 10. The email
	// address field is always one of them.
	Fields []FormField `json:"fields"`
	// Button is the text of the button.
	Button string `json:"button"`
	// Consent is the consent text that the form shows and that a consent
	// record keeps.
	Consent string `json:"consent"`
	// ConsentBox is whether people tick a box to agree to the consent text.
	ConsentBox bool `json:"consent_box"`
	// PrivacyURL is the link to the privacy policy, which a publish needs.
	PrivacyURL string `json:"privacy_url"`
	// Notes is the small text below the button.
	Notes string `json:"notes"`
	// Footer holds the links at the foot of the page, at most 10.
	Footer []FormFooterLink `json:"footer"`
}

// FormField is a field of a form. A FormField converts to a
// requests.FormFieldInput, so the fields that GetForm returns can be sent
// back with a change: requests.FormFieldInput(field).
type FormField struct {
	// Source is where the answer goes, one of the common.FormFieldSource
	// constants.
	Source string `json:"source"`
	// Key is the key of the contact field, for
	// common.FormFieldSourceContactField only.
	Key         string `json:"key,omitempty"`
	Label       string `json:"label"`
	Placeholder string `json:"placeholder"`
	// Type is how the field asks, one of the common.FormFieldType constants.
	Type string `json:"type"`
	// Required is whether the field must be filled in. The email address is
	// always required.
	Required bool `json:"required"`
	// Options are the choices of a common.FormFieldTypeSelect field.
	Options []string `json:"options"`
}

// FormFooterLink is a link at the foot of a form's page. It converts to a
// requests.FormFooterLinkInput.
type FormFooterLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// FormDesign is how a form and its pages look. Colors are "#rrggbb".
type FormDesign struct {
	// Background is the color of the page.
	Background string `json:"background"`
	// Image is the address in the account's media library of the picture of
	// the page, nil for none. A picture that was deleted from the media
	// library is nil here, but the draft keeps it, and each update and
	// publish refuses it until an update names another picture or removes
	// it.
	Image *string `json:"image"`
	// ImagePlace is common.FormImagePlaceBehind or
	// common.FormImagePlaceBeside.
	ImagePlace string `json:"image_place"`
	// ImageShade is how much the background color covers the picture behind
	// the form, in percent, from 0 to 90.
	ImageShade int `json:"image_shade"`
	// Logo is the address in the account's media library of the logo, nil
	// for none, kept as Image is.
	Logo *string `json:"logo"`
	// Card is whether the form is on a card.
	Card      bool   `json:"card"`
	CardColor string `json:"card_color"`
	// Text is the color of the text.
	Text string `json:"text"`
	// Accent is the color of the links and of the focus.
	Accent string `json:"accent"`
	// Button is the color of the button.
	Button          string `json:"button"`
	ButtonText      string `json:"button_text"`
	FieldBackground string `json:"field_background"`
	FieldBorder     string `json:"field_border"`
	// HeadingFont is the key of the font of the heading. A page in a language
	// whose letters the font does not have shows Inter in its place.
	HeadingFont string `json:"heading_font"`
	// BodyFont is the key of the font of the other texts, with the same rule
	// for a language whose letters it does not have.
	BodyFont string `json:"body_font"`
	// HeadingSize is one of the common.FormSize constants.
	HeadingSize string `json:"heading_size"`
	// LogoSize is one of the common.FormSize constants.
	LogoSize string `json:"logo_size"`
	// Align is common.FormAlignCenter or common.FormAlignLeft.
	Align string `json:"align"`
	// Corners is the radius of the corners, in pixels, from 0 to 28.
	Corners int `json:"corners"`
	// ButtonPlace is where the button is next to the email address field,
	// one of the common.FormButtonPlace constants.
	ButtonPlace string `json:"button_place"`
	// EmbedLayout is common.FormEmbedLayoutFull or
	// common.FormEmbedLayoutCompact.
	EmbedLayout string `json:"embed_layout"`
	// EmbedClear is whether an embed has no background of its own.
	EmbedClear bool `json:"embed_clear"`
}

// FormTexts are the texts of the steps after a sign-up.
type FormTexts struct {
	// InboxHeading and InboxText are on the page that asks people to
	// confirm in their inbox.
	InboxHeading string `json:"inbox_heading"`
	InboxText    string `json:"inbox_text"`
	// EmailSubject, EmailText and EmailButton are of the confirmation
	// email.
	EmailSubject string `json:"email_subject"`
	EmailText    string `json:"email_text"`
	EmailButton  string `json:"email_button"`
	// ThanksHeading and ThanksText are on the thank-you page.
	ThanksHeading string `json:"thanks_heading"`
	ThanksText    string `json:"thanks_text"`
}

// FormTranslation are the texts of a form in one of its other languages, as
// the default language has them in Content, Texts and UnsubscribePage.
type FormTranslation struct {
	Content         FormTranslationContent         `json:"content"`
	Texts           FormTexts                      `json:"texts"`
	UnsubscribePage FormTranslationUnsubscribePage `json:"unsubscribe_page"`
}

// FormTranslationContent are the texts of a form itself in one language. The
// other parts of the content, such as the choices of a field and the links,
// are the same in every language. Each text is as on FormContent.
type FormTranslationContent struct {
	Overline string `json:"overline"`
	Heading  string `json:"heading"`
	Text     string `json:"text"`
	Button   string `json:"button"`
	Consent  string `json:"consent"`
	Notes    string `json:"notes"`
	// Fields are the texts of each field of the form, by field:
	// common.FormFieldSourceEmail, common.FormFieldSourceFirstName,
	// common.FormFieldSourceLastName, or "field_" and the key of a contact
	// field, such as "field_city".
	Fields map[string]FormFieldTexts `json:"fields"`
}

// FormFieldTexts are the texts of a form's field in one language.
type FormFieldTexts struct {
	Label       string `json:"label"`
	Placeholder string `json:"placeholder"`
}

// FormUnsubscribePage is the unsubscribe page of a form's lists: the switch,
// and the texts of the page that the form changes.
type FormUnsubscribePage struct {
	// Enabled is whether the unsubscribe page of the form's lists shows the
	// form's design, footer links and texts, once a publish puts it online. A
	// list uses the page of one form: of the forms whose published version has
	// Enabled on and has the list, the one that put it online first. A new
	// form has it off.
	Enabled bool `json:"enabled"`
	// Texts are the texts that the form changes in its default language, by
	// the common.FormUnsubscribeText constants. A text that is not in the map
	// is that of the account's default unsubscribe page. An empty
	// common.FormUnsubscribeTextOverline or common.FormUnsubscribeTextNote
	// hides its line.
	Texts map[string]string `json:"texts"`
}

// FormTranslationUnsubscribePage are the texts of the unsubscribe page in one
// of the form's other languages. Enabled of the form's FormUnsubscribePage is
// for every language.
type FormTranslationUnsubscribePage struct {
	// Texts are as on FormUnsubscribePage, in this language.
	Texts map[string]string `json:"texts"`
}

// FormURLs are the addresses of a form's page and of its embed script.
type FormURLs struct {
	Page        string `json:"page"`
	EmbedScript string `json:"embed_script"`
}

// FormPublish is the status of a form's last publish, or
// common.FormPublishStatusBlocked, with the text that the dashboard's editor
// shows about it. The text never says what a check found.
type FormPublish struct {
	// Status is one of the common.FormPublishStatus constants.
	Status  string `json:"status"`
	Message string `json:"message"`
}

// PaginatedFormsResponse represents a page of forms.
type PaginatedFormsResponse struct {
	Object     string            `json:"object"`
	Data       []Form            `json:"data"`
	Pagination ContactPagination `json:"pagination"`
}

// FormSignup represents a sign-up of a form: a person who sent the form, or a
// contact that the API added to a list with double opt-in, whose confirmation
// email the form gives.
type FormSignup struct {
	Object string `json:"object"`
	// ID is also the ID of the sign-up's consent record, which it has once it
	// is not waiting.
	ID     uuid.UUID `json:"id"`
	FormID uuid.UUID `json:"form_id"`
	// Source is common.FormSignupSourceForm or common.FormSignupSourceAPI.
	Source string `json:"source"`
	// Status is one of the common.FormSignupStatus constants.
	Status string `json:"status"`
	// Email is the address at the time of the sign-up.
	Email string `json:"email"`
	// ContactID is the contact who joined. For a sign-up with the form it is
	// nil while the sign-up is waiting, also when a contact has the address.
	// For a sign-up of the API it is the contact that was added. It stays
	// after the contact is deleted.
	ContactID *uuid.UUID `json:"contact_id"`
	// PageURL is the page where the person signed up. It is nil for a sign-up of
	// the API, and when the person's browser did not name the page.
	PageURL *string `json:"page_url"`
	// SignedUpAt is when the person signed up, or was added through the API.
	SignedUpAt time.Time `json:"signed_up_at"`
	// ConfirmedAt is when the person confirmed. It is nil while the sign-up is
	// waiting, and when they joined at once with single opt-in.
	ConfirmedAt *time.Time `json:"confirmed_at"`
	// ExpiresAt is when a waiting sign-up is deleted if nobody confirms it, 21
	// days after the sign-up, nil for the others.
	ExpiresAt *time.Time `json:"expires_at"`
	// Sandbox is whether the confirmation emails go to the sandbox, as those
	// of an API key whose sending mode is sandbox do. Such a sign-up is not
	// counted in Signups and Confirmations of the form.
	Sandbox bool `json:"sandbox"`
	// LastConfirmationEmail is the last confirmation email of the sign-up, nil
	// without one, as with single opt-in.
	LastConfirmationEmail *FormSignupEmail `json:"last_confirmation_email"`
}

// FormSignupEmail is the last confirmation email of a sign-up.
type FormSignupEmail struct {
	// Status is one of the common.FormSignupEmailStatus constants.
	Status string `json:"status"`
	// Reason is why the email failed, nil without a reason. A queued email can
	// have one too: that of a try that failed and is made again.
	Reason *string `json:"reason"`
	// MessageID is the message of the email, for GetMessage. It is set just
	// before the email goes out, so GetMessage can answer 404, as it does once
	// the message log no longer has the message. It is nil until then, so also
	// for an email that failed earlier, such as one to a suppressed address.
	MessageID *uuid.UUID `json:"message_id"`
	// SentAt is when the email went out, nil until then.
	SentAt *time.Time `json:"sent_at"`
}

// PaginatedFormSignupsResponse represents a page of the sign-ups of a form.
type PaginatedFormSignupsResponse struct {
	Object     string            `json:"object"`
	Data       []FormSignup      `json:"data"`
	Pagination ContactPagination `json:"pagination"`
}
