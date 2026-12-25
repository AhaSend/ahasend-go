/*
AhaSend API v2

Testing FormsAPIService against the OpenAPI Prism mock.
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

func Test_ahasend_FormsAPIService(t *testing.T) {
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
	formID := uuid.MustParse("44444444-4444-4444-8444-444444444444")
	listID := uuid.MustParse("22222222-2222-4222-8222-222222222222")

	// Prism answers each operation with its first documented 2xx example.
	validatePrismResponse := func(t *testing.T, wantStatus int, response any, httpResponse *http.Response, err error) {
		t.Helper()
		require.NoError(t, err)
		require.NotNil(t, httpResponse)
		assert.Equal(t, wantStatus, httpResponse.StatusCode)
		assert.NotNil(t, response)
	}

	t.Run("GetForms", func(t *testing.T) {
		response, httpResponse, err := apiClient.FormsAPI.GetForms(auth, accountID, requests.GetFormsParams{Limit: ahasend.Int32(10)})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("CreateForm", func(t *testing.T) {
		response, httpResponse, err := apiClient.FormsAPI.CreateForm(auth, accountID, requests.CreateFormRequest{
			Name:    "Newsletter sign-up",
			ListIDs: []uuid.UUID{listID},
			From: requests.FormSenderInput{
				Email: ahasend.String("news@example.com"),
				Name:  ahasend.String("Example News"),
			},
			Content: &requests.FormContentInput{
				Heading: ahasend.String("Get our monthly news"),
				Fields: []requests.FormFieldInput{
					{Source: common.FormFieldSourceEmail, Label: "Email", Type: common.FormFieldTypeText, Required: true},
					{Source: common.FormFieldSourceFirstName, Label: "First name", Type: common.FormFieldTypeText},
				},
				PrivacyURL: ahasend.String("https://example.com/privacy"),
				Footer:     []requests.FormFooterLinkInput{{Label: "Imprint", URL: "https://example.com/imprint"}},
			},
			Design: &requests.FormDesignInput{
				Button:      ahasend.String("#0f766e"),
				Corners:     ahasend.Int(8),
				ButtonPlace: ahasend.String(common.FormButtonPlaceBelow),
			},
			Texts: &requests.FormTextsInput{EmailSubject: ahasend.String("Confirm your sign-up")},
			Translations: map[string]requests.FormTranslationInput{"de": {
				Content: &requests.FormTranslationContentInput{
					Heading: ahasend.String("Unsere News, jeden Monat"),
					Fields:  map[string]requests.FormFieldTextsInput{common.FormFieldSourceEmail: {Label: ahasend.String("E-Mail")}},
				},
			}},
			UnsubscribePage: &requests.FormUnsubscribePageInput{
				Enabled: ahasend.Bool(true),
				Texts:   map[string]*string{common.FormUnsubscribeTextHeading: ahasend.String("Leaving so soon?")},
			},
			After: ahasend.String(common.FormAfterMessage),
		}, WithIdempotencyKey("prism-create-form"))
		validatePrismResponse(t, http.StatusCreated, response, httpResponse, err)
	})

	t.Run("GetForm", func(t *testing.T) {
		response, httpResponse, err := apiClient.FormsAPI.GetForm(auth, accountID, formID)
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("UpdateForm", func(t *testing.T) {
		response, httpResponse, err := apiClient.FormsAPI.UpdateForm(auth, accountID, formID, requests.UpdateFormRequest{
			Name:        ahasend.String("Newsletter"),
			RedirectURL: ahasend.String(""),
			Content:     &requests.FormContentInput{Notes: ahasend.String(""), Footer: []requests.FormFooterLinkInput{}},
			Design:      &requests.FormDesignInput{Image: ahasend.String("")},
			Translations: map[string]*requests.FormTranslationInput{
				"de": {UnsubscribePage: &requests.FormTranslationUnsubscribePageInput{
					Texts: map[string]*string{common.FormUnsubscribeTextNote: ahasend.String(""), common.FormUnsubscribeTextDone: nil},
				}},
				"fr": nil,
			},
			UnsubscribePage: &requests.FormUnsubscribePageInput{
				Texts: map[string]*string{common.FormUnsubscribeTextNote: ahasend.String(""), common.FormUnsubscribeTextDone: nil},
			},
		}, WithIdempotencyKey("prism-update-form"))
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("DeleteForm", func(t *testing.T) {
		response, httpResponse, err := apiClient.FormsAPI.DeleteForm(auth, accountID, formID)
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("PublishForm", func(t *testing.T) {
		response, httpResponse, err := apiClient.FormsAPI.PublishForm(auth, accountID, formID, WithIdempotencyKey("prism-publish-form"))
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("TurnOnForm", func(t *testing.T) {
		response, httpResponse, err := apiClient.FormsAPI.TurnOnForm(auth, accountID, formID)
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("TurnOffForm", func(t *testing.T) {
		response, httpResponse, err := apiClient.FormsAPI.TurnOffForm(auth, accountID, formID)
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("GetFormSignups", func(t *testing.T) {
		fromTime := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
		toTime := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
		response, httpResponse, err := apiClient.FormsAPI.GetFormSignups(auth, accountID, formID, requests.GetFormSignupsParams{
			Limit:    ahasend.Int32(10),
			Email:    ahasend.String("ada@example.com"),
			Status:   ahasend.String(common.FormSignupStatusWaiting),
			FromTime: &fromTime,
			ToTime:   &toTime,
		})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})
}
