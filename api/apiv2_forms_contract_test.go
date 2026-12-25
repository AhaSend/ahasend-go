package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/AhaSend/ahasend-go"
	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/AhaSend/ahasend-go/models/responses"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The tests in this file check FormsAPI, ConsentRecordsAPI and the double
// opt-in of ListsAPI against the bundled specification, and the requests that
// they send against what it declares.

const (
	formsSpecPath          = "/v2/accounts/{account_id}/forms"
	formSpecPath           = formsSpecPath + "/{form_id}"
	consentRecordsSpecPath = "/v2/accounts/{account_id}/consent-records"

	formWriteConflictRef = "#/components/responses/FormWriteConflict"
)

func TestOpenAPIFormOperationsAndResponses(t *testing.T) {
	var (
		read   = []string{"forms:read"}
		write  = []string{"forms:write"}
		keyed  = []string{"200", "400", "401", "403", "404", "409", "422", "429", "500"}
		lookup = []string{"200", "400", "401", "403", "404", "429", "500"}
	)
	assertDeclaredOperations(t, []declaredOperation{
		{path: formsSpecPath, method: "get", operationID: "getForms", scopes: read, statuses: []string{"200", "400", "401", "403", "429", "500"}},
		{path: formsSpecPath, method: "post", operationID: "createForm", scopes: write, idempotent: true, conflict: formWriteConflictRef, statuses: []string{"201", "400", "401", "403", "409", "422", "429", "500"}},
		{path: formSpecPath, method: "get", operationID: "getForm", scopes: read, statuses: lookup},
		{path: formSpecPath, method: "put", operationID: "updateForm", scopes: write, idempotent: true, conflict: formWriteConflictRef, statuses: keyed},
		{path: formSpecPath, method: "delete", operationID: "deleteForm", scopes: []string{"forms:delete"}, statuses: []string{"200", "400", "401", "403", "404", "409", "429", "500"}},
		{path: formSpecPath + "/publish", method: "post", operationID: "publishForm", scopes: write, idempotent: true, conflict: formWriteConflictRef, statuses: keyed},
		{path: formSpecPath + "/turn-on", method: "post", operationID: "turnOnForm", scopes: write, idempotent: true, conflict: formWriteConflictRef, statuses: keyed},
		{path: formSpecPath + "/turn-off", method: "post", operationID: "turnOffForm", scopes: write, idempotent: true, conflict: formWriteConflictRef, statuses: keyed},
		{path: formSpecPath + "/signups", method: "get", operationID: "getFormSignups", scopes: []string{"forms:read", "contacts:read"}, statuses: lookup},
	})
}

func TestOpenAPIConsentRecordOperationsAndResponses(t *testing.T) {
	read := []string{"contacts:read"}
	assertDeclaredOperations(t, []declaredOperation{
		{path: consentRecordsSpecPath, method: "get", operationID: "getConsentRecords", scopes: read, statuses: []string{"200", "400", "401", "403", "429", "500"}},
		{path: consentRecordsSpecPath + "/{record_id}", method: "get", operationID: "getConsentRecord", scopes: read, statuses: []string{"200", "400", "401", "403", "404", "429", "500"}},
	})
}

func TestOpenAPIFormSchemasMatchModels(t *testing.T) {
	assertSchemasMatchModels(t, []schemaModel{
		{schemas: []string{"Form"}, model: responses.Form{}},
		{schemas: []string{"FormSender"}, model: responses.FormSender{}},
		{schemas: []string{"FormContent"}, model: responses.FormContent{}},
		{schemas: []string{"FormField"}, model: responses.FormField{}},
		{schemas: []string{"FormFooterLink"}, model: responses.FormFooterLink{}},
		{schemas: []string{"FormDesign"}, model: responses.FormDesign{}},
		{schemas: []string{"FormTexts"}, model: responses.FormTexts{}},
		{schemas: []string{"FormTranslation"}, model: responses.FormTranslation{}},
		{schemas: []string{"FormTranslationContent"}, model: responses.FormTranslationContent{}},
		{schemas: []string{"FormFieldTexts"}, model: responses.FormFieldTexts{}},
		{schemas: []string{"FormUnsubscribePage"}, model: responses.FormUnsubscribePage{}},
		{schemas: []string{"FormTranslationUnsubscribePage"}, model: responses.FormTranslationUnsubscribePage{}},
		{schemas: []string{"FormURLs"}, model: responses.FormURLs{}},
		{schemas: []string{"FormPublish"}, model: responses.FormPublish{}},
		{schemas: []string{"PaginatedFormsResponse"}, model: responses.PaginatedFormsResponse{}},
		{schemas: []string{"FormSignup"}, model: responses.FormSignup{}},
		{schemas: []string{"FormSignupEmail"}, model: responses.FormSignupEmail{}},
		{schemas: []string{"PaginatedFormSignupsResponse"}, model: responses.PaginatedFormSignupsResponse{}},
		{schemas: []string{"CreateFormRequest"}, model: requests.CreateFormRequest{}},
		{schemas: []string{"UpdateFormRequest"}, model: requests.UpdateFormRequest{}},
		{schemas: []string{"FormSenderInput"}, model: requests.FormSenderInput{}},
		{schemas: []string{"FormContentInput"}, model: requests.FormContentInput{}},
		{schemas: []string{"FormFieldInput"}, model: requests.FormFieldInput{}},
		{schemas: []string{"FormFooterLinkInput"}, model: requests.FormFooterLinkInput{}},
		{schemas: []string{"FormDesignInput"}, model: requests.FormDesignInput{}},
		{schemas: []string{"FormTextsInput"}, model: requests.FormTextsInput{}},
		{schemas: []string{"FormTranslationInput"}, model: requests.FormTranslationInput{}},
		{schemas: []string{"FormTranslationContentInput"}, model: requests.FormTranslationContentInput{}},
		{schemas: []string{"FormFieldTextsInput"}, model: requests.FormFieldTextsInput{}},
		{schemas: []string{"FormUnsubscribePageInput"}, model: requests.FormUnsubscribePageInput{}},
		{schemas: []string{"FormTranslationUnsubscribePageInput"}, model: requests.FormTranslationUnsubscribePageInput{}},
	})
}

// The texts of an unsubscribe page are maps in the models, so the constants
// of their keys stand for the properties of the schemas.
func TestOpenAPIFormUnsubscribeTextsMatchConstants(t *testing.T) {
	keys := []string{
		common.FormUnsubscribeTextOverline,
		common.FormUnsubscribeTextHeading,
		common.FormUnsubscribeTextButton,
		common.FormUnsubscribeTextNote,
		common.FormUnsubscribeTextEverything,
		common.FormUnsubscribeTextChoicesLine,
		common.FormUnsubscribeTextSave,
		common.FormUnsubscribeTextDone,
	}
	for _, schema := range []string{"FormUnsubscribeTexts", "FormUnsubscribeTextsInput"} {
		t.Run(schema, func(t *testing.T) {
			assert.ElementsMatch(t, openAPISchemaProperties(t, schema), keys)
		})
	}
}

func TestOpenAPIConsentRecordSchemasMatchModels(t *testing.T) {
	assertSchemasMatchModels(t, []schemaModel{
		{schemas: []string{"ConsentRecord"}, model: responses.ConsentRecord{}},
		{schemas: []string{"ConsentRecordEmail"}, model: responses.ConsentRecordEmail{}},
		{schemas: []string{"ConsentRecordList"}, model: responses.ConsentRecordList{}},
		{schemas: []string{"PaginatedConsentRecordsResponse"}, model: responses.PaginatedConsentRecordsResponse{}},
	})
}

func TestOpenAPIListSchemasMatchModels(t *testing.T) {
	assertSchemasMatchModels(t, []schemaModel{
		{schemas: []string{"ContactList"}, model: responses.ContactList{}},
		{schemas: []string{"EmbeddedContactList"}, model: responses.EmbeddedContactList{}},
		{schemas: []string{"ListContact"}, model: responses.ListContact{}},
		{schemas: []string{"ListContactAddResult"}, model: responses.ListContactAddResult{}},
		{schemas: []string{"BatchListContactResult"}, model: responses.BatchListContactResult{}},
		{schemas: []string{"BatchAddListContactsResponse"}, model: responses.BatchAddListContactsResponse{}},
		{schemas: []string{"PaginatedContactListsResponse"}, model: responses.PaginatedContactListsResponse{}},
		{schemas: []string{"PaginatedListContactsResponse"}, model: responses.PaginatedListContactsResponse{}},
		{schemas: []string{"CreateContactListRequest"}, model: requests.CreateListRequest{}},
		{schemas: []string{"UpdateContactListRequest"}, model: requests.UpdateListRequest{}},
		{schemas: []string{"UpsertListContactRequest"}, model: requests.UpsertListContactRequest{}},
		{schemas: []string{"ListContactConsent"}, model: requests.ListContactConsent{}},
		{schemas: []string{"BatchAddListContactInput"}, model: requests.BatchAddListContactInput{}},
		{schemas: []string{"BatchAddListContactsRequest"}, model: requests.BatchAddListContactsRequest{}},
	})
}

