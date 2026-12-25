/*
AhaSend API v2

Testing ConsentRecordsAPIService against the OpenAPI Prism mock.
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
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ahasend_ConsentRecordsAPIService(t *testing.T) {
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
	recordID := uuid.MustParse("55555555-5555-4555-8555-555555555555")

	// Prism answers each operation with its first documented 2xx example.
	validatePrismResponse := func(t *testing.T, wantStatus int, response any, httpResponse *http.Response, err error) {
		t.Helper()
		require.NoError(t, err)
		require.NotNil(t, httpResponse)
		assert.Equal(t, wantStatus, httpResponse.StatusCode)
		assert.NotNil(t, response)
	}

	t.Run("GetConsentRecords", func(t *testing.T) {
		contactID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
		listID := uuid.MustParse("22222222-2222-4222-8222-222222222222")
		formID := uuid.MustParse("44444444-4444-4444-8444-444444444444")
		fromTime := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
		toTime := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
		response, httpResponse, err := apiClient.ConsentRecordsAPI.GetConsentRecords(auth, accountID, requests.GetConsentRecordsParams{
			Email:     ahasend.String("ada@example.com"),
			ContactID: &contactID,
			ListID:    &listID,
			FormID:    &formID,
			FromTime:  &fromTime,
			ToTime:    &toTime,
			Limit:     ahasend.Int32(10),
		})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("GetConsentRecord", func(t *testing.T) {
		response, httpResponse, err := apiClient.ConsentRecordsAPI.GetConsentRecord(auth, accountID, recordID)
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})
}
