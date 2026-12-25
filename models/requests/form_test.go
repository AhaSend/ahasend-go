package requests

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormRequestsEncodeOnlyNamedFields(t *testing.T) {
	empty := ""
	url := "https://media.example.com/hero.png"
	zero := 0
	off := false
	on := true
	heading := "Hallo"
	german := "de"
	sender := "news@example.com"
	listID := uuid.MustParse("22222222-2222-4222-8222-222222222222")

	tests := []struct {
		name    string
		request any
		want    string
	}{
		{
			name:    "create with the required fields",
			request: CreateFormRequest{Name: "News", ListIDs: []uuid.UUID{listID}, From: FormSenderInput{Email: &sender}},
			want:    `{"name":"News","list_ids":["22222222-2222-4222-8222-222222222222"],"from":{"email":"news@example.com"}}`,
		},
		{name: "update naming nothing", request: UpdateFormRequest{}, want: `{}`},
		{name: "update with a nil list", request: UpdateFormRequest{ListIDs: nil}, want: `{}`},
		{name: "update with an empty list", request: UpdateFormRequest{ListIDs: []uuid.UUID{}}, want: `{"list_ids":[]}`},
		{name: "update emptying a text", request: UpdateFormRequest{RedirectURL: &empty}, want: `{"redirect_url":""}`},
		{name: "content naming nothing", request: FormContentInput{}, want: `{}`},
		{name: "content emptying the fields and the footer", request: FormContentInput{Fields: []FormFieldInput{}, Footer: []FormFooterLinkInput{}}, want: `{"fields":[],"footer":[]}`},
		{name: "content emptying a text", request: FormContentInput{Notes: &empty}, want: `{"notes":""}`},
		{name: "design naming nothing", request: FormDesignInput{}, want: `{}`},
		{name: "design removing the pictures", request: FormDesignInput{Image: &empty, Logo: &empty}, want: `{"image":null,"logo":null}`},
		{name: "design setting a picture", request: FormDesignInput{Image: &url}, want: `{"image":"https://media.example.com/hero.png"}`},
		{name: "design with zero and false", request: FormDesignInput{ImageShade: &zero, Corners: &zero, Card: &off, EmbedClear: &off}, want: `{"image_shade":0,"corners":0,"card":false,"embed_clear":false}`},
		{name: "texts naming one", request: FormTextsInput{EmailSubject: &empty}, want: `{"email_subject":""}`},
		{
			name: "create with other languages",
			request: CreateFormRequest{
				Name: "News", ListIDs: []uuid.UUID{listID}, From: FormSenderInput{Email: &sender},
				Translations: map[string]FormTranslationInput{
					"de": {Content: &FormTranslationContentInput{Heading: &heading}},
					"fr": {},
				},
			},
			want: `{"name":"News","list_ids":["22222222-2222-4222-8222-222222222222"],"from":{"email":"news@example.com"},` +
				`"translations":{"de":{"content":{"heading":"Hallo"}},"fr":{}}}`,
		},
		{name: "update with nil translations", request: UpdateFormRequest{Translations: nil}, want: `{}`},
		{name: "update with no translation", request: UpdateFormRequest{Translations: map[string]*FormTranslationInput{}}, want: `{}`},
		{name: "update adding a language that names no text", request: UpdateFormRequest{Translations: map[string]*FormTranslationInput{"de": {}}}, want: `{"translations":{"de":{}}}`},
		{name: "update removing a language", request: UpdateFormRequest{Translations: map[string]*FormTranslationInput{"fr": nil}}, want: `{"translations":{"fr":null}}`},
		{
			name: "update changing one language and removing another",
			request: UpdateFormRequest{Translations: map[string]*FormTranslationInput{
				"de": {Texts: &FormTextsInput{ThanksText: &heading}},
				"fr": nil,
			}},
			want: `{"translations":{"de":{"texts":{"thanks_text":"Hallo"}},"fr":null}}`,
		},
		{
			name:    "update with a new default language and the removal of the old one",
			request: UpdateFormRequest{Language: &german, Translations: map[string]*FormTranslationInput{"en": nil}},
			want:    `{"language":"de","translations":{"en":null}}`,
		},
		{name: "translation naming nothing", request: FormTranslationInput{}, want: `{}`},
		{name: "content of a translation naming nothing", request: FormTranslationContentInput{}, want: `{}`},
		{
			name: "content of a translation with the texts of fields",
			request: FormTranslationContentInput{Overline: &empty, Fields: map[string]FormFieldTextsInput{
				"email":      {Label: &heading},
				"field_city": {Placeholder: &empty},
			}},
			want: `{"overline":"","fields":{"email":{"label":"Hallo"},"field_city":{"placeholder":""}}}`,
		},
		{name: "unsubscribe page naming nothing", request: FormUnsubscribePageInput{}, want: `{}`},
		{name: "unsubscribe page turned on", request: FormUnsubscribePageInput{Enabled: &on}, want: `{"enabled":true}`},
		{name: "unsubscribe page turned off", request: FormUnsubscribePageInput{Enabled: &off}, want: `{"enabled":false}`},
		{
			name:    "unsubscribe page with a text, an empty one and one taken back",
			request: FormUnsubscribePageInput{Texts: map[string]*string{"heading": &heading, "note": &empty, "done": nil}},
			want:    `{"texts":{"heading":"Hallo","note":"","done":null}}`,
		},
		{
			name:    "unsubscribe page of a translation with an empty text and one taken back",
			request: FormTranslationUnsubscribePageInput{Texts: map[string]*string{"note": &empty, "done": nil}},
			want:    `{"texts":{"note":"","done":null}}`,
		},
		{name: "field with the required parts", request: FormFieldInput{Source: "email", Label: "Email", Type: "text", Required: true}, want: `{"source":"email","label":"Email","type":"text","required":true}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(tt.request)

			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(encoded))
		})
	}
}

func TestUpdateFormRequestEncodesNestedInputs(t *testing.T) {
	empty := ""
	request := UpdateFormRequest{
		Content: &FormContentInput{Footer: []FormFooterLinkInput{}},
		Design:  &FormDesignInput{Logo: &empty},
		Translations: map[string]*FormTranslationInput{
			"de": {UnsubscribePage: &FormTranslationUnsubscribePageInput{Texts: map[string]*string{"note": &empty, "done": nil}}},
			"fr": nil,
		},
		UnsubscribePage: &FormUnsubscribePageInput{Texts: map[string]*string{"note": &empty, "done": nil}},
	}

	encoded, err := json.Marshal(request)

	require.NoError(t, err)
	assert.JSONEq(t, `{"content":{"footer":[]},"design":{"logo":null},`+
		`"translations":{"de":{"unsubscribe_page":{"texts":{"note":"","done":null}}},"fr":null},`+
		`"unsubscribe_page":{"texts":{"note":"","done":null}}}`, string(encoded))
}
