package requests

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// GetFormsParams represents the pagination cursors accepted by the forms
// endpoint. After and Before cannot be combined.
type GetFormsParams struct {
	Limit  *int32
	After  *string
	Before *string
}

// GetFormSignupsParams represents the filters and pagination cursors accepted
// by the sign-ups endpoint of a form. The filters go together: a sign-up has
// all that they name. After and Before cannot be combined.
type GetFormSignupsParams struct {
	Limit  *int32
	After  *string
	Before *string
	// Email finds the sign-ups of one whole address. It is trimmed and
	// lowercased before it is compared, and "" filters nothing.
	Email *string
	// Status is one of the common.FormSignupStatus constants, and "" filters
	// nothing.
	Status *string
	// FromTime is the earliest time of the sign-up (SignedUpAt), included. A
	// confirmation does not change that time, and a person can confirm for 21
	// days, so to read only what is new, go back 21 days before your last
	// read.
	FromTime *time.Time
	// ToTime is the latest time of the sign-up (SignedUpAt), included.
	ToTime *time.Time
}

// CreateFormRequest represents a new sign-up form. Name, ListIDs and From are
// required. The fields that the request leaves nil come from the account's
// default unsubscribe page and from AhaSend's texts in the form's language.
// The form is off and not published.
type CreateFormRequest struct {
	// PageName is the name of the form's page in its address on the domain's
	// own subscription host. Nil gives the form one from its name.
	PageName *string `json:"page_name,omitempty"`
	// Name is the name of the form, which only the account sees.
	Name string `json:"name"`
	// Language is the default language of the form, a code such as "en" or
	// "de". Content, Texts and UnsubscribePage.Texts are in it, and the texts
	// of the other languages are in Translations. Nil takes the default
	// language that the account's default unsubscribe page has online, or
	// English.
	Language *string `json:"language,omitempty"`
	// ListIDs are the lists that a sign-up joins, 1 to 50.
	ListIDs []uuid.UUID `json:"list_ids"`
	// LetChoose is whether the form shows its lists and people tick the ones
	// they want.
	LetChoose *bool `json:"let_choose,omitempty"`
	// From is the sender of the confirmation email, on a verified domain of
	// the account. It sets the form's domain.
	From FormSenderInput `json:"from"`
	// Content is what people see on the form itself.
	Content *FormContentInput `json:"content,omitempty"`
	// Design is how the form and its pages look.
	Design *FormDesignInput `json:"design,omitempty"`
	// OptIn is common.OptInDouble or common.OptInSingle. Single opt-in adds
	// people without a confirmation email, on a paid plan only: without one,
	// the API answers 403. With single opt-in, the request's API key turns it
	// on.
	OptIn *string `json:"opt_in,omitempty"`
	// Texts are the texts of the steps after a sign-up.
	Texts *FormTextsInput `json:"texts,omitempty"`
	// Translations are the other languages of the form, by language code. Each
	// one starts with the texts that FormTranslationInput describes, and the
	// texts that the request names take their place, so an empty
	// FormTranslationInput adds a language as it is. The default language is
	// refused here. A form has at most 10 languages.
	Translations map[string]FormTranslationInput `json:"translations,omitempty"`
	// UnsubscribePage is the unsubscribe page of the form's lists.
	UnsubscribePage *FormUnsubscribePageInput `json:"unsubscribe_page,omitempty"`
	// After is what follows a sign-up: common.FormAfterMessage or
	// common.FormAfterRedirect.
	After *string `json:"after,omitempty"`
	// RedirectURL is the address that people go to after a sign-up, for
	// common.FormAfterRedirect.
	RedirectURL *string `json:"redirect_url,omitempty"`
}

