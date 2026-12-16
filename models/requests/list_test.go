package requests

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListRequestsEncodeOnlyNamedFields(t *testing.T) {
	empty := ""
	noTags := []string{}
	status := ListContactStatusUnsubscribed
	email := "person@example.com"
	id := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	single := "single"
	double := "double"
	confirmed := ListContactStatusConfirmed
	formID := uuid.MustParse("44444444-4444-4444-8444-444444444444")
	consent := &ListContactConsent{
		GivenAt: time.Date(2026, 12, 10, 9, 30, 0, 0, time.UTC),
		Text:    "Yes, send me the monthly news.",
	}

	tests := []struct {
		name    string
		request any
		want    string
	}{
		{name: "create with name only", request: CreateListRequest{Name: "Newsletter"}, want: `{"name":"Newsletter"}`},
		{name: "update naming nothing", request: UpdateListRequest{}, want: `{}`},
		{name: "update clearing description and tags", request: UpdateListRequest{Description: &empty, Tags: &noTags}, want: `{"description":"","tags":[]}`},
		{name: "upsert naming no status", request: UpsertListContactRequest{}, want: `{}`},
		{name: "upsert naming a status", request: UpsertListContactRequest{SubscriptionStatus: &status}, want: `{"subscription_status":"unsubscribed"}`},
		{name: "batch entry by email", request: BatchAddListContactInput{Email: &email}, want: `{"email":"person@example.com"}`},
		{name: "batch entry by id", request: BatchAddListContactInput{ID: &id}, want: `{"id":"11111111-1111-4111-8111-111111111111"}`},
		{name: "create with double opt-in", request: CreateListRequest{Name: "Newsletter", OptIn: &double, FormID: &formID}, want: `{"name":"Newsletter","opt_in":"double","form_id":"44444444-4444-4444-8444-444444444444"}`},
		{name: "update to single opt-in", request: UpdateListRequest{OptIn: &single}, want: `{"opt_in":"single"}`},
		{name: "upsert with consent and no page or address", request: UpsertListContactRequest{SubscriptionStatus: &confirmed, Consent: consent}, want: `{"subscription_status":"confirmed","consent":{"given_at":"2026-12-10T09:30:00Z","text":"Yes, send me the monthly news."}}`},
		{name: "batch entry with status and consent", request: BatchAddListContactInput{Email: &email, SubscriptionStatus: &confirmed, Consent: consent}, want: `{"email":"person@example.com","subscription_status":"confirmed","consent":{"given_at":"2026-12-10T09:30:00Z","text":"Yes, send me the monthly news."}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(tt.request)

			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(encoded))
		})
	}
}
