/*
AhaSend API v2

Testing ContactFieldsAPIService against the OpenAPI Prism mock.
*/

package api

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/AhaSend/ahasend-go"
	"github.com/AhaSend/ahasend-go/internal/prismmock"
	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ahasend_ContactFieldsAPIService(t *testing.T) {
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

	// Prism answers each operation with its first documented 2xx example, or
	// with values made from the schema when it has none.
	validatePrismResponse := func(t *testing.T, wantStatus int, response any, httpResponse *http.Response, err error) {
		t.Helper()
		require.NoError(t, err)
		require.NotNil(t, httpResponse)
		assert.Equal(t, wantStatus, httpResponse.StatusCode)
		assert.NotNil(t, response)
	}

	t.Run("GetContactFields", func(t *testing.T) {
		response, httpResponse, err := apiClient.ContactFieldsAPI.GetContactFields(auth, accountID)
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("CreateContactField", func(t *testing.T) {
		response, httpResponse, err := apiClient.ContactFieldsAPI.CreateContactField(auth, accountID, requests.CreateContactFieldRequest{
			Key:   "plan_tier",
			Label: ahasend.String("Plan tier"),
			Type:  common.ContactFieldTypeString,
		}, WithIdempotencyKey("prism-create-contact-field"))
		validatePrismResponse(t, http.StatusCreated, response, httpResponse, err)
	})

	t.Run("GetContactField", func(t *testing.T) {
		response, httpResponse, err := apiClient.ContactFieldsAPI.GetContactField(auth, accountID, "plan_tier")
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("UpdateContactField", func(t *testing.T) {
		response, httpResponse, err := apiClient.ContactFieldsAPI.UpdateContactField(auth, accountID, "plan_tier", requests.UpdateContactFieldRequest{
			Label: "Plan level",
		})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("DeleteContactField", func(t *testing.T) {
		response, httpResponse, err := apiClient.ContactFieldsAPI.DeleteContactField(auth, accountID, "plan_tier")
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})
}