// UpdateFormRequest represents a change of a form's draft. Only the fields
// that are set are sent, and the others keep their stored values: a nil
// pointer or a nil slice is left out. A pointer to a value is sent, and a
// pointer to "" empties a text. A non-nil empty slice is sent and empties the
// array; an array is replaced as a whole. In From, Content, Design, Texts,
// UnsubscribePage and each language of Translations, each field changes on
// its own by the same rule, and Design.Image or Design.Logo pointing at ""
// removes the picture. Two maps send a nil as null: a nil language in
// Translations removes the language, and a nil text of an unsubscribe page
// takes the text back to that of the account's default unsubscribe page.
// Visitors see the change after the next publish. The fields are as on
// CreateFormRequest.
type UpdateFormRequest struct {
	PageName *string `json:"page_name,omitempty"`
	Name     *string `json:"name,omitempty"`
	// Language makes a language of the form its default. A language that the
	// form lacks is first added with the texts that FormTranslationInput
	// describes, and the texts of the old default language move to
	// Translations. This comes before the other fields of the request, so
	// Content, Texts and UnsubscribePage.Texts change the texts of the new
	// default language.
	Language  *string           `json:"language,omitempty"`
	ListIDs   []uuid.UUID       `json:"list_ids,omitempty"`
	LetChoose *bool             `json:"let_choose,omitempty"`
	From      *FormSenderInput  `json:"from,omitempty"`
	Content   *FormContentInput `json:"content,omitempty"`
	Design    *FormDesignInput  `json:"design,omitempty"`
	// OptIn common.OptInSingle turns single opt-in on with the request's API
	// key, on a paid plan only: without one, the API answers 403. A form that
	// has single opt-in keeps who turned it on. common.OptInDouble drops who
	// turned single opt-in on, so a later single needs a paid plan again and
	// records the key of that request.
	OptIn *string         `json:"opt_in,omitempty"`
	Texts *FormTextsInput `json:"texts,omitempty"`
	// Translations changes the languages of the form other than the default,
	// by language code. A language changes the texts that it names, each on
	// its own. A language that the form lacks is added with AhaSend's texts in
	// place of those that it leaves out. A nil language is sent as null and
	// removes the language: map[string]*FormTranslationInput{"fr": nil}. A
	// language that the map does not name stays as it is.
	Translations    map[string]*FormTranslationInput `json:"translations,omitempty"`
	UnsubscribePage *FormUnsubscribePageInput        `json:"unsubscribe_page,omitempty"`
	After           *string                          `json:"after,omitempty"`
	RedirectURL     *string                          `json:"redirect_url,omitempty"`
}

// MarshalJSON sends ListIDs whenever it is not nil, also when it is empty.
func (r UpdateFormRequest) MarshalJSON() ([]byte, error) {
	// plain has the fields of UpdateFormRequest but not this method; the
	// field of wire takes the place of plain's field of the same JSON name.
	type plain UpdateFormRequest
	wire := struct {
		plain
		ListIDs *[]uuid.UUID `json:"list_ids,omitempty"`
	}{plain: plain(r), ListIDs: sentSlice(r.ListIDs)}
	return json.Marshal(wire)
}

// FormSenderInput is the sender of a form's confirmation email.
type FormSenderInput struct {
	// Email is on a verified domain of the account, and sets the form's
	// domain.
	Email *string `json:"email,omitempty"`
	Name  *string `json:"name,omitempty"`
}

// FormContentInput is what people see on a form itself. See
// responses.FormContent for each field.
type FormContentInput struct {
	ShowLogo *bool   `json:"show_logo,omitempty"`
	Overline *string `json:"overline,omitempty"`
	Heading  *string `json:"heading,omitempty"`
	Text     *string `json:"text,omitempty"`
	// Fields replace the form's fields as a whole, at most 10. The email
	// address field is always one of them.
	Fields     []FormFieldInput `json:"fields,omitempty"`
	Button     *string          `json:"button,omitempty"`
	Consent    *string          `json:"consent,omitempty"`
	ConsentBox *bool            `json:"consent_box,omitempty"`
	// PrivacyURL is the link to the privacy policy, which a publish needs.
	PrivacyURL *string `json:"privacy_url,omitempty"`
	Notes      *string `json:"notes,omitempty"`
	// Footer replaces the links at the foot of the page as a whole, at most
	// 10. A non-nil empty slice removes them all.
	Footer []FormFooterLinkInput `json:"footer,omitempty"`
}

