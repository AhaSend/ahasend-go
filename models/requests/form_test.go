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
	}

	encoded, err := json.Marshal(request)

	require.NoError(t, err)
	assert.JSONEq(t, `{"content":{"footer":[]},"design":{"logo":null}}`, string(encoded))
}
