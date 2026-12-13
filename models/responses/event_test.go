package responses

import (
	"encoding/json"
	"testing"

	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEventNameDecodesTheDayOfItsLastEvent(t *testing.T) {
	day := "2026-12-08"

	tests := []struct {
		name string
		json string
		want *string
	}{
		{name: "a day", json: `"2026-12-08"`, want: &day},
		{name: "no event", json: `null`, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var name EventName
			require.NoError(t, json.Unmarshal([]byte(`{"object":"event_name","name":"order.created","fields":{"total":"number"},"last_event_on":`+tt.json+`}`), &name))

			assert.Equal(t, tt.want, name.LastEventOn)
			assert.Equal(t, common.EventNameFields{"total": common.EventFieldTypeNumber}, name.Fields)
		})
	}
}

func TestBatchEventResultDecodesAFailedEvent(t *testing.T) {
	var result BatchEventResult
	require.NoError(t, json.Unmarshal([]byte(`{"position":2,"outcome":"failed","reason":"the event has no contact"}`), &result))

	assert.Equal(t, 2, result.Position)
	assert.Equal(t, common.EventOutcomeFailed, result.Outcome)
	assert.Nil(t, result.ID)
	assert.Equal(t, "the event has no contact", result.Reason)
}