// MarshalJSON sends Fields and Footer whenever they are not nil, also when
// they are empty.
func (c FormContentInput) MarshalJSON() ([]byte, error) {
	// plain has the fields of FormContentInput but not this method; the
	// fields of wire take the place of plain's fields of the same JSON names.
	type plain FormContentInput
	wire := struct {
		plain
		Fields *[]FormFieldInput      `json:"fields,omitempty"`
		Footer *[]FormFooterLinkInput `json:"footer,omitempty"`
	}{plain: plain(c), Fields: sentSlice(c.Fields), Footer: sentSlice(c.Footer)}
	return json.Marshal(wire)
}

// FormFieldInput is a field of a form. A property left empty is left out,
// which the API reads as empty. A responses.FormField converts to it:
// requests.FormFieldInput(field).
type FormFieldInput struct {
	// Source is where the answer goes, one of the common.FormFieldSource
	// constants.
	Source string `json:"source,omitempty"`
	// Key is the key of the contact field, for
	// common.FormFieldSourceContactField only.
	Key         string `json:"key,omitempty"`
	Label       string `json:"label,omitempty"`
	Placeholder string `json:"placeholder,omitempty"`
	// Type is how the field asks, one of the common.FormFieldType constants.
	Type string `json:"type,omitempty"`
	// Required is whether the field must be filled in. The email address is
	// always required.
	Required bool `json:"required,omitempty"`
	// Options are the choices of a common.FormFieldTypeSelect field, at most
	// 50.
	Options []string `json:"options,omitempty"`
}

// FormFooterLinkInput is a link at the foot of a form's page. A
// responses.FormFooterLink converts to it.
type FormFooterLinkInput struct {
	Label string `json:"label,omitempty"`
	URL   string `json:"url,omitempty"`
}

// FormDesignInput is how a form and its pages look. See responses.FormDesign
// for each field.
type FormDesignInput struct {
	Background *string `json:"background,omitempty"`
	// Image is the address in the account's media library of the picture of
	// the page. A pointer to "" removes the picture.
	Image      *string `json:"image,omitempty"`
	ImagePlace *string `json:"image_place,omitempty"`
	ImageShade *int    `json:"image_shade,omitempty"`
	// Logo is the address in the account's media library of the logo. A
	// pointer to "" removes the logo.
	Logo            *string `json:"logo,omitempty"`
	Card            *bool   `json:"card,omitempty"`
	CardColor       *string `json:"card_color,omitempty"`
	Text            *string `json:"text,omitempty"`
	Accent          *string `json:"accent,omitempty"`
	Button          *string `json:"button,omitempty"`
	ButtonText      *string `json:"button_text,omitempty"`
	FieldBackground *string `json:"field_background,omitempty"`
	FieldBorder     *string `json:"field_border,omitempty"`
	HeadingFont     *string `json:"heading_font,omitempty"`
	BodyFont        *string `json:"body_font,omitempty"`
	HeadingSize     *string `json:"heading_size,omitempty"`
	LogoSize        *string `json:"logo_size,omitempty"`
	Align           *string `json:"align,omitempty"`
	Corners         *int    `json:"corners,omitempty"`
	ButtonPlace     *string `json:"button_place,omitempty"`
	EmbedLayout     *string `json:"embed_layout,omitempty"`
	EmbedClear      *bool   `json:"embed_clear,omitempty"`
}

// MarshalJSON sends an Image or Logo that points at "" as null, which removes
// the picture.
func (d FormDesignInput) MarshalJSON() ([]byte, error) {
	// plain has the fields of FormDesignInput but not this method; the
	// fields of wire take the place of plain's fields of the same JSON names.
	type plain FormDesignInput
	wire := struct {
		plain
		Image json.RawMessage `json:"image,omitempty"`
		Logo  json.RawMessage `json:"logo,omitempty"`
	}{plain: plain(d)}

	var err error
	if wire.Image, err = encodeString(d.Image); err != nil {
		return nil, err
	}
	if wire.Logo, err = encodeString(d.Logo); err != nil {
		return nil, err
	}

	return json.Marshal(wire)
}

