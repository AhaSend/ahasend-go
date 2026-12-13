package requests

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateContactRequestRejectsNullAttributeValues(t *testing.T) {
	var nilString *string
	var nilMap map[string]any
	var nilSlice []any

	tests := []struct {
		name       string
		attributes map[string]any
		wantError  bool
	}{
		{name: "canonical scalars", attributes: map[string]any{"name": "Ada", "score": 12.5, "active": true}},
		{name: "untyped null", attributes: map[string]any{"obsolete": nil}, wantError: true},
		{name: "typed nil pointer", attributes: map[string]any{"obsolete": nilString}, wantError: true},
		{name: "typed nil map", attributes: map[string]any{"obsolete": nilMap}, wantError: true},
		{name: "typed nil slice", attributes: map[string]any{"obsolete": nilSlice}, wantError: true},
		{name: "raw JSON null", attributes: map[string]any{"obsolete": json.RawMessage("null")}, wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := (CreateContactRequest{Email: "person@example.com", Attributes: tt.attributes}).Validate()
			if tt.wantError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "must not be null")
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestContactMutationRequestsPreserveNullAttributes(t *testing.T) {
	tests := []struct {
		name    string
		request any
	}{
		{
			name: "update",
			request: UpdateContactRequest{
				Attributes: map[string]any{"obsolete": nil},
			},
		},
		{
			name: "batch",
			request: BatchUpsertContactsRequest{Data: []BatchUpsertContactInput{
				{Email: "person@example.com", Attributes: map[string]any{"obsolete": nil}},
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(tt.request)
			require.NoError(t, err)
			assert.Contains(t, string(encoded), `"obsolete":null`)
		})
	}
}

func TestUpdateContactRequestSendsExplicitZeroValues(t *testing.T) {
	cleared := ""
	resubscribe := false

	encoded, err := json.Marshal(UpdateContactRequest{
		FirstName:    &cleared,
		Unsubscribed: &resubscribe,
	})
	require.NoError(t, err)

	var body map[string]any
	require.NoError(t, json.Unmarshal(encoded, &body))
	assert.Equal(t, map[string]any{"first_name": "", "unsubscribed": false}, body)
}

func TestContactRequestsSendLanguageOnlyWhenSet(t *testing.T) {
	german := "German"
	cleared := ""

	tests := []struct {
		name    string
		request any
		want    string
		absent  bool
	}{
		{name: "create with a language", request: CreateContactRequest{Email: "person@example.com", Language: &german}, want: `"language":"German"`},
		{name: "create without a language", request: CreateContactRequest{Email: "person@example.com"}, absent: true},
		{name: "update that removes the language", request: UpdateContactRequest{Language: &cleared}, want: `"language":""`},
		{name: "update that leaves the language", request: UpdateContactRequest{}, absent: true},
		{name: "batch with a language", request: BatchUpsertContactInput{Email: "person@example.com", Language: &german}, want: `"language":"German"`},
		{name: "batch that leaves the language", request: BatchUpsertContactInput{Email: "person@example.com"}, absent: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(tt.request)
			require.NoError(t, err)
			if tt.absent {
				assert.NotContains(t, string(encoded), `"language"`)
				return
			}
			assert.Contains(t, string(encoded), tt.want)
		})
	}
}

func TestContactRequestsSendExternalIDOnlyWhenSet(t *testing.T) {
	externalID := "crm-1042"
	cleared := ""

	tests := []struct {
		name    string
		request any
		want    string
		absent  bool
	}{
		{name: "create with an external ID", request: CreateContactRequest{Email: "person@example.com", ExternalID: &externalID}, want: `"external_id":"crm-1042"`},
		{name: "create with an empty external ID", request: CreateContactRequest{Email: "person@example.com", ExternalID: &cleared}, want: `"external_id":""`},
		{name: "create without an external ID", request: CreateContactRequest{Email: "person@example.com"}, absent: true},
		{name: "update that sets the external ID", request: UpdateContactRequest{ExternalID: &externalID}, want: `"external_id":"crm-1042"`},
		{name: "update that removes the external ID", request: UpdateContactRequest{ExternalID: &cleared}, want: `"external_id":""`},
		{name: "update that leaves the external ID", request: UpdateContactRequest{}, absent: true},
		{name: "batch with an external ID", request: BatchUpsertContactInput{Email: "person@example.com", ExternalID: &externalID}, want: `"external_id":"crm-1042"`},
		{name: "batch that removes the external ID", request: BatchUpsertContactInput{Email: "person@example.com", ExternalID: &cleared}, want: `"external_id":""`},
		{name: "batch that leaves the external ID", request: BatchUpsertContactInput{Email: "person@example.com"}, absent: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(tt.request)
			require.NoError(t, err)
			if tt.absent {
				assert.NotContains(t, string(encoded), `"external_id"`)
				return
			}
			assert.Contains(t, string(encoded), tt.want)
		})
	}
}