func TestOpenAPIFormAndConsentEnumsMatchConstants(t *testing.T) {
	schemas := loadSpecSchemas(t)
	enum := func(schema, property string) []any {
		s, ok := schemas[schema]
		require.True(t, ok, schema)
		p, ok := s.Properties[property]
		require.True(t, ok, "%s.%s", schema, property)
		return p.Enum
	}

	optIns := []string{common.OptInSingle, common.OptInDouble}
	sources := []string{
		common.FormFieldSourceEmail,
		common.FormFieldSourceFirstName,
		common.FormFieldSourceLastName,
		common.FormFieldSourceContactField,
	}
	fieldTypes := []string{
		common.FormFieldTypeText,
		common.FormFieldTypeSelect,
		common.FormFieldTypeNumber,
		common.FormFieldTypeBoolean,
		common.FormFieldTypeDate,
	}
	afters := []string{common.FormAfterMessage, common.FormAfterRedirect}
	imagePlaces := []string{common.FormImagePlaceBehind, common.FormImagePlaceBeside}
	sizes := []string{common.FormSizeSmall, common.FormSizeMedium, common.FormSizeLarge}
	aligns := []string{common.FormAlignCenter, common.FormAlignLeft}
	buttonPlaces := []string{common.FormButtonPlaceInside, common.FormButtonPlaceBeside, common.FormButtonPlaceBelow}
	embedLayouts := []string{common.FormEmbedLayoutFull, common.FormEmbedLayoutCompact}

	tests := []struct {
		name      string
		spec      []any
		constants []string
	}{
		{name: "ContactList.opt_in", spec: enum("ContactList", "opt_in"), constants: optIns},
		{name: "EmbeddedContactList.opt_in", spec: enum("EmbeddedContactList", "opt_in"), constants: optIns},
		{name: "CreateContactListRequest.opt_in", spec: enum("CreateContactListRequest", "opt_in"), constants: optIns},
		{name: "UpdateContactListRequest.opt_in", spec: enum("UpdateContactListRequest", "opt_in"), constants: optIns},
		{name: "Form.opt_in", spec: enum("Form", "opt_in"), constants: optIns},
		{name: "CreateFormRequest.opt_in", spec: enum("CreateFormRequest", "opt_in"), constants: optIns},
		{name: "UpdateFormRequest.opt_in", spec: enum("UpdateFormRequest", "opt_in"), constants: optIns},
		{name: "Form.state", spec: enum("Form", "state"), constants: []string{common.FormStateOff, common.FormStateLive}},
		{name: "FormField.source", spec: enum("FormField", "source"), constants: sources},
		{name: "FormFieldInput.source", spec: enum("FormFieldInput", "source"), constants: sources},
		{name: "FormField.type", spec: enum("FormField", "type"), constants: fieldTypes},
		{name: "FormFieldInput.type", spec: enum("FormFieldInput", "type"), constants: fieldTypes},
		{name: "Form.after", spec: enum("Form", "after"), constants: afters},
		{name: "CreateFormRequest.after", spec: enum("CreateFormRequest", "after"), constants: afters},
		{name: "UpdateFormRequest.after", spec: enum("UpdateFormRequest", "after"), constants: afters},
		{name: "FormPublish.status", spec: enum("FormPublish", "status"), constants: []string{
			common.FormPublishStatusPublishing,
			common.FormPublishStatusFailed,
			common.FormPublishStatusNotRun,
			common.FormPublishStatusChanged,
			common.FormPublishStatusBlocked,
		}},
		{name: "FormDesign.image_place", spec: enum("FormDesign", "image_place"), constants: imagePlaces},
		{name: "FormDesignInput.image_place", spec: enum("FormDesignInput", "image_place"), constants: imagePlaces},
		{name: "FormDesign.heading_size", spec: enum("FormDesign", "heading_size"), constants: sizes},
		{name: "FormDesign.logo_size", spec: enum("FormDesign", "logo_size"), constants: sizes},
		{name: "FormDesignInput.heading_size", spec: enum("FormDesignInput", "heading_size"), constants: sizes},
		{name: "FormDesignInput.logo_size", spec: enum("FormDesignInput", "logo_size"), constants: sizes},
		{name: "FormDesign.align", spec: enum("FormDesign", "align"), constants: aligns},
		{name: "FormDesignInput.align", spec: enum("FormDesignInput", "align"), constants: aligns},
		{name: "FormDesign.button_place", spec: enum("FormDesign", "button_place"), constants: buttonPlaces},
		{name: "FormDesignInput.button_place", spec: enum("FormDesignInput", "button_place"), constants: buttonPlaces},
		{name: "FormDesign.embed_layout", spec: enum("FormDesign", "embed_layout"), constants: embedLayouts},
		{name: "FormDesignInput.embed_layout", spec: enum("FormDesignInput", "embed_layout"), constants: embedLayouts},
		{name: "FormSignup.source", spec: enum("FormSignup", "source"), constants: []string{common.FormSignupSourceForm, common.FormSignupSourceAPI}},
		{name: "FormSignup.status", spec: enum("FormSignup", "status"), constants: []string{
			common.FormSignupStatusWaiting,
			common.FormSignupStatusJoined,
			common.FormSignupStatusEnded,
		}},
		{name: "FormSignupEmail.status", spec: enum("FormSignupEmail", "status"), constants: []string{
			common.FormSignupEmailStatusQueued,
			common.FormSignupEmailStatusSent,
			common.FormSignupEmailStatusFailed,
		}},
		{name: "ConsentRecord.source", spec: enum("ConsentRecord", "source"), constants: []string{
			common.ConsentRecordSourceForm,
			common.ConsentRecordSourceAPI,
			common.ConsentRecordSourcePreferencePage,
		}},
		{name: "ConsentRecordList.end_reason", spec: enum("ConsentRecordList", "end_reason"), constants: []string{
			common.ConsentEndReasonUnsubscribed,
			common.ConsentEndReasonComplained,
			common.ConsentEndReasonUnconfirmed,
			common.ConsentEndReasonRemoved,
			common.ConsentEndReasonContactDeleted,
			common.ConsentEndReasonListDeleted,
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NotEmpty(t, tt.spec)
			assert.ElementsMatch(t, tt.constants, enumValues(tt.spec))
		})
	}
}

// The fields and the footer links of a read convert to the inputs of an
// update, as their doc comments promise; a change that breaks that does not
// compile.
var (
	_ = requests.FormFieldInput(responses.FormField{})
	_ = requests.FormFooterLinkInput(responses.FormFooterLink{})
)

var (
	contractFormID   = uuid.MustParse("44444444-4444-4444-8444-444444444444")
	contractListID   = uuid.MustParse("22222222-2222-4222-8222-222222222222")
	contractRecordID = uuid.MustParse("55555555-5555-4555-8555-555555555555")
)

