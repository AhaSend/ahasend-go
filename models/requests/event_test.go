package requests

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSendEventRequestSendsOnlyTheFieldsThatAreSet(t *testing.T) {
	email := "ada@example.com"

	encoded, err := json.Marshal(SendEventRequest{Event: "order.created", Email: &email})
	require.NoError(t, err)

	var body map[string]any
	require.NoError(t, json.Unmarshal(encoded, &body))
	assert.Equal(t, map[string]any{"event": "order.created", "email": "ada@example.com"}, body)
}

func TestSendEventRequestWritesOccurredAtAsRFC3339(t *testing.T) {
	occurredAt := time.Date(2026, 12, 8, 9, 30, 0, 0, time.FixedZone("CET", 3600))

	encoded, err := json.Marshal(SendEventRequest{Event: "order.created", OccurredAt: &occurredAt})
	require.NoError(t, err)
	assert.Contains(t, string(encoded), `"occurred_at":"2026-12-08T09:30:00+01:00"`)
}

func TestSaveEventNameRequestWithoutFieldsSendsAnEmptyObject(t *testing.T) {
	encoded, err := json.Marshal(SaveEventNameRequest{})
	require.NoError(t, err)
	assert.JSONEq(t, `{"fields":{}}`, string(encoded))
}