// FormTextsInput are the texts of the steps after a sign-up. See
// responses.FormTexts for each field.
type FormTextsInput struct {
	InboxHeading  *string `json:"inbox_heading,omitempty"`
	InboxText     *string `json:"inbox_text,omitempty"`
	EmailSubject  *string `json:"email_subject,omitempty"`
	EmailText     *string `json:"email_text,omitempty"`
	EmailButton   *string `json:"email_button,omitempty"`
	ThanksHeading *string `json:"thanks_heading,omitempty"`
	ThanksText    *string `json:"thanks_text,omitempty"`
}

// FormTranslationInput are the texts of a form in one of its other languages.
// A text that is left out, by a nil field or a key that is not in the Texts of
// UnsubscribePage, keeps its value. In a language that the form lacks, it is
// AhaSend's text in that language, with these exceptions: Overline and Notes
// are empty, the texts of a contact field are those of the default language,
// and a text of UnsubscribePage is that of the account's default unsubscribe
// page.
type FormTranslationInput struct {
	Content         *FormTranslationContentInput         `json:"content,omitempty"`
	Texts           *FormTextsInput                      `json:"texts,omitempty"`
	UnsubscribePage *FormTranslationUnsubscribePageInput `json:"unsubscribe_page,omitempty"`
}

// FormTranslationContentInput are the texts of a form itself in one language.
// The other parts of the content, such as the choices of a field and the
// links, are the same in every language. A nil text keeps its value, and a
// pointer to "" empties a text. The consent text can't be empty. See
// responses.FormContent for each text.
type FormTranslationContentInput struct {
	Overline *string `json:"overline,omitempty"`
	Heading  *string `json:"heading,omitempty"`
	Text     *string `json:"text,omitempty"`
	Button   *string `json:"button,omitempty"`
	Consent  *string `json:"consent,omitempty"`
	Notes    *string `json:"notes,omitempty"`
	// Fields are the texts of the fields that the request changes, by field:
	// common.FormFieldSourceEmail, common.FormFieldSourceFirstName,
	// common.FormFieldSourceLastName, or "field_" and the key of a contact
	// field, such as "field_city". The texts of a field that the form does not
	// have are dropped.
	Fields map[string]FormFieldTextsInput `json:"fields,omitempty"`
}

// FormFieldTextsInput are the texts of a form's field in one language. A nil
// text keeps its value, and a pointer to "" empties Placeholder. A label can't
// be empty.
type FormFieldTextsInput struct {
	Label       *string `json:"label,omitempty"`
	Placeholder *string `json:"placeholder,omitempty"`
}

// FormUnsubscribePageInput is the unsubscribe page of a form's lists. See
// responses.FormUnsubscribePage.
type FormUnsubscribePageInput struct {
	// Enabled is whether the unsubscribe page of the form's lists shows the
	// form's design, footer links and texts. Nil keeps its value, which is
	// false for a new form.
	Enabled *bool `json:"enabled,omitempty"`
	// Texts are the texts that the request changes in the form's default
	// language, by the common.FormUnsubscribeText constants. A nil text is
	// sent as null and takes the text back to that of the account's default
	// unsubscribe page. A pointer to "" empties the text, which only
	// common.FormUnsubscribeTextOverline and common.FormUnsubscribeTextNote
	// can be: it hides their line. A text that the map does not name stays as
	// it is.
	Texts map[string]*string `json:"texts,omitempty"`
}

// FormTranslationUnsubscribePageInput are the texts of the unsubscribe page in
// one of the form's other languages. Enabled of the form's
// FormUnsubscribePageInput is for every language.
type FormTranslationUnsubscribePageInput struct {
	// Texts are as on FormUnsubscribePageInput, in this language.
	Texts map[string]*string `json:"texts,omitempty"`
}

// sentSlice returns a pointer to values, which is sent also when values is
// empty, or nil for nil values, which omitempty leaves out.
func sentSlice[T any](values []T) *[]T {
	if values == nil {
		return nil
	}
	return &values
}