const formResponseFixture = `{
	"object":"form",
	"id":"44444444-4444-4444-8444-444444444444",
	"page_name":"newsletter",
	"name":"Newsletter sign-up",
	"language":"en",
	"state":"off",
	"list_ids":["22222222-2222-4222-8222-222222222222"],
	"let_choose":false,
	"from":{"email":"news@example.com","name":"Example News"},
	"content":{
		"show_logo":true,
		"overline":"",
		"heading":"Get our monthly news",
		"text":"",
		"fields":[
			{"source":"email","label":"Email","placeholder":"you@example.com","type":"text","required":true,"options":[]},
			{"source":"contact_field","key":"plan_tier","label":"Plan","placeholder":"","type":"select","required":false,"options":["free","pro"]}
		],
		"button":"Sign up",
		"consent":"I agree to get the monthly news.",
		"consent_box":false,
		"privacy_url":"https://example.com/privacy",
		"notes":"",
		"footer":[{"label":"Imprint","url":"https://example.com/imprint"}]
	},
	"design":{
		"background":"#f4f4f5","image":null,"image_place":"behind","image_shade":30,
		"logo":"https://media.example.com/logo.png","card":true,"card_color":"#ffffff",
		"text":"#18181b","accent":"#0f766e","button":"#0f766e","button_text":"#ffffff",
		"field_background":"#ffffff","field_border":"#d4d4d8","heading_font":"inter","body_font":"inter",
		"heading_size":"m","logo_size":"s","align":"center","corners":8,"button_place":"below",
		"embed_layout":"full","embed_clear":false
	},
	"opt_in":"double",
	"single_accepted_by":"",
	"single_accepted_at":null,
	"texts":{
		"inbox_heading":"Check your inbox","inbox_text":"We sent you a link.",
		"email_subject":"Confirm your sign-up","email_text":"Please confirm.","email_button":"Confirm",
		"thanks_heading":"Thank you","thanks_text":"You are signed up."
	},
	"translations":{
		"de":{
			"content":{
				"overline":"","heading":"Unsere News, jeden Monat","text":"","button":"Anmelden",
				"consent":"Ich möchte die monatlichen News erhalten.","notes":"",
				"fields":{"email":{"label":"E-Mail","placeholder":"du@example.com"},"field_plan_tier":{"label":"Tarif","placeholder":""}}
			},
			"texts":{
				"inbox_heading":"Sieh in dein Postfach","inbox_text":"Wir haben dir einen Link geschickt.",
				"email_subject":"Bestätige deine Anmeldung","email_text":"Bitte bestätige.","email_button":"Bestätigen",
				"thanks_heading":"Danke","thanks_text":"Du bist angemeldet."
			},
			"unsubscribe_page":{"texts":{"heading":"Schon weg?"}}
		}
	},
	"unsubscribe_page":{"enabled":true,"texts":{"heading":"Leaving so soon?","note":""}},
	"after":"message",
	"redirect_url":"",
	"urls":{"page":"https://subscribe.example.com/f/newsletter","embed_script":"https://subscribe.example.com/f/AbC123xyz789/embed.js"},
	"embed_code":"<script src='https://subscribe.example.com/f/AbC123xyz789/embed.js' async></script>",
	"html_code":"<form method='post' action='https://subscribe.example.com/f/AbC123xyz789'></form>",
	"unpublished_changes":true,
	"published_at":null,
	"publish":{"status":"publishing","message":"The form goes online when it passes the content check."},
	"signups":12,
	"confirmations":9,
	"created_at":"2026-12-10T10:00:00Z",
	"updated_at":"2026-12-11T10:00:00Z"
}`

// formSignupFixture is a sign-up of the form in one state, with the values
// that the state gives it.
func formSignupFixture(source, status, contactID, pageURL, confirmedAt, expiresAt, email string) string {
	return `{"object":"form_signup","id":"55555555-5555-4555-8555-555555555555","form_id":"44444444-4444-4444-8444-444444444444",` +
		`"source":"` + source + `","status":"` + status + `","email":"ada@example.com","contact_id":` + contactID + `,"page_url":` + pageURL + `,` +
		`"signed_up_at":"2026-12-10T10:00:00Z","confirmed_at":` + confirmedAt + `,"expires_at":` + expiresAt + `,` +
		`"sandbox":false,"last_confirmation_email":` + email + `}`
}

const consentRecordResponseFixture = `{
	"object":"consent_record",
	"id":"55555555-5555-4555-8555-555555555555",
	"source":"form",
	"form_id":"44444444-4444-4444-8444-444444444444",
	"form_name":"Newsletter sign-up",
	"contact_id":"11111111-1111-4111-8111-111111111111",
	"contact_exists":false,
	"email":"ada@example.com",
	"language":"en",
	"consent_text":"I agree to get the monthly news.",
	"consent_box":false,
	"page_url":"https://example.com/news",
	"signed_up_at":"2026-12-10T10:00:00Z",
	"signup_ip":"203.0.113.7",
	"confirmation_email":{
		"from_email":"news@example.com","from_name":"Example News","subject":"Confirm your sign-up",
		"text":"Please confirm: the confirm link","sent_at":["2026-12-10T10:00:02Z","2026-12-10T10:05:00Z"]
	},
	"confirmed_at":"2026-12-10T10:07:00Z",
	"confirmed_ip":"203.0.113.7",
	"lists":[
		{"list_id":"22222222-2222-4222-8222-222222222222","list_name":"Newsletter","ended_at":"2026-12-12T09:00:00Z","end_reason":"contact_deleted"}
	],
	"kept_until":"2029-12-31",
	"created_at":"2026-12-10T10:00:00Z"
}`

