/*
AhaSend API v2

Testing AutomationsAPIService against the OpenAPI Prism mock.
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

func Test_ahasend_AutomationsAPIService(t *testing.T) {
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
	automationID := uuid.MustParse("eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee")
	runID := uuid.MustParse("ffffffff-ffff-4fff-8fff-ffffffffffff")
	rawEmail := "User+Tag@Example.COM"
	fromTime := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	toTime := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	definition := common.AutomationDefinition{
		SchemaVersion: common.AutomationSchemaVersion,
		Triggers: []common.AutomationTrigger{
			{Event: &common.AutomationEventTrigger{
				Event: "order.created",
				Filter: &common.AutomationConditionGroup{
					Match: common.AutomationMatchAll,
					Conditions: []common.AutomationConditionRule{
						{Condition: &common.AutomationCondition{
							Field: "event.data.total",
							Op:    common.SegmentOpGreater,
							Value: &common.AutomationValue{Number: ahasend.Float64(100)},
						}},
					},
				},
			}},
		},
		Entry: &common.AutomationEntry{
			Mode: common.AutomationEntryOnce,
			Key:  "trigger.data.order_id",
		},
		Start: "wait",
		Steps: []common.AutomationStep{
			{Delay: &common.AutomationDelayStep{
				ID:     "wait",
				Config: &common.AutomationDelayConfig{Duration: "1d"},
				Next:   map[string]string{common.AutomationNextDefault: "store_order"},
			}},
			{UpdateContact: &common.AutomationUpdateContactStep{
				ID: "store_order",
				Config: &common.AutomationUpdateContactConfig{
					Fields: map[string]*common.AutomationValue{
						"attributes.last_order": {Path: &common.AutomationPathValue{Path: "trigger.data.order_id"}},
					},
				},
			}},
		},
	}

	// Prism answers each operation with its first documented 2xx example, or
	// with values made from the schema when it has none.
	validatePrismResponse := func(t *testing.T, wantStatus int, response any, httpResponse *http.Response, err error) {
		t.Helper()
		require.NoError(t, err)
		require.NotNil(t, httpResponse)
		assert.Equal(t, wantStatus, httpResponse.StatusCode)
		assert.NotNil(t, response)
	}

	t.Run("GetAutomations", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.GetAutomations(auth, accountID, requests.GetAutomationsParams{})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("CreateAutomation", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.CreateAutomation(auth, accountID, requests.CreateAutomationRequest{
			Name:       "Order follow-up",
			Type:       common.AutomationTypeTransactional,
			Timezone:   ahasend.String("Europe/Berlin"),
			Definition: &definition,
		}, WithIdempotencyKey("prism-create-automation"))
		validatePrismResponse(t, http.StatusCreated, response, httpResponse, err)
	})

	t.Run("PreviewAutomation", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.PreviewAutomation(auth, accountID, requests.PreviewAutomationRequest{
			Type:       common.AutomationTypeTransactional,
			Definition: definition,
			FromTime:   &fromTime,
			ToTime:     &toTime,
		})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("SimulateAutomation", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.SimulateAutomation(auth, accountID, requests.SimulateAutomationRequest{
			Type:       common.AutomationTypeTransactional,
			Definition: definition,
			Email:      ahasend.String("ada@example.com"),
			Data:       map[string]any{"order_id": "A-1042", "total": 129.5},
		})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("GetAutomation", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.GetAutomation(auth, accountID, automationID)
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("UpdateAutomation", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.UpdateAutomation(auth, accountID, automationID, requests.UpdateAutomationRequest{
			Name:       ahasend.String("Order follow-up"),
			Definition: &definition,
		}, WithIfMatchRevision(1))
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("DeleteAutomation", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.DeleteAutomation(auth, accountID, automationID)
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("PublishAutomation", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.PublishAutomation(auth, accountID, automationID, WithIfMatchRevision(1))
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("PauseAutomation", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.PauseAutomation(auth, accountID, automationID)
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("ResumeAutomation", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.ResumeAutomation(auth, accountID, automationID)
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("StopAutomation", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.StopAutomation(auth, accountID, automationID)
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("CancelAutomationRuns", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.CancelAutomationRuns(auth, accountID, automationID)
		validatePrismResponse(t, http.StatusAccepted, response, httpResponse, err)
	})

	t.Run("GetAutomationVersions", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.GetAutomationVersions(auth, accountID, automationID, requests.GetAutomationVersionsParams{})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("GetAutomationStatistics", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.GetAutomationStatistics(auth, accountID, automationID, requests.GetAutomationStatisticsParams{
			FromTime: &fromTime,
			ToTime:   &toTime,
		})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("TestAutomation", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.TestAutomation(auth, accountID, automationID, requests.TestAutomationRequest{
			Version: common.AutomationVersionDraft,
			Email:   ahasend.String("ada@example.com"),
			Data:    map[string]any{"order_id": "A-1042", "total": 129.5},
			Sandbox: ahasend.Bool(true),
		}, WithIdempotencyKey("prism-test-automation"))
		validatePrismResponse(t, http.StatusCreated, response, httpResponse, err)
	})

	t.Run("GetAutomationRuns", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.GetAutomationRuns(auth, accountID, automationID, requests.GetAutomationRunsParams{
			Status: ahasend.String(common.AutomationRunStatusActive),
		})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("GetAutomationRun", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.GetAutomationRun(auth, accountID, automationID, runID)
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("CancelAutomationRun", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.CancelAutomationRun(auth, accountID, automationID, runID)
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("SkipAutomationRunWait", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.SkipAutomationRunWait(auth, accountID, automationID, runID, requests.AutomationRunSkipWaitRequest{
			StepID: "wait",
		})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("SendAutomationRunEvent", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.SendAutomationRunEvent(auth, accountID, automationID, runID, requests.AutomationRunEventRequest{
			StepID: "wait_paid",
			Data:   map[string]any{"order_id": "A-1042"},
		})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})

	t.Run("GetContactAutomationRuns", func(t *testing.T) {
		response, httpResponse, err := apiClient.AutomationsAPI.GetContactAutomationRuns(auth, accountID, rawEmail, requests.GetContactAutomationRunsParams{})
		validatePrismResponse(t, http.StatusOK, response, httpResponse, err)
	})
}
