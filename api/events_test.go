/*
AhaSend API v2

Testing EventsAPIService against the OpenAPI Prism mock.
*/

package api

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/AhaSend/ahasend-go"
	"github.com/AhaSend/ahasend-go/internal/prismmock"
	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ahasend_EventsAPIService(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION_TESTS") == "true" {
		t.Skip("Skipping API integration tests (SKIP_INTEGRATION_TESTS=true)")
	}
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	configuration := NewConfiguration()
	configuration.Host = prismmock.Addr()
	configuration.Scheme = "http"
	apiClient := NewAPIClientWithConfig(configuration)
	auth := context.WithValue(context.Background(), ContextAccessToken, "test-api-key")
	accountID := uuid.MustParse("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	occurredAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	// Prism answers each operation with its first documented 2xx example, or
	// with values made from the schema when it has none.
	validatePrismResponse := func(t *testing.T, wantStatus int, response any, httpResponse *http.Response, err error) {
		t.Helper()
		require.NoError(t, err)
		require.NotNil(t, httpResponse)
		assert.Equal(t, wantStatus, httpResponse.StatusCode)
		assert.NotNil(t, response)
	}

	t.Run("SendEvent", func(t *testing.T) {
		response, httpResponse, err := apiClient.EventsAPI.SendEvent(auth, accountID, requests.SendEventRequest{
			Event:      "order.created",
			Email:      ahasend.String("ada@example.com"),
			Data:       map[string]any{"order_id": "A-1042", "total": 129.5},
			OccurredAt: &occurredAt,
		}, WithIdempotencyKey("prism-send-event"))
		validatePrismResponse(t, http.StatusAccepted, response, httpResponse, err)
	})

	t.Run("GetEvents", func(t *testing.T) {
		response, httpResponse, err := apiClient.EventsAPI.GetEvents(auth, accountID, requests.GetEventsParams{
			Email: ahasend.String("ada@example.com"),
			Event: ahasend.String("order.created"),
		})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("SendEventBatch", func(t *testing.T) {
		response, httpResponse, err := apiClient.EventsAPI.SendEventBatch(auth, accountID, requests.SendEventBatchRequest{
			Data: []requests.SendEventRequest{
				{Event: "order.created", Email: ahasend.String("ada@example.com")},
				{Event: "order.created", Email: ahasend.String("grace@example.com"), ExternalID: ahasend.String("crm-1042")},
			},
		}, WithIdempotencyKey("prism-send-event-batch"))
		validatePrismResponse(t, http.StatusAccepted, response, httpResponse, err)
	})

	t.Run("GetEventNames", func(t *testing.T) {
		response, httpResponse, err := apiClient.EventsAPI.GetEventNames(auth, accountID)
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("GetEventName", func(t *testing.T) {
		response, httpResponse, err := apiClient.EventsAPI.GetEventName(auth, accountID, "order.created")
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("SaveEventName", func(t *testing.T) {
		response, httpResponse, err := apiClient.EventsAPI.SaveEventName(auth, accountID, "order.created", requests.SaveEventNameRequest{
			Fields: common.EventNameFields{"total": common.EventFieldTypeNumber},
		})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("DeleteEventName", func(t *testing.T) {
		response, httpResponse, err := apiClient.EventsAPI.DeleteEventName(auth, accountID, "order.created")
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})
}