func TestFormsAPIEmitsDeclaredTransport(t *testing.T) {
	formsPath := "/v2/accounts/" + contractAccountID.String() + "/forms"
	formPath := formsPath + "/" + contractFormID.String()
	formsPage := `{"object":"list","data":[` + formResponseFixture + `],"pagination":{"has_more":true,"next_cursor":"next","previous_cursor":null}}`

	assertForm := func(t *testing.T, result any) {
		form := result.(*responses.Form)
		assert.Equal(t, "form", form.Object)
		assert.Equal(t, contractFormID, form.ID)
		assert.Equal(t, common.FormStateOff, form.State)
		assert.Equal(t, []uuid.UUID{contractListID}, form.ListIDs)
		assert.Equal(t, responses.FormSender{Email: "news@example.com", Name: "Example News"}, form.From)
		require.Len(t, form.Content.Fields, 2)
		assert.Equal(t, common.FormFieldSourceContactField, form.Content.Fields[1].Source)
		assert.Equal(t, "plan_tier", form.Content.Fields[1].Key)
		assert.Equal(t, []string{"free", "pro"}, form.Content.Fields[1].Options)
		assert.Equal(t, []responses.FormFooterLink{{Label: "Imprint", URL: "https://example.com/imprint"}}, form.Content.Footer)
		assert.Nil(t, form.Design.Image)
		require.NotNil(t, form.Design.Logo)
		assert.Equal(t, "https://media.example.com/logo.png", *form.Design.Logo)
		assert.Equal(t, 30, form.Design.ImageShade)
		assert.Equal(t, common.FormButtonPlaceBelow, form.Design.ButtonPlace)
		assert.Equal(t, common.OptInDouble, form.OptIn)
		assert.Nil(t, form.SingleAcceptedAt)
		assert.Equal(t, "Confirm your sign-up", form.Texts.EmailSubject)
		require.Contains(t, form.Translations, "de")
		german := form.Translations["de"]
		assert.Equal(t, "Unsere News, jeden Monat", german.Content.Heading)
		assert.Equal(t, map[string]responses.FormFieldTexts{
			"email":           {Label: "E-Mail", Placeholder: "du@example.com"},
			"field_plan_tier": {Label: "Tarif"},
		}, german.Content.Fields)
		assert.Equal(t, "Bestätige deine Anmeldung", german.Texts.EmailSubject)
		assert.Equal(t, map[string]string{common.FormUnsubscribeTextHeading: "Schon weg?"}, german.UnsubscribePage.Texts)
		assert.Equal(t, responses.FormUnsubscribePage{Enabled: true, Texts: map[string]string{
			common.FormUnsubscribeTextHeading: "Leaving so soon?",
			common.FormUnsubscribeTextNote:    "",
		}}, form.UnsubscribePage)
		assert.Equal(t, common.FormAfterMessage, form.After)
		assert.Equal(t, "https://subscribe.example.com/f/newsletter", form.URLs.Page)
		assert.True(t, form.UnpublishedChanges)
		assert.Nil(t, form.PublishedAt)
		require.NotNil(t, form.Publish)
		assert.Equal(t, common.FormPublishStatusPublishing, form.Publish.Status)
		assert.Equal(t, 12, form.Signups)
		assert.Equal(t, 9, form.Confirmations)
	}

	// fieldsOfFixture are the fields of formResponseFixture as an update
	// sends them back, by the conversion that FormField documents.
	fieldsOfFixture := func(t *testing.T) []requests.FormFieldInput {
		var form responses.Form
		require.NoError(t, json.Unmarshal([]byte(formResponseFixture), &form))
		fields := make([]requests.FormFieldInput, 0, len(form.Content.Fields))
		for _, field := range form.Content.Fields {
			fields = append(fields, requests.FormFieldInput(field))
		}
		return fields
	}

	runDeclaredTransportRows(t, []declaredTransportRow{
		{
			name:      "get forms",
			method:    http.MethodGet,
			path:      formsPath,
			status:    http.StatusOK,
			response:  formsPage,
			wantQuery: url.Values{"limit": {"100"}},
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.GetForms(context.Background(), contractAccountID, requests.GetFormsParams{})
			},
			assertResult: func(t *testing.T, result any) {
				page := result.(*responses.PaginatedFormsResponse)
				require.Len(t, page.Data, 1)
				assertForm(t, &page.Data[0])
				assert.True(t, page.Pagination.HasMore)
				require.NotNil(t, page.Pagination.NextCursor)
				assert.Equal(t, "next", *page.Pagination.NextCursor)
			},
		},
		{
			name:      "get forms with a cursor",
			method:    http.MethodGet,
			path:      formsPath,
			status:    http.StatusOK,
			response:  formsPage,
			wantQuery: url.Values{"limit": {"25"}, "after": {"after-cursor"}},
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.GetForms(context.Background(), contractAccountID, requests.GetFormsParams{
					Limit: ahasend.Int32(25),
					After: ahasend.String("after-cursor"),
				})
			},
		},
		{
			name:      "get forms before a cursor",
			method:    http.MethodGet,
			path:      formsPath,
			status:    http.StatusOK,
			response:  formsPage,
			wantQuery: url.Values{"limit": {"100"}, "before": {"before-cursor"}},
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.GetForms(context.Background(), contractAccountID, requests.GetFormsParams{
					Before: ahasend.String("before-cursor"),
				})
			},
		},
		{
			name:           "create form with the required fields",
			method:         http.MethodPost,
			path:           formsPath,
			status:         http.StatusCreated,
			response:       formResponseFixture,
			idempotencyKey: "create-form",
			wantBody:       `{"name":"Newsletter sign-up","list_ids":["22222222-2222-4222-8222-222222222222"],"from":{"email":"news@example.com"}}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.CreateForm(context.Background(), contractAccountID, requests.CreateFormRequest{
					Name:    "Newsletter sign-up",
					ListIDs: []uuid.UUID{contractListID},
					From:    requests.FormSenderInput{Email: ahasend.String("news@example.com")},
				}, WithIdempotencyKey("create-form"))
			},
			assertResult: assertForm,
		},
		{
			name:           "create form with single opt-in and its content",
			method:         http.MethodPost,
			path:           formsPath,
			status:         http.StatusCreated,
			response:       formResponseFixture,
			idempotencyKey: "create-form",
			wantBody: `{"name":"Newsletter sign-up","page_name":"news","language":"de","list_ids":["22222222-2222-4222-8222-222222222222"],"let_choose":false,` +
				`"from":{"email":"news@example.com","name":"Example News"},` +
				`"content":{"heading":"Monatliche News","privacy_url":"https://example.com/privacy","footer":[]},` +
				`"design":{"corners":0,"logo":null},"opt_in":"single","texts":{"email_subject":"Bitte bestätigen"},` +
				`"after":"redirect","redirect_url":"https://example.com/thanks"}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.CreateForm(context.Background(), contractAccountID, requests.CreateFormRequest{
					Name:      "Newsletter sign-up",
					PageName:  ahasend.String("news"),
					Language:  ahasend.String("de"),
					ListIDs:   []uuid.UUID{contractListID},
					LetChoose: ahasend.Bool(false),
					From: requests.FormSenderInput{
						Email: ahasend.String("news@example.com"),
						Name:  ahasend.String("Example News"),
					},
					Content: &requests.FormContentInput{
						Heading:    ahasend.String("Monatliche News"),
						PrivacyURL: ahasend.String("https://example.com/privacy"),
						Footer:     []requests.FormFooterLinkInput{},
					},
					Design:      &requests.FormDesignInput{Corners: ahasend.Int(0), Logo: ahasend.String("")},
					OptIn:       ahasend.String(common.OptInSingle),
					Texts:       &requests.FormTextsInput{EmailSubject: ahasend.String("Bitte bestätigen")},
					After:       ahasend.String(common.FormAfterRedirect),
					RedirectURL: ahasend.String("https://example.com/thanks"),
				}, WithIdempotencyKey("create-form"))
			},
		},
		{
			name:           "create form in two languages with its unsubscribe page",
			method:         http.MethodPost,
			path:           formsPath,
			status:         http.StatusCreated,
			response:       formResponseFixture,
			idempotencyKey: "create-form",
			wantBody: `{"name":"Newsletter sign-up","language":"en","list_ids":["22222222-2222-4222-8222-222222222222"],"from":{"email":"news@example.com"},` +
				`"translations":{"de":{"content":{"heading":"Unsere News, jeden Monat","fields":{"email":{"label":"E-Mail"}}},` +
				`"texts":{"email_subject":"Bestätige deine Anmeldung"},"unsubscribe_page":{"texts":{"heading":"Schon weg?"}}}},` +
				`"unsubscribe_page":{"enabled":true,"texts":{"heading":"Leaving so soon?","note":""}}}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.CreateForm(context.Background(), contractAccountID, requests.CreateFormRequest{
					Name:     "Newsletter sign-up",
					Language: ahasend.String("en"),
					ListIDs:  []uuid.UUID{contractListID},
					From:     requests.FormSenderInput{Email: ahasend.String("news@example.com")},
					Translations: map[string]requests.FormTranslationInput{"de": {
						Content: &requests.FormTranslationContentInput{
							Heading: ahasend.String("Unsere News, jeden Monat"),
							Fields:  map[string]requests.FormFieldTextsInput{common.FormFieldSourceEmail: {Label: ahasend.String("E-Mail")}},
						},
						Texts: &requests.FormTextsInput{EmailSubject: ahasend.String("Bestätige deine Anmeldung")},
						UnsubscribePage: &requests.FormTranslationUnsubscribePageInput{Texts: map[string]*string{
							common.FormUnsubscribeTextHeading: ahasend.String("Schon weg?"),
						}},
					}},
					UnsubscribePage: &requests.FormUnsubscribePageInput{
						Enabled: ahasend.Bool(true),
						Texts: map[string]*string{
							common.FormUnsubscribeTextHeading: ahasend.String("Leaving so soon?"),
							common.FormUnsubscribeTextNote:    ahasend.String(""),
						},
					},
				}, WithIdempotencyKey("create-form"))
			},
			assertResult: assertForm,
		},
		{
			name:     "get form",
			method:   http.MethodGet,
			path:     formPath,
			status:   http.StatusOK,
			response: formResponseFixture,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.GetForm(context.Background(), contractAccountID, contractFormID)
			},
			assertResult: assertForm,
		},
		{
			name:           "update form naming one field",
			method:         http.MethodPut,
			path:           formPath,
			status:         http.StatusOK,
			response:       formResponseFixture,
			idempotencyKey: "update-form",
			wantBody:       `{"design":{"button":"#0f766e"}}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.UpdateForm(context.Background(), contractAccountID, contractFormID, requests.UpdateFormRequest{
					Design: &requests.FormDesignInput{Button: ahasend.String("#0f766e")},
				}, WithIdempotencyKey("update-form"))
			},
			assertResult: assertForm,
		},
		{
			name:           "update form naming nothing",
			method:         http.MethodPut,
			path:           formPath,
			status:         http.StatusOK,
			response:       formResponseFixture,
			idempotencyKey: "update-form",
			wantBody:       `{}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.UpdateForm(context.Background(), contractAccountID, contractFormID, requests.UpdateFormRequest{}, WithIdempotencyKey("update-form"))
			},
		},
		{
			name:           "update form emptying values",
			method:         http.MethodPut,
			path:           formPath,
			status:         http.StatusOK,
			response:       formResponseFixture,
			idempotencyKey: "update-form",
			wantBody:       `{"redirect_url":"","content":{"notes":"","footer":[]},"design":{"image":null,"image_shade":0,"embed_clear":false}}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.UpdateForm(context.Background(), contractAccountID, contractFormID, requests.UpdateFormRequest{
					RedirectURL: ahasend.String(""),
					Content: &requests.FormContentInput{
						Notes:  ahasend.String(""),
						Footer: []requests.FormFooterLinkInput{},
					},
					Design: &requests.FormDesignInput{
						Image:      ahasend.String(""),
						ImageShade: ahasend.Int(0),
						EmbedClear: ahasend.Bool(false),
					},
				}, WithIdempotencyKey("update-form"))
			},
		},
		{
			name:           "update form with the fields of a read and one more",
			method:         http.MethodPut,
			path:           formPath,
			status:         http.StatusOK,
			response:       formResponseFixture,
			idempotencyKey: "update-form",
			wantBody: `{"list_ids":["22222222-2222-4222-8222-222222222222"],"content":{"fields":[` +
				`{"source":"email","label":"Email","placeholder":"you@example.com","type":"text","required":true},` +
				`{"source":"contact_field","key":"plan_tier","label":"Plan","type":"select","options":["free","pro"]},` +
				`{"source":"first_name","label":"First name","type":"text"}]}}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				fields := append(fieldsOfFixture(t), requests.FormFieldInput{
					Source: common.FormFieldSourceFirstName,
					Label:  "First name",
					Type:   common.FormFieldTypeText,
				})
				return client.FormsAPI.UpdateForm(context.Background(), contractAccountID, contractFormID, requests.UpdateFormRequest{
					ListIDs: []uuid.UUID{contractListID},
					Content: &requests.FormContentInput{Fields: fields},
				}, WithIdempotencyKey("update-form"))
			},
		},
		{
			name:           "update form changing, adding and removing a language",
			method:         http.MethodPut,
			path:           formPath,
			status:         http.StatusOK,
			response:       formResponseFixture,
			idempotencyKey: "update-form",
			wantBody:       `{"translations":{"de":{"content":{"heading":"Unsere News, jeden Monat"}},"es":{},"fr":null}}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.UpdateForm(context.Background(), contractAccountID, contractFormID, requests.UpdateFormRequest{
					Translations: map[string]*requests.FormTranslationInput{
						"de": {Content: &requests.FormTranslationContentInput{Heading: ahasend.String("Unsere News, jeden Monat")}},
						"es": {},
						"fr": nil,
					},
				}, WithIdempotencyKey("update-form"))
			},
			assertResult: assertForm,
		},
		{
			name:           "update form with texts of the unsubscribe page taken back and emptied",
			method:         http.MethodPut,
			path:           formPath,
			status:         http.StatusOK,
			response:       formResponseFixture,
			idempotencyKey: "update-form",
			wantBody: `{"translations":{"de":{"unsubscribe_page":{"texts":{"heading":null,"note":""}}}},` +
				`"unsubscribe_page":{"enabled":false,"texts":{"heading":null,"note":""}}}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				texts := map[string]*string{
					common.FormUnsubscribeTextHeading: nil,
					common.FormUnsubscribeTextNote:    ahasend.String(""),
				}
				return client.FormsAPI.UpdateForm(context.Background(), contractAccountID, contractFormID, requests.UpdateFormRequest{
					Translations: map[string]*requests.FormTranslationInput{
						"de": {UnsubscribePage: &requests.FormTranslationUnsubscribePageInput{Texts: texts}},
					},
					UnsubscribePage: &requests.FormUnsubscribePageInput{Enabled: ahasend.Bool(false), Texts: texts},
				}, WithIdempotencyKey("update-form"))
			},
		},
		{
			name:           "update form turning single opt-in on",
			method:         http.MethodPut,
			path:           formPath,
			status:         http.StatusOK,
			response:       formResponseFixture[:len(formResponseFixture)-1] + `,"single_accepted_at":"2026-12-12T10:00:00Z"}`,
			idempotencyKey: "update-form",
			wantBody:       `{"opt_in":"single"}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.UpdateForm(context.Background(), contractAccountID, contractFormID, requests.UpdateFormRequest{
					OptIn: ahasend.String(common.OptInSingle),
				}, WithIdempotencyKey("update-form"))
			},
			assertResult: func(t *testing.T, result any) {
				form := result.(*responses.Form)
				require.NotNil(t, form.SingleAcceptedAt)
				assert.Equal(t, time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC), form.SingleAcceptedAt.UTC())
			},
		},
		{
			name:     "delete form",
			method:   http.MethodDelete,
			path:     formPath,
			status:   http.StatusOK,
			response: `{"message":"form deleted"}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.DeleteForm(context.Background(), contractAccountID, contractFormID)
			},
			assertResult: func(t *testing.T, result any) {
				assert.Equal(t, "form deleted", result.(*common.SuccessResponse).Message)
			},
		},
		{
			name:           "publish form",
			method:         http.MethodPost,
			path:           formPath + "/publish",
			status:         http.StatusOK,
			response:       formResponseFixture,
			idempotencyKey: "publish-form",
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.PublishForm(context.Background(), contractAccountID, contractFormID, WithIdempotencyKey("publish-form"))
			},
			assertResult: assertForm,
		},
		{
			name:           "turn on form",
			method:         http.MethodPost,
			path:           formPath + "/turn-on",
			status:         http.StatusOK,
			response:       formResponseFixture,
			idempotencyKey: "turn-on-form",
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.TurnOnForm(context.Background(), contractAccountID, contractFormID, WithIdempotencyKey("turn-on-form"))
			},
			assertResult: assertForm,
		},
		{
			name:           "turn off form",
			method:         http.MethodPost,
			path:           formPath + "/turn-off",
			status:         http.StatusOK,
			response:       formResponseFixture,
			idempotencyKey: "turn-off-form",
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.FormsAPI.TurnOffForm(context.Background(), contractAccountID, contractFormID, WithIdempotencyKey("turn-off-form"))
			},
			assertResult: assertForm,
		},
	})

	// Every write of a form takes an Idempotency-Key, so the client makes one
	// when the caller passes none, also for the PUT of an update.
	keyless := map[string]func(*APIClient) error{
		"create form": func(client *APIClient) error {
			_, _, err := client.FormsAPI.CreateForm(context.Background(), contractAccountID, requests.CreateFormRequest{
				Name:    "Newsletter sign-up",
				ListIDs: []uuid.UUID{contractListID},
				From:    requests.FormSenderInput{Email: ahasend.String("news@example.com")},
			})
			return err
		},
		"update form": func(client *APIClient) error {
			_, _, err := client.FormsAPI.UpdateForm(context.Background(), contractAccountID, contractFormID, requests.UpdateFormRequest{
				Name: ahasend.String("Newsletter"),
			})
			return err
		},
		"publish form": func(client *APIClient) error {
			_, _, err := client.FormsAPI.PublishForm(context.Background(), contractAccountID, contractFormID)
			return err
		},
		"turn on form": func(client *APIClient) error {
			_, _, err := client.FormsAPI.TurnOnForm(context.Background(), contractAccountID, contractFormID)
			return err
		},
		"turn off form": func(client *APIClient) error {
			_, _, err := client.FormsAPI.TurnOffForm(context.Background(), contractAccountID, contractFormID)
			return err
		},
	}
	for name, call := range keyless {
		t.Run(name+" without a key", func(t *testing.T) {
			assert.NotEmpty(t, sentIdempotencyKey(t, http.StatusOK, formResponseFixture, call))
		})
	}
}

func TestFormSignupsEmitDeclaredTransport(t *testing.T) {
	signupsPath := "/v2/accounts/" + contractAccountID.String() + "/forms/" + contractFormID.String() + "/signups"
	const (
		contact   = `"11111111-1111-4111-8111-111111111111"`
		page      = `"https://example.com/news"`
		confirmed = `"2026-12-10T10:07:00Z"`
		sentEmail = `{"status":"sent","reason":null,"message_id":"cdcdcdcd-cdcd-4dcd-8dcd-cdcdcdcdcdcd","sent_at":"2026-12-10T10:00:02Z"}`
	)
	signupsPage := func(signup string) string {
		return `{"object":"list","data":[` + signup + `],"pagination":{"has_more":true,"next_cursor":"next","previous_cursor":null}}`
	}
	joined := signupsPage(formSignupFixture("form", "joined", contact, page, confirmed, "null", sentEmail))
	signedUpAt := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	fromTime := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	toTime := time.Date(2026, 12, 10, 10, 0, 0, 123456000, time.UTC)

	read := func(params requests.GetFormSignupsParams) func(*APIClient) (any, *http.Response, error) {
		return func(client *APIClient) (any, *http.Response, error) {
			return client.FormsAPI.GetFormSignups(context.Background(), contractAccountID, contractFormID, params)
		}
	}
	// only returns the one sign-up of a page.
	only := func(t *testing.T, result any) responses.FormSignup {
		page := result.(*responses.PaginatedFormSignupsResponse)
		require.Len(t, page.Data, 1)
		signup := page.Data[0]
		assert.Equal(t, "form_signup", signup.Object)
		assert.Equal(t, contractRecordID, signup.ID)
		assert.Equal(t, contractFormID, signup.FormID)
		assert.Equal(t, "ada@example.com", signup.Email)
		assert.Equal(t, signedUpAt, signup.SignedUpAt.UTC())
		return signup
	}

	runDeclaredTransportRows(t, []declaredTransportRow{
		{
			name:      "a joined sign-up without a filter",
			method:    http.MethodGet,
			path:      signupsPath,
			status:    http.StatusOK,
			response:  joined,
			wantQuery: url.Values{"limit": {"100"}},
			call:      read(requests.GetFormSignupsParams{}),
			assertResult: func(t *testing.T, result any) {
				signup := only(t, result)
				assert.Equal(t, common.FormSignupSourceForm, signup.Source)
				assert.Equal(t, common.FormSignupStatusJoined, signup.Status)
				require.NotNil(t, signup.ContactID)
				assert.Equal(t, contractContactID, *signup.ContactID)
				require.NotNil(t, signup.PageURL)
				assert.Equal(t, "https://example.com/news", *signup.PageURL)
				require.NotNil(t, signup.ConfirmedAt)
				assert.Equal(t, signedUpAt.Add(7*time.Minute), signup.ConfirmedAt.UTC())
				assert.Nil(t, signup.ExpiresAt)
				assert.False(t, signup.Sandbox)
				email := signup.LastConfirmationEmail
				require.NotNil(t, email)
				assert.Equal(t, common.FormSignupEmailStatusSent, email.Status)
				assert.Nil(t, email.Reason)
				require.NotNil(t, email.MessageID)
				assert.Equal(t, contractEventID, *email.MessageID)
				require.NotNil(t, email.SentAt)
				assert.Equal(t, signedUpAt.Add(2*time.Second), email.SentAt.UTC())
				pagination := result.(*responses.PaginatedFormSignupsResponse).Pagination
				assert.True(t, pagination.HasMore)
				require.NotNil(t, pagination.NextCursor)
				assert.Equal(t, "next", *pagination.NextCursor)
			},
		},
		{
			name:   "waiting sign-ups",
			method: http.MethodGet,
			path:   signupsPath,
			status: http.StatusOK,
			response: signupsPage(formSignupFixture("form", "waiting", "null", page, "null", `"2026-12-31T10:00:00Z"`,
				`{"status":"queued","reason":"The mail server did not answer.","message_id":null,"sent_at":null}`)),
			wantQuery: url.Values{"limit": {"100"}, "status": {"waiting"}},
			call:      read(requests.GetFormSignupsParams{Status: ahasend.String(common.FormSignupStatusWaiting)}),
			assertResult: func(t *testing.T, result any) {
				signup := only(t, result)
				assert.Equal(t, common.FormSignupStatusWaiting, signup.Status)
				assert.Nil(t, signup.ContactID)
				assert.Nil(t, signup.ConfirmedAt)
				require.NotNil(t, signup.ExpiresAt)
				assert.Equal(t, signedUpAt.AddDate(0, 0, 21), signup.ExpiresAt.UTC())
				email := signup.LastConfirmationEmail
				require.NotNil(t, email)
				assert.Equal(t, common.FormSignupEmailStatusQueued, email.Status)
				require.NotNil(t, email.Reason)
				assert.Equal(t, "The mail server did not answer.", *email.Reason)
				assert.Nil(t, email.MessageID)
				assert.Nil(t, email.SentAt)
			},
		},
		{
			name:      "ended sign-ups",
			method:    http.MethodGet,
			path:      signupsPath,
			status:    http.StatusOK,
			response:  signupsPage(formSignupFixture("api", "ended", contact, "null", "null", "null", "null")),
			wantQuery: url.Values{"limit": {"100"}, "status": {"ended"}},
			call:      read(requests.GetFormSignupsParams{Status: ahasend.String(common.FormSignupStatusEnded)}),
			assertResult: func(t *testing.T, result any) {
				signup := only(t, result)
				assert.Equal(t, common.FormSignupSourceAPI, signup.Source)
				assert.Equal(t, common.FormSignupStatusEnded, signup.Status)
				assert.Nil(t, signup.PageURL)
				assert.Nil(t, signup.LastConfirmationEmail)
			},
		},
		{
			name:      "sign-ups of one address",
			method:    http.MethodGet,
			path:      signupsPath,
			status:    http.StatusOK,
			response:  joined,
			wantQuery: url.Values{"limit": {"100"}, "email": {"Ada+News@Example.com"}},
			call:      read(requests.GetFormSignupsParams{Email: ahasend.String("Ada+News@Example.com")}),
		},
		{
			name:      "sign-ups from a time",
			method:    http.MethodGet,
			path:      signupsPath,
			status:    http.StatusOK,
			response:  joined,
			wantQuery: url.Values{"limit": {"100"}, "from_time": {"2026-12-01T00:00:00Z"}},
			call:      read(requests.GetFormSignupsParams{FromTime: &fromTime}),
		},
		{
			name:      "sign-ups to a time with a fraction of a second",
			method:    http.MethodGet,
			path:      signupsPath,
			status:    http.StatusOK,
			response:  joined,
			wantQuery: url.Values{"limit": {"100"}, "to_time": {"2026-12-10T10:00:00.123456Z"}},
			call:      read(requests.GetFormSignupsParams{ToTime: &toTime}),
		},
		{
			name:     "the next page with every filter",
			method:   http.MethodGet,
			path:     signupsPath,
			status:   http.StatusOK,
			response: joined,
			wantQuery: url.Values{
				"limit": {"10"}, "after": {"after-cursor"}, "email": {"ada@example.com"}, "status": {"joined"},
				"from_time": {"2026-12-01T00:00:00Z"}, "to_time": {"2026-12-10T10:00:00.123456Z"},
			},
			call: read(requests.GetFormSignupsParams{
				Limit:    ahasend.Int32(10),
				After:    ahasend.String("after-cursor"),
				Email:    ahasend.String("ada@example.com"),
				Status:   ahasend.String(common.FormSignupStatusJoined),
				FromTime: &fromTime,
				ToTime:   &toTime,
			}),
		},
		{
			name:      "the previous page",
			method:    http.MethodGet,
			path:      signupsPath,
			status:    http.StatusOK,
			response:  joined,
			wantQuery: url.Values{"limit": {"100"}, "before": {"before-cursor"}},
			call:      read(requests.GetFormSignupsParams{Before: ahasend.String("before-cursor")}),
		},
	})
}

func TestFormWritesRetryWithTheirIdempotencyKey(t *testing.T) {
	calls := map[string]func(*APIClient, RequestOption) (*http.Response, error){
		"create form": func(client *APIClient, key RequestOption) (*http.Response, error) {
			_, httpResponse, err := client.FormsAPI.CreateForm(context.Background(), contractAccountID, requests.CreateFormRequest{
				Name:    "Newsletter sign-up",
				ListIDs: []uuid.UUID{contractListID},
				From:    requests.FormSenderInput{Email: ahasend.String("news@example.com")},
			}, key)
			return httpResponse, err
		},
		"update form": func(client *APIClient, key RequestOption) (*http.Response, error) {
			_, httpResponse, err := client.FormsAPI.UpdateForm(context.Background(), contractAccountID, contractFormID, requests.UpdateFormRequest{
				Name: ahasend.String("Newsletter"),
			}, key)
			return httpResponse, err
		},
		"publish form": func(client *APIClient, key RequestOption) (*http.Response, error) {
			_, httpResponse, err := client.FormsAPI.PublishForm(context.Background(), contractAccountID, contractFormID, key)
			return httpResponse, err
		},
		"turn on form": func(client *APIClient, key RequestOption) (*http.Response, error) {
			_, httpResponse, err := client.FormsAPI.TurnOnForm(context.Background(), contractAccountID, contractFormID, key)
			return httpResponse, err
		},
		"turn off form": func(client *APIClient, key RequestOption) (*http.Response, error) {
			_, httpResponse, err := client.FormsAPI.TurnOffForm(context.Background(), contractAccountID, contractFormID, key)
			return httpResponse, err
		},
	}

	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			var keys []string
			client, cleanup := newContractTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				keys = append(keys, r.Header.Get("Idempotency-Key"))
				w.Header().Set("Content-Type", "application/json")
				if len(keys) == 1 {
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = w.Write([]byte(`{"message":"try again"}`))
					return
				}
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(formResponseFixture))
			})
			defer cleanup()
			client.cfg.RetryConfig.Enabled = true
			client.cfg.RetryConfig.MaxRetries = 2
			client.cfg.RetryConfig.BaseDelay = time.Millisecond
			client.cfg.RetryConfig.MaxDelay = time.Millisecond

			httpResponse, err := call(client, WithIdempotencyKey("keyed-write"))

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			assert.Equal(t, []string{"keyed-write", "keyed-write"}, keys)
		})
	}
}

func TestFormsAPIClassifiesRefusals(t *testing.T) {
	createForm := func(optIn *string) func(*APIClient) error {
		return func(client *APIClient) error {
			_, _, err := client.FormsAPI.CreateForm(context.Background(), contractAccountID, requests.CreateFormRequest{
				Name:    "Newsletter sign-up",
				ListIDs: []uuid.UUID{contractListID},
				From:    requests.FormSenderInput{Email: ahasend.String("news@example.com")},
				OptIn:   optIn,
			}, WithIdempotencyKey("create-form"))
			return err
		}
	}
	updateForm := func(request requests.UpdateFormRequest) func(*APIClient) error {
		return func(client *APIClient) error {
			_, _, err := client.FormsAPI.UpdateForm(context.Background(), contractAccountID, contractFormID, request)
			return err
		}
	}
	const singleOptInRefusal = "Single opt-in is for paid plans only."

	runDeclaredConflictRows(t, []declaredConflictRow{
		{
			name:     "create with single opt-in without a paid plan",
			status:   http.StatusForbidden,
			message:  singleOptInRefusal,
			call:     createForm(ahasend.String(common.OptInSingle)),
			wantType: ErrorTypePermission,
		},
		{
			name:     "update to single opt-in without a paid plan",
			status:   http.StatusForbidden,
			message:  singleOptInRefusal,
			call:     updateForm(requests.UpdateFormRequest{OptIn: ahasend.String(common.OptInSingle)}),
			wantType: ErrorTypePermission,
		},
		{
			name:     "update that the checks refuse",
			status:   http.StatusBadRequest,
			message:  "design.corners: must be from 0 to 28",
			call:     updateForm(requests.UpdateFormRequest{Design: &requests.FormDesignInput{Corners: ahasend.Int(99)}}),
			wantType: ErrorTypeValidation,
		},
		{
			name:     "create over the limit",
			status:   http.StatusConflict,
			message:  "An account can have at most 100 forms. Delete a form to add another.",
			call:     createForm(nil),
			wantType: ErrorTypeConflict,
		},
		{
			name:           "create in progress",
			status:         http.StatusConflict,
			headers:        inProgressHeaders,
			message:        inProgressMessage,
			call:           createForm(nil),
			wantType:       ErrorTypeIdempotencyConflict,
			wantRetryAfter: 5,
		},
		{
			name:    "publish a blocked form",
			status:  http.StatusConflict,
			message: "We turned off this form because it breaks our Terms of Use. Contact support if you believe this is an error.",
			call: func(client *APIClient) error {
				_, _, err := client.FormsAPI.PublishForm(context.Background(), contractAccountID, contractFormID)
				return err
			},
			wantType: ErrorTypeConflict,
		},
		{
			name:    "turn on a form that was never published",
			status:  http.StatusConflict,
			message: "Publish the form before you turn it on.",
			call: func(client *APIClient) error {
				_, _, err := client.FormsAPI.TurnOnForm(context.Background(), contractAccountID, contractFormID)
				return err
			},
			wantType: ErrorTypeConflict,
		},
		{
			name:    "turn off a form that a list uses",
			status:  http.StatusConflict,
			message: "Used by lists: Newsletter. Change those lists first.",
			call: func(client *APIClient) error {
				_, _, err := client.FormsAPI.TurnOffForm(context.Background(), contractAccountID, contractFormID)
				return err
			},
			wantType: ErrorTypeConflict,
		},
		{
			name:    "delete a form that a list uses",
			status:  http.StatusConflict,
			message: "Used by lists: Newsletter. Change those lists first.",
			call: func(client *APIClient) error {
				_, _, err := client.FormsAPI.DeleteForm(context.Background(), contractAccountID, contractFormID)
				return err
			},
			wantType: ErrorTypeConflict,
		},
	})
}

func TestConsentRecordsAPIEmitsDeclaredTransport(t *testing.T) {
	recordsPath := "/v2/accounts/" + contractAccountID.String() + "/consent-records"
	recordsPage := `{"object":"list","data":[` + consentRecordResponseFixture + `],"pagination":{"has_more":false,"next_cursor":null,"previous_cursor":"prev"}}`

	assertRecord := func(t *testing.T, result any) {
		record := result.(*responses.ConsentRecord)
		assert.Equal(t, "consent_record", record.Object)
		assert.Equal(t, contractRecordID, record.ID)
		assert.Equal(t, common.ConsentRecordSourceForm, record.Source)
		require.NotNil(t, record.FormID)
		assert.Equal(t, contractFormID, *record.FormID)
		require.NotNil(t, record.ContactID)
		assert.Equal(t, contractContactID, *record.ContactID)
		assert.False(t, record.ContactExists)
		assert.Equal(t, "I agree to get the monthly news.", record.ConsentText)
		require.NotNil(t, record.ConfirmationEmail)
		assert.Equal(t, "Confirm your sign-up", record.ConfirmationEmail.Subject)
		assert.Len(t, record.ConfirmationEmail.SentAt, 2)
		require.NotNil(t, record.ConfirmedAt)
		assert.Equal(t, time.Date(2026, 12, 10, 10, 7, 0, 0, time.UTC), record.ConfirmedAt.UTC())
		require.Len(t, record.Lists, 1)
		assert.Equal(t, contractListID, record.Lists[0].ListID)
		require.NotNil(t, record.Lists[0].EndReason)
		assert.Equal(t, common.ConsentEndReasonContactDeleted, *record.Lists[0].EndReason)
		require.NotNil(t, record.KeptUntil)
		assert.Equal(t, "2029-12-31", *record.KeptUntil)
	}

	fromTime := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	toTime := time.Date(2026, 12, 10, 10, 0, 0, 123456000, time.UTC)
	var neverSet uuid.UUID
	// filtered is a read with one filter, or with several.
	filtered := func(name string, params requests.GetConsentRecordsParams, wantFilters url.Values) declaredTransportRow {
		wantQuery := url.Values{"limit": {"100"}}
		for filter, value := range wantFilters {
			wantQuery[filter] = value
		}
		return declaredTransportRow{
			name:      name,
			method:    http.MethodGet,
			path:      recordsPath,
			status:    http.StatusOK,
			response:  recordsPage,
			wantQuery: wantQuery,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ConsentRecordsAPI.GetConsentRecords(context.Background(), contractAccountID, params)
			},
		}
	}

	runDeclaredTransportRows(t, []declaredTransportRow{
		filtered("get consent records of a contact", requests.GetConsentRecordsParams{ContactID: &contractContactID},
			url.Values{"contact_id": {contractContactID.String()}}),
		filtered("get consent records of a list", requests.GetConsentRecordsParams{ListID: &contractListID},
			url.Values{"list_id": {contractListID.String()}}),
		filtered("get consent records of a form", requests.GetConsentRecordsParams{FormID: &contractFormID},
			url.Values{"form_id": {contractFormID.String()}}),
		filtered("get consent records from a time", requests.GetConsentRecordsParams{FromTime: &fromTime},
			url.Values{"from_time": {"2026-12-01T00:00:00Z"}}),
		filtered("get consent records to a time with a fraction of a second", requests.GetConsentRecordsParams{ToTime: &toTime},
			url.Values{"to_time": {"2026-12-10T10:00:00.123456Z"}}),
		filtered("get consent records with every filter", requests.GetConsentRecordsParams{
			Email:     ahasend.String("ada@example.com"),
			ContactID: &contractContactID,
			ListID:    &contractListID,
			FormID:    &contractFormID,
			FromTime:  &fromTime,
			ToTime:    &toTime,
		}, url.Values{
			"email": {"ada@example.com"}, "contact_id": {contractContactID.String()}, "list_id": {contractListID.String()},
			"form_id": {contractFormID.String()}, "from_time": {"2026-12-01T00:00:00Z"}, "to_time": {"2026-12-10T10:00:00.123456Z"},
		}),
		// The API refuses an ID of zeros only. Left out, it would read the
		// records of the whole account.
		filtered("get consent records with IDs that were never set", requests.GetConsentRecordsParams{
			ContactID: &neverSet, ListID: &neverSet, FormID: &neverSet,
		}, url.Values{
			"contact_id": {"00000000-0000-0000-0000-000000000000"},
			"list_id":    {"00000000-0000-0000-0000-000000000000"},
			"form_id":    {"00000000-0000-0000-0000-000000000000"},
		}),
		{
			name:      "get consent records",
			method:    http.MethodGet,
			path:      recordsPath,
			status:    http.StatusOK,
			response:  recordsPage,
			wantQuery: url.Values{"limit": {"100"}},
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ConsentRecordsAPI.GetConsentRecords(context.Background(), contractAccountID, requests.GetConsentRecordsParams{})
			},
			assertResult: func(t *testing.T, result any) {
				page := result.(*responses.PaginatedConsentRecordsResponse)
				require.Len(t, page.Data, 1)
				assertRecord(t, &page.Data[0])
				assert.False(t, page.Pagination.HasMore)
				require.NotNil(t, page.Pagination.PreviousCursor)
			},
		},
		{
			name:      "get consent records of one address",
			method:    http.MethodGet,
			path:      recordsPath,
			status:    http.StatusOK,
			response:  recordsPage,
			wantQuery: url.Values{"limit": {"10"}, "after": {"after-cursor"}, "email": {"Ada+News@Example.com"}},
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ConsentRecordsAPI.GetConsentRecords(context.Background(), contractAccountID, requests.GetConsentRecordsParams{
					Limit: ahasend.Int32(10),
					After: ahasend.String("after-cursor"),
					Email: ahasend.String("Ada+News@Example.com"),
				})
			},
		},
		{
			name:     "get consent record",
			method:   http.MethodGet,
			path:     recordsPath + "/" + contractRecordID.String(),
			status:   http.StatusOK,
			response: consentRecordResponseFixture,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ConsentRecordsAPI.GetConsentRecord(context.Background(), contractAccountID, contractRecordID)
			},
			assertResult: assertRecord,
		},
		{
			name:   "get consent record of own proof",
			method: http.MethodGet,
			path:   recordsPath + "/" + contractRecordID.String(),
			status: http.StatusOK,
			response: `{"object":"consent_record","id":"55555555-5555-4555-8555-555555555555","source":"api","form_id":null,"form_name":null,` +
				`"contact_id":"11111111-1111-4111-8111-111111111111","contact_exists":true,"email":"ada@example.com","language":"",` +
				`"consent_text":"Yes, send me news.","consent_box":false,"page_url":null,"signed_up_at":"2026-12-10T10:00:00Z","signup_ip":null,` +
				`"confirmation_email":null,"confirmed_at":"2026-12-10T10:00:00Z","confirmed_ip":null,` +
				`"lists":[{"list_id":"22222222-2222-4222-8222-222222222222","list_name":"Newsletter","ended_at":null,"end_reason":null}],` +
				`"kept_until":null,"created_at":"2026-12-10T10:01:00Z"}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ConsentRecordsAPI.GetConsentRecord(context.Background(), contractAccountID, contractRecordID)
			},
			assertResult: func(t *testing.T, result any) {
				record := result.(*responses.ConsentRecord)
				assert.Equal(t, common.ConsentRecordSourceAPI, record.Source)
				assert.Nil(t, record.FormID)
				assert.Nil(t, record.FormName)
				assert.Nil(t, record.ConfirmationEmail)
				assert.Nil(t, record.SignupIP)
				require.Len(t, record.Lists, 1)
				assert.Nil(t, record.Lists[0].EndedAt)
				assert.Nil(t, record.Lists[0].EndReason)
				assert.Nil(t, record.KeptUntil)
			},
		},
	})
}

func TestListsAPIEmitsDoubleOptInTransport(t *testing.T) {
	listsPath := "/v2/accounts/" + contractAccountID.String() + "/lists"
	listPath := listsPath + "/" + contractListID.String()
	doubleList := `{"object":"contact_list","id":"22222222-2222-4222-8222-222222222222","created_at":"2026-09-10T10:00:00Z","updated_at":"2026-09-10T11:00:00Z",` +
		`"name":"Newsletter","description":"","tags":[],"opt_in":"double","form_id":"44444444-4444-4444-8444-444444444444","contact_count":0}`
	givenAt := time.Date(2026, 12, 10, 9, 30, 0, 0, time.UTC)
	consent := &requests.ListContactConsent{
		GivenAt: givenAt,
		Text:    "Yes, send me the monthly news.",
		PageURL: ahasend.String("https://example.com/news"),
		IP:      ahasend.String("203.0.113.7"),
	}
	consentJSON := `{"given_at":"2026-12-10T09:30:00Z","text":"Yes, send me the monthly news.","page_url":"https://example.com/news","ip":"203.0.113.7"}`

	runDeclaredTransportRows(t, []declaredTransportRow{
		{
			name:           "create double opt-in list",
			method:         http.MethodPost,
			path:           listsPath,
			status:         http.StatusCreated,
			response:       doubleList,
			idempotencyKey: "create-list",
			wantBody:       `{"name":"Newsletter","opt_in":"double","form_id":"44444444-4444-4444-8444-444444444444"}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ListsAPI.CreateList(context.Background(), contractAccountID, requests.CreateListRequest{
					Name:   "Newsletter",
					OptIn:  ahasend.String(common.OptInDouble),
					FormID: &contractFormID,
				}, WithIdempotencyKey("create-list"))
			},
			assertResult: func(t *testing.T, result any) {
				list := result.(*responses.ContactList)
				assert.Equal(t, common.OptInDouble, list.OptIn)
				require.NotNil(t, list.FormID)
				assert.Equal(t, contractFormID, *list.FormID)
			},
		},
		{
			name:     "update list to single opt-in",
			method:   http.MethodPut,
			path:     listPath,
			status:   http.StatusOK,
			response: listResponseFixture,
			wantBody: `{"opt_in":"single"}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ListsAPI.UpdateList(context.Background(), contractAccountID, contractListID, requests.UpdateListRequest{
					OptIn: ahasend.String(common.OptInSingle),
				})
			},
			assertResult: func(t *testing.T, result any) {
				list := result.(*responses.ContactList)
				assert.Equal(t, common.OptInSingle, list.OptIn)
				assert.Nil(t, list.FormID)
			},
		},
		{
			name:     "upsert list contact naming no status on a double opt-in list",
			method:   http.MethodPut,
			path:     listPath + "/contacts/" + contractContactID.String(),
			status:   http.StatusOK,
			response: listContactResponseFixture[:len(listContactResponseFixture)-1] + `,"confirmation_email":true,"consent_record_id":null}`,
			wantBody: `{}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ListsAPI.UpsertListContact(context.Background(), contractAccountID, contractListID, contractContactID.String(), requests.UpsertListContactRequest{})
			},
			assertResult: func(t *testing.T, result any) {
				membership := result.(*responses.ListContactAddResult)
				assert.Equal(t, contractContactID, membership.ContactID)
				assert.True(t, membership.ConfirmationEmail)
				assert.Nil(t, membership.ConsentRecordID)
			},
		},
		{
			name:     "upsert list contact with own proof",
			method:   http.MethodPut,
			path:     listPath + "/contacts/" + contractContactID.String(),
			status:   http.StatusOK,
			response: listContactResponseFixture[:len(listContactResponseFixture)-1] + `,"confirmation_email":false,"consent_record_id":"55555555-5555-4555-8555-555555555555"}`,
			wantBody: `{"subscription_status":"confirmed","consent":` + consentJSON + `}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ListsAPI.UpsertListContact(context.Background(), contractAccountID, contractListID, contractContactID.String(), requests.UpsertListContactRequest{
					SubscriptionStatus: ahasend.String(requests.ListContactStatusConfirmed),
					Consent:            consent,
				})
			},
			assertResult: func(t *testing.T, result any) {
				membership := result.(*responses.ListContactAddResult)
				assert.False(t, membership.ConfirmationEmail)
				require.NotNil(t, membership.ConsentRecordID)
				assert.Equal(t, contractRecordID, *membership.ConsentRecordID)
			},
		},
		{
			name:   "batch add list contacts with statuses and own proof",
			method: http.MethodPost,
			path:   listPath + "/contacts/batch",
			status: http.StatusOK,
			response: `{"object":"list","added":2,"skipped":0,"failed":1,"data":[` +
				`{"position":0,"email":"ada@example.com","outcome":"added","membership":` + listContactResponseFixture + `,"confirmation_email":true,"consent_record_id":null},` +
				`{"position":1,"id":"11111111-1111-4111-8111-111111111111","outcome":"added","membership":` + listContactResponseFixture + `,"confirmation_email":false,"consent_record_id":"55555555-5555-4555-8555-555555555555"},` +
				`{"position":2,"outcome":"invalid","reason":"consent needs subscription_status confirmed","confirmation_email":false,"consent_record_id":null}]}`,
			idempotencyKey: "batch-list-contacts",
			wantBody: `{"data":[{"email":"ada@example.com"},{"id":"11111111-1111-4111-8111-111111111111","subscription_status":"confirmed","consent":` + consentJSON + `},` +
				`{"email":"bo@example.com","subscription_status":"unconfirmed","consent":` + consentJSON + `}]}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ListsAPI.BatchAddListContacts(context.Background(), contractAccountID, contractListID, requests.BatchAddListContactsRequest{
					Data: []requests.BatchAddListContactInput{
						{Email: ahasend.String("ada@example.com")},
						{ID: &contractContactID, SubscriptionStatus: ahasend.String(requests.ListContactStatusConfirmed), Consent: consent},
						{Email: ahasend.String("bo@example.com"), SubscriptionStatus: ahasend.String(requests.ListContactStatusUnconfirmed), Consent: consent},
					},
				}, WithIdempotencyKey("batch-list-contacts"))
			},
			assertResult: func(t *testing.T, result any) {
				batch := result.(*responses.BatchAddListContactsResponse)
				require.Len(t, batch.Data, 3)
				assert.True(t, batch.Data[0].ConfirmationEmail)
				assert.Nil(t, batch.Data[0].ConsentRecordID)
				require.NotNil(t, batch.Data[1].ConsentRecordID)
				assert.Equal(t, contractRecordID, *batch.Data[1].ConsentRecordID)
				assert.Equal(t, responses.BatchListContactOutcomeInvalid, batch.Data[2].Outcome)
				assert.False(t, batch.Data[2].ConfirmationEmail)
			},
		},
	})

	runDeclaredConflictRows(t, []declaredConflictRow{
		{
			name:    "upsert to a double opt-in list whose form is off",
			status:  http.StatusConflict,
			message: "The form of this list is off. Turn it on to send confirmation emails.",
			call: func(client *APIClient) error {
				_, _, err := client.ListsAPI.UpsertListContact(context.Background(), contractAccountID, contractListID, "ada@example.com", requests.UpsertListContactRequest{})
				return err
			},
			wantType: ErrorTypeConflict,
		},
		{
			name:    "update list to a form that is off",
			status:  http.StatusConflict,
			message: "Turn the form on first.",
			call: func(client *APIClient) error {
				_, _, err := client.ListsAPI.UpdateList(context.Background(), contractAccountID, contractListID, requests.UpdateListRequest{
					OptIn:  ahasend.String(common.OptInDouble),
					FormID: &contractFormID,
				})
				return err
			},
			wantType: ErrorTypeConflict,
		},
	})
}
