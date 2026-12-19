package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/AhaSend/ahasend-go"
	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/AhaSend/ahasend-go/models/responses"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// The tests in this file check ContactFieldsAPI, EventsAPI and
// AutomationsAPI against the bundled specification, and the requests that
// they send against what it declares.

// declaredOperation is what the bundled specification declares for one
// operation.
type declaredOperation struct {
	path        string
	method      string
	operationID string
	scopes      []string
	// idempotent is whether the operation takes an Idempotency-Key.
	idempotent bool
	// conflict is the response that a 409 of an idempotent operation refers
	// to.
	conflict string
	// ifMatch is whether the operation takes the If-Match header.
	ifMatch  bool
	statuses []string
}

// assertDeclaredOperations checks each operation's ID, Go sample, scopes,
// statuses, Idempotency-Key and If-Match against the bundled specification.
func assertDeclaredOperations(t *testing.T, operations []declaredOperation) {
	t.Helper()

	contents, err := os.ReadFile("../openapi/openapi.yaml")
	require.NoError(t, err)

	type operationSpec struct {
		OperationID string                      `yaml:"operationId"`
		CodeSamples []struct{ Lang string }     `yaml:"x-code-samples"`
		Security    []map[string][]string       `yaml:"security"`
		Responses   map[string]responseContract `yaml:"responses"`
		Parameters  []struct {
			Ref string `yaml:"$ref"`
		} `yaml:"parameters"`
	}
	var spec struct {
		Paths map[string]map[string]operationSpec `yaml:"paths"`
	}
	require.NoError(t, yaml.Unmarshal(contents, &spec))

	for _, tt := range operations {
		t.Run(tt.operationID, func(t *testing.T) {
			path, ok := spec.Paths[tt.path]
			require.True(t, ok)
			operation, ok := path[tt.method]
			require.True(t, ok)
			assert.Equal(t, tt.operationID, operation.OperationID)

			var goSamples int
			for _, sample := range operation.CodeSamples {
				if sample.Lang == "go" {
					goSamples++
				}
			}
			assert.Equal(t, 1, goSamples)

			assert.Equal(t, []map[string][]string{{"BearerAuth": tt.scopes}}, operation.Security)

			actualStatuses := make([]string, 0, len(operation.Responses))
			for status := range operation.Responses {
				actualStatuses = append(actualStatuses, status)
			}
			sort.Strings(actualStatuses)
			assert.Equal(t, tt.statuses, actualStatuses)

			var takesIdempotencyKey, takesIfMatch bool
			for _, parameter := range operation.Parameters {
				switch parameter.Ref {
				case "#/components/parameters/IdempotencyKey":
					takesIdempotencyKey = true
				case "#/components/parameters/AutomationIfMatch":
					takesIfMatch = true
				}
			}
			assert.Equal(t, tt.idempotent, takesIdempotencyKey)
			assert.Equal(t, tt.ifMatch, takesIfMatch)
			if tt.idempotent {
				for status, response := range operation.Responses {
					if strings.HasPrefix(status, "2") {
						assert.Contains(t, response.Headers, "Idempotent-Replayed")
					}
				}
				assert.Equal(t, tt.conflict, operation.Responses["409"].Ref)
				assert.Equal(t, "#/components/responses/IdempotencyPayloadMismatch", operation.Responses["422"].Ref)
			} else if conflict, ok := operation.Responses["409"]; ok {
				assert.Empty(t, conflict.Ref)
				assert.Empty(t, conflict.Headers)
			}
		})
	}
}

const (
	contactFieldsSpecPath = "/v2/accounts/{account_id}/contact-fields"
	contactFieldSpecPath  = contactFieldsSpecPath + "/{key}"
	eventsSpecPath        = "/v2/accounts/{account_id}/events"
	eventNamesSpecPath    = eventsSpecPath + "/names"
	eventNameSpecPath     = eventNamesSpecPath + "/{name}"
	automationsSpecPath   = "/v2/accounts/{account_id}/automations"
	automationSpecPath    = automationsSpecPath + "/{automation_id}"
	automationRunSpecPath = automationSpecPath + "/runs/{run_id}"

	idempotencyConflictRef = "#/components/responses/IdempotencyConflict"
)

func TestOpenAPIContactFieldOperationsAndResponses(t *testing.T) {
	assertDeclaredOperations(t, []declaredOperation{
		{path: contactFieldsSpecPath, method: "get", operationID: "getContactFields", scopes: []string{"contact-fields:read"}, statuses: []string{"200", "400", "401", "403", "429", "500"}},
		{path: contactFieldsSpecPath, method: "post", operationID: "createContactField", scopes: []string{"contact-fields:write"}, idempotent: true, conflict: "#/components/responses/ContactFieldCreateConflict", statuses: []string{"201", "400", "401", "403", "409", "422", "429", "500"}},
		{path: contactFieldSpecPath, method: "get", operationID: "getContactField", scopes: []string{"contact-fields:read"}, statuses: []string{"200", "400", "401", "403", "404", "429", "500"}},
		{path: contactFieldSpecPath, method: "put", operationID: "updateContactField", scopes: []string{"contact-fields:write"}, statuses: []string{"200", "400", "401", "403", "404", "409", "429", "500"}},
		{path: contactFieldSpecPath, method: "delete", operationID: "deleteContactField", scopes: []string{"contact-fields:delete"}, statuses: []string{"200", "400", "401", "403", "404", "409", "429", "500"}},
	})
}

func TestOpenAPIEventOperationsAndResponses(t *testing.T) {
	assertDeclaredOperations(t, []declaredOperation{
		{path: eventsSpecPath, method: "post", operationID: "sendEvent", scopes: []string{"events:send"}, idempotent: true, conflict: idempotencyConflictRef, statuses: []string{"202", "400", "401", "403", "409", "413", "422", "429", "500"}},
		{path: eventsSpecPath, method: "get", operationID: "getEvents", scopes: []string{"events:read", "contacts:read"}, statuses: []string{"200", "400", "401", "403", "404", "429", "500", "503"}},
		{path: eventsSpecPath + "/batch", method: "post", operationID: "sendEventBatch", scopes: []string{"events:send"}, idempotent: true, conflict: idempotencyConflictRef, statuses: []string{"202", "400", "401", "403", "409", "413", "422", "429", "500"}},
		{path: eventNamesSpecPath, method: "get", operationID: "getEventNames", scopes: []string{"events:read"}, statuses: []string{"200", "400", "401", "403", "429", "500"}},
		{path: eventNameSpecPath, method: "get", operationID: "getEventName", scopes: []string{"events:read"}, statuses: []string{"200", "400", "401", "403", "404", "429", "500"}},
		{path: eventNameSpecPath, method: "put", operationID: "saveEventName", scopes: []string{"events:write"}, statuses: []string{"200", "400", "401", "403", "413", "429", "500"}},
		{path: eventNameSpecPath, method: "delete", operationID: "deleteEventName", scopes: []string{"events:delete"}, statuses: []string{"200", "400", "401", "403", "404", "409", "429", "500"}},
	})
}

func TestOpenAPIAutomationOperationsAndResponses(t *testing.T) {
	var (
		read          = []string{"automations:read"}
		readContacts  = []string{"automations:read", "contacts:read"}
		write         = []string{"automations:write"}
		writeContacts = []string{"automations:write", "contacts:read"}
		deleteScope   = []string{"automations:delete"}

		get           = []string{"200", "400", "401", "403", "404", "429", "500"}
		writeConflict = []string{"200", "400", "401", "403", "404", "409", "429", "500"}
	)
	assertDeclaredOperations(t, []declaredOperation{
		{path: automationsSpecPath, method: "get", operationID: "getAutomations", scopes: read, statuses: []string{"200", "400", "401", "403", "429", "500"}},
		{path: automationsSpecPath, method: "post", operationID: "createAutomation", scopes: write, idempotent: true, conflict: "#/components/responses/AutomationCreateConflict", statuses: []string{"201", "400", "401", "403", "409", "422", "429", "500"}},
		{path: automationsSpecPath + "/preview", method: "post", operationID: "previewAutomation", scopes: readContacts, statuses: []string{"200", "400", "401", "403", "429", "500"}},
		{path: automationsSpecPath + "/simulate", method: "post", operationID: "simulateAutomation", scopes: readContacts, statuses: []string{"200", "400", "401", "403", "404", "429", "500", "503"}},
		{path: automationSpecPath, method: "get", operationID: "getAutomation", scopes: read, statuses: get},
		{path: automationSpecPath, method: "put", operationID: "updateAutomation", scopes: write, ifMatch: true, statuses: []string{"200", "400", "401", "403", "404", "409", "412", "429", "500"}},
		{path: automationSpecPath, method: "delete", operationID: "deleteAutomation", scopes: deleteScope, statuses: writeConflict},
		{path: automationSpecPath + "/publish", method: "post", operationID: "publishAutomation", scopes: write, ifMatch: true, statuses: []string{"200", "202", "400", "401", "403", "404", "409", "412", "429", "500"}},
		{path: automationSpecPath + "/pause", method: "post", operationID: "pauseAutomation", scopes: write, statuses: writeConflict},
		{path: automationSpecPath + "/resume", method: "post", operationID: "resumeAutomation", scopes: write, statuses: writeConflict},
		{path: automationSpecPath + "/stop", method: "post", operationID: "stopAutomation", scopes: write, statuses: writeConflict},
		{path: automationSpecPath + "/cancel-runs", method: "post", operationID: "cancelAutomationRuns", scopes: write, statuses: []string{"202", "400", "401", "403", "404", "409", "429", "500"}},
		{path: automationSpecPath + "/versions", method: "get", operationID: "getAutomationVersions", scopes: read, statuses: get},
		{path: automationSpecPath + "/statistics", method: "get", operationID: "getAutomationStatistics", scopes: read, statuses: get},
		{path: automationSpecPath + "/test", method: "post", operationID: "testAutomation", scopes: writeContacts, idempotent: true, conflict: "#/components/responses/AutomationTestConflict", statuses: []string{"201", "400", "401", "403", "404", "409", "422", "429", "500"}},
		{path: automationSpecPath + "/runs", method: "get", operationID: "getAutomationRuns", scopes: readContacts, statuses: get},
		{path: automationRunSpecPath, method: "get", operationID: "getAutomationRun", scopes: readContacts, statuses: get},
		{path: automationRunSpecPath + "/cancel", method: "post", operationID: "cancelAutomationRun", scopes: write, statuses: writeConflict},
		{path: automationRunSpecPath + "/skip-wait", method: "post", operationID: "skipAutomationRunWait", scopes: write, statuses: writeConflict},
		{path: automationRunSpecPath + "/event", method: "post", operationID: "sendAutomationRunEvent", scopes: write, statuses: writeConflict},
		{path: "/v2/accounts/{account_id}/contacts/{id_or_email}/automation-runs", method: "get", operationID: "getContactAutomationRuns", scopes: readContacts, statuses: get},
	})
}

// schemaModel names the schemas of the bundled specification whose
// properties a Go type must have as its JSON fields. An allOf $ref branch adds
// nothing, so a row names the referenced schema too.
type schemaModel struct {
	schemas []string
	model   any
}

func assertSchemasMatchModels(t *testing.T, rows []schemaModel) {
	t.Helper()

	for _, tt := range rows {
		t.Run(tt.schemas[0], func(t *testing.T) {
			assert.Equal(t, openAPISchemaProperties(t, tt.schemas...), modelJSONFields(tt.model))
		})
	}
}

func TestOpenAPIContactFieldSchemasMatchModels(t *testing.T) {
	assertSchemasMatchModels(t, []schemaModel{
		{schemas: []string{"ContactField"}, model: responses.ContactField{}},
		{schemas: []string{"ContactFieldsResponse"}, model: responses.ContactFieldsResponse{}},
		{schemas: []string{"CreateContactFieldRequest"}, model: requests.CreateContactFieldRequest{}},
		{schemas: []string{"UpdateContactFieldRequest"}, model: requests.UpdateContactFieldRequest{}},
	})
}

func TestOpenAPIEventSchemasMatchModels(t *testing.T) {
	assertSchemasMatchModels(t, []schemaModel{
		{schemas: []string{"SendEventRequest"}, model: requests.SendEventRequest{}},
		{schemas: []string{"SendEventBatchRequest"}, model: requests.SendEventBatchRequest{}},
		{schemas: []string{"SaveEventNameRequest"}, model: requests.SaveEventNameRequest{}},
		{schemas: []string{"EventReceipt"}, model: responses.EventReceipt{}},
		{schemas: []string{"BatchEventResult"}, model: responses.BatchEventResult{}},
		{schemas: []string{"SendEventBatchResponse"}, model: responses.SendEventBatchResponse{}},
		{schemas: []string{"Event"}, model: responses.Event{}},
		{schemas: []string{"PaginatedEventsResponse"}, model: responses.PaginatedEventsResponse{}},
		{schemas: []string{"EventName"}, model: responses.EventName{}},
		{schemas: []string{"EventNamesResponse"}, model: responses.EventNamesResponse{}},
	})
}

func TestOpenAPIAutomationSchemasMatchModels(t *testing.T) {
	assertSchemasMatchModels(t, []schemaModel{
		{schemas: []string{"AutomationDefinition"}, model: common.AutomationDefinition{}},
		{schemas: []string{"AutomationEntry"}, model: common.AutomationEntry{}},
		{schemas: []string{"AutomationEventTrigger"}, model: common.AutomationEventTrigger{}},
		{schemas: []string{"AutomationListTrigger"}, model: common.AutomationListTrigger{}},
		{schemas: []string{"AutomationSegmentTrigger"}, model: common.AutomationSegmentTrigger{}},
		{schemas: []string{"AutomationContactTrigger"}, model: common.AutomationContactTrigger{}},
		{schemas: []string{"AutomationEventExitRule"}, model: common.AutomationEventExitRule{}},
		{schemas: []string{"AutomationSegmentExitRule"}, model: common.AutomationSegmentExitRule{}},
		{schemas: []string{"AutomationConditionGroup"}, model: common.AutomationConditionGroup{}},
		// AutomationConditionConfig is an allOf of a $ref to
		// AutomationConditionGroup.
		{schemas: []string{"AutomationConditionConfig", "AutomationConditionGroup"}, model: common.AutomationConditionGroup{}},
		{schemas: []string{"AutomationNestedConditionGroup"}, model: common.AutomationNestedConditionGroup{}},
		{schemas: []string{"AutomationCondition"}, model: common.AutomationCondition{}},
		{schemas: []string{"AutomationPathValue"}, model: common.AutomationPathValue{}},
		{schemas: []string{"AutomationCampaignCount"}, model: common.AutomationCampaignCount{}},
		{schemas: []string{"AutomationSendEmailStep"}, model: common.AutomationSendEmailStep{}},
		{schemas: []string{"AutomationDelayStep"}, model: common.AutomationDelayStep{}},
		{schemas: []string{"AutomationConditionStep"}, model: common.AutomationConditionStep{}},
		{schemas: []string{"AutomationWaitForEventStep"}, model: common.AutomationWaitForEventStep{}},
		{schemas: []string{"AutomationUpdateContactStep"}, model: common.AutomationUpdateContactStep{}},
		{schemas: []string{"AutomationAddToListStep"}, model: common.AutomationAddToListStep{}},
		{schemas: []string{"AutomationRemoveFromListStep"}, model: common.AutomationRemoveFromListStep{}},
		{schemas: []string{"AutomationExitStep"}, model: common.AutomationExitStep{}},
		{schemas: []string{"AutomationSendEmailConfig"}, model: common.AutomationSendEmailConfig{}},
		{schemas: []string{"AutomationDelayConfig"}, model: common.AutomationDelayConfig{}},
		{schemas: []string{"AutomationWaitForEventConfig"}, model: common.AutomationWaitForEventConfig{}},
		{schemas: []string{"AutomationUpdateContactConfig"}, model: common.AutomationUpdateContactConfig{}},
		{schemas: []string{"AutomationAddToListConfig"}, model: common.AutomationAddToListConfig{}},
		{schemas: []string{"AutomationRemoveFromListConfig"}, model: common.AutomationRemoveFromListConfig{}},
		{schemas: []string{"AutomationExitConfig"}, model: common.AutomationExitConfig{}},
		{schemas: []string{"CreateAutomationRequest"}, model: requests.CreateAutomationRequest{}},
		{schemas: []string{"UpdateAutomationRequest"}, model: requests.UpdateAutomationRequest{}},
		{schemas: []string{"PreviewAutomationRequest"}, model: requests.PreviewAutomationRequest{}},
		{schemas: []string{"SimulateAutomationRequest"}, model: requests.SimulateAutomationRequest{}},
		{schemas: []string{"TestAutomationRequest"}, model: requests.TestAutomationRequest{}},
		{schemas: []string{"AutomationRunSkipWaitRequest"}, model: requests.AutomationRunSkipWaitRequest{}},
		{schemas: []string{"AutomationRunEventRequest"}, model: requests.AutomationRunEventRequest{}},
		{schemas: []string{"Automation"}, model: responses.Automation{}},
		{schemas: []string{"AutomationProblem"}, model: responses.AutomationProblem{}},
		{schemas: []string{"AutomationVersion"}, model: responses.AutomationVersion{}},
		{schemas: []string{"PaginatedAutomationsResponse"}, model: responses.PaginatedAutomationsResponse{}},
		{schemas: []string{"PaginatedAutomationVersionsResponse"}, model: responses.PaginatedAutomationVersionsResponse{}},
		{schemas: []string{"AutomationRun"}, model: responses.AutomationRun{}},
		{schemas: []string{"AutomationRunTrigger"}, model: responses.AutomationRunTrigger{}},
		{schemas: []string{"AutomationRunDetail"}, model: responses.AutomationRunDetail{}},
		{schemas: []string{"AutomationStepVisit"}, model: responses.AutomationStepVisit{}},
		{schemas: []string{"PaginatedAutomationRunsResponse"}, model: responses.PaginatedAutomationRunsResponse{}},
		{schemas: []string{"AutomationPreview"}, model: responses.AutomationPreview{}},
		{schemas: []string{"AutomationTriggerPreview"}, model: responses.AutomationTriggerPreview{}},
		{schemas: []string{"AutomationSimulation"}, model: responses.AutomationSimulation{}},
		{schemas: []string{"AutomationSimulatedStep"}, model: responses.AutomationSimulatedStep{}},
		{schemas: []string{"AutomationStatistics"}, model: responses.AutomationStatistics{}},
		{schemas: []string{"AutomationStepStatistics"}, model: responses.AutomationStepStatistics{}},
		{schemas: []string{"AutomationExitCount"}, model: responses.AutomationExitCount{}},
		{schemas: []string{"AutomationMessageCounts"}, model: responses.AutomationMessageCounts{}},
	})
}

// specSchema is the part of a schema of the bundled specification that the
// tests in this file read.
type specSchema struct {
	Enum                 []any                 `yaml:"enum"`
	Properties           map[string]specSchema `yaml:"properties"`
	AdditionalProperties yaml.Node             `yaml:"additionalProperties"`
	Discriminator        struct {
		Mapping map[string]string `yaml:"mapping"`
	} `yaml:"discriminator"`
	Example yaml.Node `yaml:"example"`
}

// loadSpecSchemas returns the schemas of the bundled specification by name.
func loadSpecSchemas(t *testing.T) map[string]specSchema {
	t.Helper()

	contents, err := os.ReadFile("../openapi/openapi.yaml")
	require.NoError(t, err)

	var spec struct {
		Components struct {
			Schemas map[string]specSchema `yaml:"schemas"`
		} `yaml:"components"`
	}
	require.NoError(t, yaml.Unmarshal(contents, &spec))
	return spec.Components.Schemas
}

// enumValues returns an enum as text, without its null entry.
func enumValues(enum []any) []string {
	var values []string
	for _, value := range enum {
		if value == nil {
			continue
		}
		values = append(values, fmt.Sprint(value))
	}
	return values
}

func TestOpenAPIAutomationUnionsMatchModels(t *testing.T) {
	schemas := loadSpecSchemas(t)

	tests := []struct {
		union string
		// variants holds, by its type constant, a wrapper with only that
		// variant set and the variant's Type left empty.
		variants map[string]any
	}{
		{
			union: "AutomationTrigger",
			variants: map[string]any{
				common.AutomationTriggerTypeEvent:   common.AutomationTrigger{Event: &common.AutomationEventTrigger{}},
				common.AutomationTriggerTypeList:    common.AutomationTrigger{List: &common.AutomationListTrigger{}},
				common.AutomationTriggerTypeSegment: common.AutomationTrigger{Segment: &common.AutomationSegmentTrigger{}},
				common.AutomationTriggerTypeContact: common.AutomationTrigger{Contact: &common.AutomationContactTrigger{}},
			},
		},
		{
			union: "AutomationExitRule",
			variants: map[string]any{
				common.AutomationTriggerTypeEvent:   common.AutomationExitRule{Event: &common.AutomationEventExitRule{}},
				common.AutomationTriggerTypeSegment: common.AutomationExitRule{Segment: &common.AutomationSegmentExitRule{}},
			},
		},
		{
			union: "AutomationStep",
			variants: map[string]any{
				common.AutomationStepTypeSendEmail:      common.AutomationStep{SendEmail: &common.AutomationSendEmailStep{}},
				common.AutomationStepTypeDelay:          common.AutomationStep{Delay: &common.AutomationDelayStep{}},
				common.AutomationStepTypeCondition:      common.AutomationStep{Condition: &common.AutomationConditionStep{}},
				common.AutomationStepTypeWaitForEvent:   common.AutomationStep{WaitForEvent: &common.AutomationWaitForEventStep{}},
				common.AutomationStepTypeUpdateContact:  common.AutomationStep{UpdateContact: &common.AutomationUpdateContactStep{}},
				common.AutomationStepTypeAddToList:      common.AutomationStep{AddToList: &common.AutomationAddToListStep{}},
				common.AutomationStepTypeRemoveFromList: common.AutomationStep{RemoveFromList: &common.AutomationRemoveFromListStep{}},
				common.AutomationStepTypeExit:           common.AutomationStep{Exit: &common.AutomationExitStep{}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.union, func(t *testing.T) {
			union, ok := schemas[tt.union]
			require.True(t, ok)

			var mapped, declared []string
			for key := range union.Discriminator.Mapping {
				mapped = append(mapped, key)
			}
			for key := range tt.variants {
				declared = append(declared, key)
			}
			assert.ElementsMatch(t, mapped, declared)

			for key, ref := range union.Discriminator.Mapping {
				variant, ok := schemas[strings.TrimPrefix(ref, "#/components/schemas/")]
				require.True(t, ok, ref)
				assert.Equal(t, []string{key}, enumValues(variant.Properties["type"].Enum), ref)
			}

			for key, wrapper := range tt.variants {
				encoded, err := json.Marshal(wrapper)
				require.NoError(t, err, key)
				var object map[string]any
				require.NoError(t, json.Unmarshal(encoded, &object))
				assert.Equal(t, key, object["type"])
			}
		})
	}

	t.Run("step exits", func(t *testing.T) {
		var exits []string
		seen := map[string]bool{}
		for _, ref := range schemas["AutomationStep"].Discriminator.Mapping {
			for exit := range schemas[strings.TrimPrefix(ref, "#/components/schemas/")].Properties["next"].Properties {
				if !seen[exit] {
					seen[exit] = true
					exits = append(exits, exit)
				}
			}
		}
		assert.ElementsMatch(t, []string{
			common.AutomationNextDefault,
			common.AutomationNextNotSent,
			common.AutomationNextTrue,
			common.AutomationNextFalse,
			common.AutomationNextReceived,
			common.AutomationNextTimeout,
		}, exits)
	})
}

func TestOpenAPIAutomationEventAndContactFieldEnumsMatchConstants(t *testing.T) {
	schemas := loadSpecSchemas(t)
	enum := func(schema, property string) []any {
		s, ok := schemas[schema]
		require.True(t, ok, schema)
		p, ok := s.Properties[property]
		require.True(t, ok, "%s.%s", schema, property)
		return p.Enum
	}

	contents, err := os.ReadFile("../openapi/openapi.yaml")
	require.NoError(t, err)
	var spec struct {
		Paths map[string]map[string]struct {
			Parameters []struct {
				Name   string     `yaml:"name"`
				Schema specSchema `yaml:"schema"`
			} `yaml:"parameters"`
		} `yaml:"paths"`
	}
	require.NoError(t, yaml.Unmarshal(contents, &spec))
	var runStatusQuery []any
	for _, parameter := range spec.Paths[automationSpecPath+"/runs"]["get"].Parameters {
		if parameter.Name == "status" {
			runStatusQuery = parameter.Schema.Enum
		}
	}
	require.NotNil(t, runStatusQuery)

	eventNameFields := schemas["EventNameFields"]
	var eventNameFieldTypes specSchema
	require.NoError(t, eventNameFields.AdditionalProperties.Decode(&eventNameFieldTypes))

	automationTypes := []string{common.AutomationTypeMarketing, common.AutomationTypeTransactional}
	runStatuses := []string{
		common.AutomationRunStatusActive,
		common.AutomationRunStatusPaused,
		common.AutomationRunStatusCompleted,
		common.AutomationRunStatusExited,
		common.AutomationRunStatusFailed,
		common.AutomationRunStatusCancelled,
	}
	outcomes := []string{
		common.AutomationOutcomeDone,
		common.AutomationOutcomeSkipped,
		common.AutomationOutcomeFailed,
		common.AutomationOutcomeExited,
	}
	causes := []string{
		common.AutomationCauseUnsubscribed,
		common.AutomationCauseComplained,
		common.AutomationCauseRemovedFromList,
		common.AutomationCauseExitRule,
		common.AutomationCauseExitStep,
		common.AutomationCauseNotSent,
		common.AutomationCauseCancelled,
	}
	matches := []string{common.AutomationMatchAll, common.AutomationMatchAny}
	segmentOn := []string{common.AutomationOnEntered, common.AutomationOnExited}
	contactFieldTypes := []string{
		common.ContactFieldTypeString,
		common.ContactFieldTypeNumber,
		common.ContactFieldTypeBoolean,
		common.ContactFieldTypeDate,
		common.ContactFieldTypeTimestamp,
	}

	tests := []struct {
		name      string
		spec      []any
		constants []string
	}{
		{name: "Automation.type", spec: enum("Automation", "type"), constants: automationTypes},
		{name: "CreateAutomationRequest.type", spec: enum("CreateAutomationRequest", "type"), constants: automationTypes},
		{name: "UpdateAutomationRequest.type", spec: enum("UpdateAutomationRequest", "type"), constants: automationTypes},
		{name: "PreviewAutomationRequest.type", spec: enum("PreviewAutomationRequest", "type"), constants: automationTypes},
		{name: "SimulateAutomationRequest.type", spec: enum("SimulateAutomationRequest", "type"), constants: automationTypes},
		{name: "Automation.state", spec: enum("Automation", "state"), constants: []string{
			common.AutomationStateDraft,
			common.AutomationStateActive,
			common.AutomationStatePaused,
			common.AutomationStateStopped,
		}},
		{name: "AutomationVersion.status", spec: enum("AutomationVersion", "status"), constants: []string{
			common.AutomationVersionDraft,
			common.AutomationVersionValidating,
			common.AutomationVersionPublished,
			common.AutomationVersionRetired,
		}},
		{name: "AutomationRun.status", spec: enum("AutomationRun", "status"), constants: runStatuses},
		{name: "AutomationRunDetail.status", spec: enum("AutomationRunDetail", "status"), constants: runStatuses},
		{name: "getAutomationRuns status query", spec: runStatusQuery, constants: runStatuses},
		{name: "AutomationRunTrigger.type", spec: enum("AutomationRunTrigger", "type"), constants: []string{
			common.AutomationTriggerTypeEvent,
			common.AutomationTriggerTypeList,
			common.AutomationTriggerTypeSegment,
			common.AutomationTriggerTypeContact,
		}},
		{name: "AutomationEntry.mode", spec: enum("AutomationEntry", "mode"), constants: []string{
			common.AutomationEntryOnce,
			common.AutomationEntryEveryTime,
			common.AutomationEntryAfter,
		}},
		{name: "AutomationConditionGroup.match", spec: enum("AutomationConditionGroup", "match"), constants: matches},
		{name: "AutomationNestedConditionGroup.match", spec: enum("AutomationNestedConditionGroup", "match"), constants: matches},
		{name: "AutomationDefinition.schema_version", spec: enum("AutomationDefinition", "schema_version"), constants: []string{fmt.Sprint(common.AutomationSchemaVersion)}},
		{name: "AutomationSimulation.status", spec: enum("AutomationSimulation", "status"), constants: []string{
			common.AutomationRunStatusActive,
			common.AutomationRunStatusCompleted,
			common.AutomationRunStatusExited,
			common.AutomationRunStatusFailed,
		}},
		{name: "AutomationStepVisit.outcome", spec: enum("AutomationStepVisit", "outcome"), constants: outcomes},
		{name: "AutomationSimulatedStep.outcome", spec: enum("AutomationSimulatedStep", "outcome"), constants: outcomes},
		{name: "AutomationExitCount.outcome", spec: enum("AutomationExitCount", "outcome"), constants: outcomes},
		{name: "AutomationStepVisit.cause", spec: enum("AutomationStepVisit", "cause"), constants: causes},
		{name: "AutomationSimulatedStep.cause", spec: enum("AutomationSimulatedStep", "cause"), constants: causes},
		{name: "AutomationExitCount.cause", spec: enum("AutomationExitCount", "cause"), constants: causes},
		{name: "TestAutomationRequest.version", spec: enum("TestAutomationRequest", "version"), constants: []string{
			common.AutomationVersionDraft,
			common.AutomationVersionPublished,
		}},
		{name: "AutomationListTrigger.on", spec: enum("AutomationListTrigger", "on"), constants: []string{
			common.AutomationOnSubscribed,
			common.AutomationOnUnsubscribed,
			common.AutomationOnRemoved,
		}},
		{name: "AutomationSegmentTrigger.on", spec: enum("AutomationSegmentTrigger", "on"), constants: segmentOn},
		{name: "AutomationSegmentExitRule.on", spec: enum("AutomationSegmentExitRule", "on"), constants: segmentOn},
		{name: "AutomationContactTrigger.on", spec: enum("AutomationContactTrigger", "on"), constants: []string{common.AutomationOnCreated}},
		{name: "ContactField.type", spec: enum("ContactField", "type"), constants: contactFieldTypes},
		{name: "CreateContactFieldRequest.type", spec: enum("CreateContactFieldRequest", "type"), constants: contactFieldTypes},
		{name: "Event.source", spec: enum("Event", "source"), constants: []string{common.EventSourceAPI, common.EventSourceSystem}},
		{name: "BatchEventResult.outcome", spec: enum("BatchEventResult", "outcome"), constants: []string{
			common.EventOutcomeStored,
			common.EventOutcomeStoredNotDispatched,
			common.EventOutcomeFailed,
		}},
		{name: "EventNameFields values", spec: eventNameFieldTypes.Enum, constants: []string{
			common.EventFieldTypeString,
			common.EventFieldTypeNumber,
			common.EventFieldTypeBoolean,
			common.EventFieldTypeDate,
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NotEmpty(t, tt.spec)
			assert.ElementsMatch(t, tt.constants, enumValues(tt.spec))
		})
	}
}

func TestOpenAPIAutomationDefinitionExampleRoundTrips(t *testing.T) {
	schemas := loadSpecSchemas(t)

	definitionSchema := schemas["AutomationDefinition"]
	var example any
	require.NoError(t, definitionSchema.Example.Decode(&example))
	require.NotNil(t, example)
	want, err := json.Marshal(example)
	require.NoError(t, err)

	var definition common.AutomationDefinition
	require.NoError(t, json.Unmarshal(want, &definition))
	got, err := json.Marshal(definition)
	require.NoError(t, err)

	assert.JSONEq(t, string(want), string(got))
}

// declaredTransportRow is one call of an EmitsDeclaredTransport table: the
// request that it must send, and the answer of the server.
type declaredTransportRow struct {
	name           string
	method         string
	path           string
	status         int
	response       string
	idempotencyKey string
	wantIfMatch    string
	wantQuery      url.Values
	wantBody       string
	call           func(*APIClient) (any, *http.Response, error)
	assertResult   func(*testing.T, any)
}

// runDeclaredTransportRows runs each row against a server that answers its
// status and response, and checks the request that the row's call sent.
func runDeclaredTransportRows(t *testing.T, rows []declaredTransportRow) {
	t.Helper()

	for _, tt := range rows {
		t.Run(tt.name, func(t *testing.T) {
			var capturedRequest *http.Request
			var capturedBody []byte
			client, cleanup := newContractTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				capturedRequest = r
				capturedBody, _ = io.ReadAll(r.Body)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.response))
			})
			defer cleanup()

			result, httpResponse, err := tt.call(client)

			require.NoError(t, err)
			require.NotNil(t, result)
			require.NotNil(t, httpResponse)
			require.NotNil(t, capturedRequest)
			assert.Equal(t, tt.status, httpResponse.StatusCode)
			assert.Equal(t, tt.method, capturedRequest.Method)
			assert.Equal(t, tt.path, capturedRequest.URL.EscapedPath())
			assert.Equal(t, tt.idempotencyKey, capturedRequest.Header.Get("Idempotency-Key"))
			assert.Equal(t, tt.wantIfMatch, capturedRequest.Header.Get("If-Match"))
			if tt.wantQuery != nil {
				assert.Equal(t, tt.wantQuery, capturedRequest.URL.Query())
			} else {
				assert.Empty(t, capturedRequest.URL.RawQuery)
			}
			if tt.wantBody != "" {
				assert.JSONEq(t, tt.wantBody, string(capturedBody))
			} else {
				assert.Empty(t, capturedBody)
			}
			if tt.assertResult != nil {
				tt.assertResult(t, result)
			}
		})
	}
}

// sentIdempotencyKey returns the Idempotency-Key that call sends, against a
// server that answers status and response.
func sentIdempotencyKey(t *testing.T, status int, response string, call func(*APIClient) error) string {
	t.Helper()

	var idempotencyKey string
	client, cleanup := newContractTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		idempotencyKey = r.Header.Get("Idempotency-Key")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	})
	defer cleanup()

	require.NoError(t, call(client))
	return idempotencyKey
}

var (
	contractAccountID    = uuid.MustParse("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	contractContactID    = uuid.MustParse("11111111-1111-4111-8111-111111111111")
	contractAutomationID = uuid.MustParse("eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee")
	contractVersionID    = uuid.MustParse("abababab-abab-4bab-8bab-abababababab")
	contractRunID        = uuid.MustParse("ffffffff-ffff-4fff-8fff-ffffffffffff")
	contractEventID      = uuid.MustParse("cdcdcdcd-cdcd-4dcd-8dcd-cdcdcdcdcdcd")
)

const contactFieldResponseFixture = `{"object":"contact_field","key":"plan_tier","label":"Plan tier","type":"string"}`

func TestContactFieldsAPIEmitsDeclaredTransport(t *testing.T) {
	fieldsPath := "/v2/accounts/" + contractAccountID.String() + "/contact-fields"

	assertField := func(t *testing.T, result any) {
		field := result.(*responses.ContactField)
		assert.Equal(t, "contact_field", field.Object)
		assert.Equal(t, "plan_tier", field.Key)
		assert.Equal(t, "Plan tier", field.Label)
		assert.Equal(t, common.ContactFieldTypeString, field.Type)
	}

	runDeclaredTransportRows(t, []declaredTransportRow{
		{
			name:     "get contact fields",
			method:   http.MethodGet,
			path:     fieldsPath,
			status:   http.StatusOK,
			response: `{"object":"list","data":[` + contactFieldResponseFixture + `]}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ContactFieldsAPI.GetContactFields(context.Background(), contractAccountID)
			},
			assertResult: func(t *testing.T, result any) {
				fields := result.(*responses.ContactFieldsResponse)
				require.Len(t, fields.Data, 1)
				assertField(t, &fields.Data[0])
			},
		},
		{
			name:           "create contact field",
			method:         http.MethodPost,
			path:           fieldsPath,
			status:         http.StatusCreated,
			response:       contactFieldResponseFixture,
			idempotencyKey: "create-contact-field",
			wantBody:       `{"key":"plan_tier","label":"Plan tier","type":"string"}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ContactFieldsAPI.CreateContactField(context.Background(), contractAccountID, requests.CreateContactFieldRequest{
					Key:   "plan_tier",
					Label: ahasend.String("Plan tier"),
					Type:  common.ContactFieldTypeString,
				}, WithIdempotencyKey("create-contact-field"))
			},
			assertResult: assertField,
		},
		{
			name:     "get contact field",
			method:   http.MethodGet,
			path:     fieldsPath + "/plan_tier",
			status:   http.StatusOK,
			response: contactFieldResponseFixture,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ContactFieldsAPI.GetContactField(context.Background(), contractAccountID, "plan_tier")
			},
			assertResult: assertField,
		},
		{
			name:     "get contact field with a space in its key",
			method:   http.MethodGet,
			path:     fieldsPath + "/Plan%20Tier",
			status:   http.StatusOK,
			response: contactFieldResponseFixture,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ContactFieldsAPI.GetContactField(context.Background(), contractAccountID, "Plan Tier")
			},
		},
		{
			name:     "update contact field",
			method:   http.MethodPut,
			path:     fieldsPath + "/plan_tier",
			status:   http.StatusOK,
			response: `{"object":"contact_field","key":"plan_tier","label":"Plan level","type":"string"}`,
			wantBody: `{"label":"Plan level"}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ContactFieldsAPI.UpdateContactField(context.Background(), contractAccountID, "plan_tier", requests.UpdateContactFieldRequest{
					Label: "Plan level",
				})
			},
			assertResult: func(t *testing.T, result any) {
				assert.Equal(t, "Plan level", result.(*responses.ContactField).Label)
			},
		},
		{
			name:     "delete contact field",
			method:   http.MethodDelete,
			path:     fieldsPath + "/plan_tier",
			status:   http.StatusOK,
			response: `{"message":"contact field deleted"}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.ContactFieldsAPI.DeleteContactField(context.Background(), contractAccountID, "plan_tier")
			},
			assertResult: func(t *testing.T, result any) {
				assert.Equal(t, "contact field deleted", result.(*common.SuccessResponse).Message)
			},
		},
	})

	t.Run("create contact field without a key", func(t *testing.T) {
		key := sentIdempotencyKey(t, http.StatusCreated, contactFieldResponseFixture, func(client *APIClient) error {
			_, _, err := client.ContactFieldsAPI.CreateContactField(context.Background(), contractAccountID, requests.CreateContactFieldRequest{
				Key:  "plan_tier",
				Type: common.ContactFieldTypeString,
			})
			return err
		})
		assert.NotEmpty(t, key)
	})
}

const eventReceiptFixture = `{"object":"event_receipt","id":"cdcdcdcd-cdcd-4dcd-8dcd-cdcdcdcdcdcd","contact_id":"11111111-1111-4111-8111-111111111111","dispatched":true}`

const eventResponseFixture = `{
	"object":"event",
	"id":"cdcdcdcd-cdcd-4dcd-8dcd-cdcdcdcdcdcd",
	"event":"order.created",
	"contact_id":"11111111-1111-4111-8111-111111111111",
	"source":"api",
	"occurred_at":"2026-12-01T10:00:00Z",
	"received_at":"2026-12-01T10:00:01Z",
	"data":{"order_id":"A-1042","total":129.5}
}`

const eventNameResponseFixture = `{"object":"event_name","name":"order.created","fields":{"total":"number"},"last_event_on":"2026-12-08"}`

func TestEventsAPIEmitsDeclaredTransport(t *testing.T) {
	eventsPath := "/v2/accounts/" + contractAccountID.String() + "/events"
	fromTime := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	toTime := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	assertEventName := func(t *testing.T, result any) {
		name := result.(*responses.EventName)
		assert.Equal(t, "order.created", name.Name)
		assert.Equal(t, common.EventNameFields{"total": common.EventFieldTypeNumber}, name.Fields)
		require.NotNil(t, name.LastEventOn)
		assert.Equal(t, "2026-12-08", *name.LastEventOn)
	}
	eventsPage := `{"object":"list","data":[` + eventResponseFixture + `],"pagination":{"has_more":false,"next_cursor":null,"previous_cursor":null}}`

	runDeclaredTransportRows(t, []declaredTransportRow{
		{
			name:           "send event",
			method:         http.MethodPost,
			path:           eventsPath,
			status:         http.StatusAccepted,
			response:       eventReceiptFixture,
			idempotencyKey: "send-event",
			wantBody:       `{"event":"order.created","email":"ada@example.com","data":{"order_id":"A-1042","total":129.5},"occurred_at":"2026-12-01T10:00:00Z"}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				occurredAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
				return client.EventsAPI.SendEvent(context.Background(), contractAccountID, requests.SendEventRequest{
					Event:      "order.created",
					Email:      ahasend.String("ada@example.com"),
					Data:       map[string]any{"order_id": "A-1042", "total": 129.5},
					OccurredAt: &occurredAt,
				}, WithIdempotencyKey("send-event"))
			},
			assertResult: func(t *testing.T, result any) {
				receipt := result.(*responses.EventReceipt)
				assert.Equal(t, contractEventID, receipt.ID)
				assert.Equal(t, contractContactID, receipt.ContactID)
				assert.True(t, receipt.Dispatched)
			},
		},
		{
			name:      "get events",
			method:    http.MethodGet,
			path:      eventsPath,
			status:    http.StatusOK,
			response:  eventsPage,
			wantQuery: url.Values{"limit": {"100"}},
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.EventsAPI.GetEvents(context.Background(), contractAccountID, requests.GetEventsParams{})
			},
			assertResult: func(t *testing.T, result any) {
				page := result.(*responses.PaginatedEventsResponse)
				require.Len(t, page.Data, 1)
				assert.Equal(t, common.EventSourceAPI, page.Data[0].Source)
				assert.Equal(t, map[string]any{"order_id": "A-1042", "total": 129.5}, page.Data[0].Data)
				assert.Equal(t, time.Date(2026, 12, 1, 10, 0, 1, 0, time.UTC), page.Data[0].ReceivedAt.UTC())
			},
		},
		{
			name:     "get events with every filter",
			method:   http.MethodGet,
			path:     eventsPath,
			status:   http.StatusOK,
			response: eventsPage,
			wantQuery: url.Values{
				"contact_id":  {contractContactID.String()},
				"email":       {"ada@example.com"},
				"external_id": {"crm-1042"},
				"event":       {"order.created"},
				"from_time":   {"2026-11-01T00:00:00Z"},
				"to_time":     {"2026-12-01T00:00:00Z"},
				"limit":       {"25"},
				"after":       {"after-cursor"},
				"before":      {"before-cursor"},
			},
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.EventsAPI.GetEvents(context.Background(), contractAccountID, requests.GetEventsParams{
					ContactID:  &contractContactID,
					Email:      ahasend.String("ada@example.com"),
					ExternalID: ahasend.String("crm-1042"),
					Event:      ahasend.String("order.created"),
					FromTime:   &fromTime,
					ToTime:     &toTime,
					Limit:      ahasend.Int32(25),
					After:      ahasend.String("after-cursor"),
					Before:     ahasend.String("before-cursor"),
				})
			},
		},
		{
			name:           "send event batch",
			method:         http.MethodPost,
			path:           eventsPath + "/batch",
			status:         http.StatusAccepted,
			response:       `{"object":"list","stored":1,"failed":1,"data":[{"position":0,"outcome":"stored","id":"cdcdcdcd-cdcd-4dcd-8dcd-cdcdcdcdcdcd"},{"position":1,"outcome":"failed","reason":"The account has no contact with the external_id."}]}`,
			idempotencyKey: "send-event-batch",
			wantBody:       `{"data":[{"event":"order.created","contact_id":"11111111-1111-4111-8111-111111111111"},{"event":"order.paid","external_id":"crm-1042"}]}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.EventsAPI.SendEventBatch(context.Background(), contractAccountID, requests.SendEventBatchRequest{
					Data: []requests.SendEventRequest{
						{Event: "order.created", ContactID: &contractContactID},
						{Event: "order.paid", ExternalID: ahasend.String("crm-1042")},
					},
				}, WithIdempotencyKey("send-event-batch"))
			},
			assertResult: func(t *testing.T, result any) {
				batch := result.(*responses.SendEventBatchResponse)
				assert.Equal(t, 1, batch.Stored)
				assert.Equal(t, 1, batch.Failed)
				require.Len(t, batch.Data, 2)
				require.NotNil(t, batch.Data[0].ID)
				assert.Equal(t, contractEventID, *batch.Data[0].ID)
				assert.Equal(t, common.EventOutcomeFailed, batch.Data[1].Outcome)
				assert.Nil(t, batch.Data[1].ID)
				assert.NotEmpty(t, batch.Data[1].Reason)
			},
		},
		{
			name:     "get event names",
			method:   http.MethodGet,
			path:     eventsPath + "/names",
			status:   http.StatusOK,
			response: `{"object":"list","data":[` + eventNameResponseFixture + `]}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.EventsAPI.GetEventNames(context.Background(), contractAccountID)
			},
			assertResult: func(t *testing.T, result any) {
				names := result.(*responses.EventNamesResponse)
				require.Len(t, names.Data, 1)
				assertEventName(t, &names.Data[0])
			},
		},
		{
			name:         "get event name",
			method:       http.MethodGet,
			path:         eventsPath + "/names/order.created",
			status:       http.StatusOK,
			response:     eventNameResponseFixture,
			assertResult: assertEventName,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.EventsAPI.GetEventName(context.Background(), contractAccountID, "order.created")
			},
		},
		{
			name:     "get event name with a colon",
			method:   http.MethodGet,
			path:     eventsPath + "/names/order:created",
			status:   http.StatusOK,
			response: eventNameResponseFixture,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.EventsAPI.GetEventName(context.Background(), contractAccountID, "order:created")
			},
		},
		{
			name:         "save event name",
			method:       http.MethodPut,
			path:         eventsPath + "/names/order.created",
			status:       http.StatusOK,
			response:     eventNameResponseFixture,
			wantBody:     `{"fields":{"total":"number"}}`,
			assertResult: assertEventName,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.EventsAPI.SaveEventName(context.Background(), contractAccountID, "order.created", requests.SaveEventNameRequest{
					Fields: common.EventNameFields{"total": common.EventFieldTypeNumber},
				})
			},
		},
		{
			name:     "delete event name",
			method:   http.MethodDelete,
			path:     eventsPath + "/names/order.created",
			status:   http.StatusOK,
			response: `{"message":"event name deleted"}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.EventsAPI.DeleteEventName(context.Background(), contractAccountID, "order.created")
			},
			assertResult: func(t *testing.T, result any) {
				assert.Equal(t, "event name deleted", result.(*common.SuccessResponse).Message)
			},
		},
	})

	t.Run("send event without a key", func(t *testing.T) {
		key := sentIdempotencyKey(t, http.StatusAccepted, eventReceiptFixture, func(client *APIClient) error {
			_, _, err := client.EventsAPI.SendEvent(context.Background(), contractAccountID, requests.SendEventRequest{
				Event: "order.created",
				Email: ahasend.String("ada@example.com"),
			})
			return err
		})
		assert.NotEmpty(t, key)
	})
}

// automationDefinitionFixture is the definition that automationTestDefinition
// builds: an event trigger, a condition step whose campaign count is not a
// whole number, and a delay step.
const automationDefinitionFixture = `{
	"schema_version":1,
	"triggers":[{"type":"event","event":"order.created"}],
	"start":"check",
	"steps":[
		{"id":"check","type":"condition","config":{"match":"all","conditions":[{"field":"campaign_count","op":"opened_at_least","value":{"count":1.5,"since":"90 days ago"}}]},"next":{"true":"wait"}},
		{"id":"wait","type":"delay","config":{"duration":"1d"}}
	]
}`

const automationResponseFixture = `{
	"object":"automation",
	"id":"eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee",
	"created_at":"2026-12-01T10:00:00Z",
	"updated_at":"2026-12-01T11:00:00Z",
	"name":"Order follow-up",
	"type":"transactional",
	"state":"draft",
	"timezone":"Europe/Berlin",
	"revision":3,
	"active_since":null,
	"published":null,
	"draft":{
		"object":"automation_version",
		"id":"abababab-abab-4bab-8bab-abababababab",
		"number":1,
		"status":"draft",
		"definition":` + automationDefinitionFixture + `,
		"check_note":null,
		"created_at":"2026-12-01T10:00:00Z",
		"published_at":null
	},
	"problems":[{"path":"steps[0].config.conditions[0].value.count","message":"The count must be a whole number from 1 to 1000."}],
	"problems_total":1
}`

const automationVersionResponseFixture = `{
	"object":"automation_version",
	"id":"abababab-abab-4bab-8bab-abababababab",
	"number":1,
	"status":"published",
	"definition":` + automationDefinitionFixture + `,
	"check_note":null,
	"created_at":"2026-12-01T10:00:00Z",
	"published_at":"2026-12-01T12:00:00Z"
}`

const automationRunResponseFixture = `{
	"object":"automation_run",
	"id":"ffffffff-ffff-4fff-8fff-ffffffffffff",
	"automation_id":"eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee",
	"version_id":"abababab-abab-4bab-8bab-abababababab",
	"contact_id":"11111111-1111-4111-8111-111111111111",
	"status":"active",
	"reason":null,
	"step_id":"wait",
	"test":true,
	"sandbox":true,
	"created_at":"2026-12-01T10:00:00Z",
	"updated_at":"2026-12-01T10:00:00Z",
	"entered_step_at":"2026-12-01T10:00:00Z",
	"wake_at":null,
	"clock_at":"2026-12-01T10:00:00Z",
	"clock_wake_at":"2026-12-02T10:00:00Z",
	"ended_at":null,
	"trigger":{"type":"event","event":"order.created","event_id":"cdcdcdcd-cdcd-4dcd-8dcd-cdcdcdcdcdcd","occurred_at":"2026-12-01T10:00:00Z","data":{"order_id":"A-1042"}}
}`

// automationTestDefinition is the definition that automationDefinitionFixture
// holds, with the types that decoding fills in.
func automationTestDefinition() common.AutomationDefinition {
	return common.AutomationDefinition{
		SchemaVersion: common.AutomationSchemaVersion,
		Triggers: []common.AutomationTrigger{
			{Event: &common.AutomationEventTrigger{Type: common.AutomationTriggerTypeEvent, Event: "order.created"}},
		},
		Start: "check",
		Steps: []common.AutomationStep{
			{Condition: &common.AutomationConditionStep{
				ID:   "check",
				Type: common.AutomationStepTypeCondition,
				Config: &common.AutomationConditionGroup{
					Match: common.AutomationMatchAll,
					Conditions: []common.AutomationConditionRule{
						{Condition: &common.AutomationCondition{
							Field: common.SegmentFieldCampaignCount,
							Op:    common.SegmentOpOpenedAtLeast,
							Value: &common.AutomationValue{Count: &common.AutomationCampaignCount{
								Count: ahasend.Float64(1.5),
								Since: "90 days ago",
							}},
						}},
					},
				},
				Next: map[string]string{common.AutomationNextTrue: "wait"},
			}},
			{Delay: &common.AutomationDelayStep{
				ID:     "wait",
				Type:   common.AutomationStepTypeDelay,
				Config: &common.AutomationDelayConfig{Duration: "1d"},
			}},
		},
	}
}

func TestAutomationsAPIEmitsDeclaredTransport(t *testing.T) {
	accountPath := "/v2/accounts/" + contractAccountID.String()
	automationsPath := accountPath + "/automations"
	automationPath := automationsPath + "/" + contractAutomationID.String()
	runPath := automationPath + "/runs/" + contractRunID.String()
	fromTime := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	toTime := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	rawEmail := "a/b+Tag@Example.COM"
	escapedEmail := "a%2Fb+Tag@Example.COM"
	runsPage := `{"object":"list","data":[` + automationRunResponseFixture + `],"pagination":{"has_more":false,"next_cursor":null,"previous_cursor":null}}`
	// exitedRun is the run of automationRunResponseFixture after an exit rule
	// on order.cancelled ended it in its wait step, without its closing brace.
	exitedRun := strings.NewReplacer(
		`"status":"active"`, `"status":"exited"`,
		`"ended_at":null`, `"ended_at":"2026-12-01T12:00:00Z"`,
	).Replace(automationRunResponseFixture[:len(automationRunResponseFixture)-1])

	assertAutomation := func(t *testing.T, result any) {
		automation := result.(*responses.Automation)
		assert.Equal(t, contractAutomationID, automation.ID)
		assert.Equal(t, common.AutomationStateDraft, automation.State)
		assert.Equal(t, int64(3), automation.Revision)
		assert.Nil(t, automation.Published)
		require.NotNil(t, automation.Draft)
		assert.Equal(t, contractVersionID, automation.Draft.ID)
	}
	assertRunsPage := func(t *testing.T, result any) {
		page := result.(*responses.PaginatedAutomationRunsResponse)
		require.Len(t, page.Data, 1)
		assert.Equal(t, contractRunID, page.Data[0].ID)
		assert.Equal(t, contractContactID, page.Data[0].ContactID)
	}
	assertSuccess := func(message string) func(*testing.T, any) {
		return func(t *testing.T, result any) {
			assert.Equal(t, message, result.(*common.SuccessResponse).Message)
		}
	}
	definitionJSON := automationDefinitionFixture

	runDeclaredTransportRows(t, []declaredTransportRow{
		{
			name:      "get automations",
			method:    http.MethodGet,
			path:      automationsPath,
			status:    http.StatusOK,
			response:  `{"object":"list","data":[` + automationResponseFixture + `],"pagination":{"has_more":true,"next_cursor":"next","previous_cursor":null}}`,
			wantQuery: url.Values{"limit": {"100"}},
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.GetAutomations(context.Background(), contractAccountID, requests.GetAutomationsParams{})
			},
			assertResult: func(t *testing.T, result any) {
				page := result.(*responses.PaginatedAutomationsResponse)
				require.Len(t, page.Data, 1)
				assertAutomation(t, &page.Data[0])
				assert.True(t, page.Pagination.HasMore)
			},
		},
		{
			name:           "create automation",
			method:         http.MethodPost,
			path:           automationsPath,
			status:         http.StatusCreated,
			response:       automationResponseFixture,
			idempotencyKey: "create-automation",
			wantBody:       `{"name":"Order follow-up","type":"transactional","timezone":"Europe/Berlin","definition":` + definitionJSON + `}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				definition := automationTestDefinition()
				return client.AutomationsAPI.CreateAutomation(context.Background(), contractAccountID, requests.CreateAutomationRequest{
					Name:       "Order follow-up",
					Type:       common.AutomationTypeTransactional,
					Timezone:   ahasend.String("Europe/Berlin"),
					Definition: &definition,
				}, WithIdempotencyKey("create-automation"))
			},
			assertResult: assertAutomation,
		},
		{
			name:           "preview automation",
			method:         http.MethodPost,
			path:           automationsPath + "/preview",
			status:         http.StatusOK,
			response:       `{"object":"automation_preview","from_time":"2026-11-01T00:00:00Z","to_time":"2026-12-01T00:00:00Z","triggers":[{"position":0,"events":12,"runs":null}]}`,
			idempotencyKey: "preview-automation",
			wantBody:       `{"type":"transactional","definition":` + definitionJSON + `,"from_time":"2026-11-01T00:00:00Z","to_time":"2026-12-01T00:00:00Z"}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.PreviewAutomation(context.Background(), contractAccountID, requests.PreviewAutomationRequest{
					Type:       common.AutomationTypeTransactional,
					Definition: automationTestDefinition(),
					FromTime:   &fromTime,
					ToTime:     &toTime,
				}, WithIdempotencyKey("preview-automation"))
			},
			assertResult: func(t *testing.T, result any) {
				preview := result.(*responses.AutomationPreview)
				require.Len(t, preview.Triggers, 1)
				require.NotNil(t, preview.Triggers[0].Events)
				assert.Equal(t, 12, *preview.Triggers[0].Events)
				assert.Nil(t, preview.Triggers[0].Runs)
			},
		},
		{
			name:           "simulate automation",
			method:         http.MethodPost,
			path:           automationsPath + "/simulate",
			status:         http.StatusOK,
			response:       `{"object":"automation_simulation","status":"exited","reason":"Order already paid","steps":[{"step_id":"check","step_type":"condition","entered_at":"2026-12-01T10:00:00Z","left_at":"2026-12-01T10:00:00Z","exit":"true","outcome":"done","cause":null,"event":null,"detail":{}},{"step_id":"stop","step_type":"exit","entered_at":"2026-12-01T10:00:00Z","left_at":"2026-12-01T10:00:00Z","exit":null,"outcome":"exited","cause":"exit_step","event":null,"detail":null}],"data":{"trigger":{"data":{"order_id":"A-1042"}}}}`,
			idempotencyKey: "simulate-automation",
			wantBody:       `{"type":"transactional","definition":` + definitionJSON + `,"email":"ada@example.com","trigger_position":0,"data":{"order_id":"A-1042"}}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.SimulateAutomation(context.Background(), contractAccountID, requests.SimulateAutomationRequest{
					Type:            common.AutomationTypeTransactional,
					Definition:      automationTestDefinition(),
					Email:           ahasend.String("ada@example.com"),
					TriggerPosition: ahasend.Int(0),
					Data:            map[string]any{"order_id": "A-1042"},
				}, WithIdempotencyKey("simulate-automation"))
			},
			assertResult: func(t *testing.T, result any) {
				simulation := result.(*responses.AutomationSimulation)
				assert.Equal(t, common.AutomationRunStatusExited, simulation.Status)
				require.Len(t, simulation.Steps, 2)
				require.NotNil(t, simulation.Steps[0].Exit)
				assert.Equal(t, common.AutomationNextTrue, *simulation.Steps[0].Exit)
				assert.Nil(t, simulation.Steps[0].Cause)
				assert.Nil(t, simulation.Steps[0].Event)
				assert.Equal(t, common.AutomationOutcomeExited, simulation.Steps[1].Outcome)
				require.NotNil(t, simulation.Steps[1].Cause)
				assert.Equal(t, common.AutomationCauseExitStep, *simulation.Steps[1].Cause)
				assert.Nil(t, simulation.Steps[1].Event)
			},
		},
		{
			name:     "get automation",
			method:   http.MethodGet,
			path:     automationPath,
			status:   http.StatusOK,
			response: automationResponseFixture,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.GetAutomation(context.Background(), contractAccountID, contractAutomationID)
			},
			assertResult: func(t *testing.T, result any) {
				assertAutomation(t, result)
				automation := result.(*responses.Automation)
				require.NotNil(t, automation.ProblemsTotal)
				assert.Equal(t, 1, *automation.ProblemsTotal)
				require.Len(t, automation.Problems, 1)
				assert.Equal(t, "steps[0].config.conditions[0].value.count", automation.Problems[0].Path)
				require.NotNil(t, automation.Draft.Definition)
				assert.Equal(t, automationTestDefinition(), *automation.Draft.Definition)
				count := automation.Draft.Definition.Steps[0].Condition.Config.Conditions[0].Condition.Value.Count.Count
				require.NotNil(t, count)
				assert.Equal(t, 1.5, *count)
			},
		},
		{
			name:        "update automation with a revision",
			method:      http.MethodPut,
			path:        automationPath,
			status:      http.StatusOK,
			response:    automationResponseFixture,
			wantIfMatch: `"3"`,
			wantBody:    `{"name":"Order follow-up","definition":` + definitionJSON + `}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				definition := automationTestDefinition()
				return client.AutomationsAPI.UpdateAutomation(context.Background(), contractAccountID, contractAutomationID, requests.UpdateAutomationRequest{
					Name:       ahasend.String("Order follow-up"),
					Definition: &definition,
				}, WithIfMatchRevision(3))
			},
			assertResult: assertAutomation,
		},
		{
			name:     "update automation without a revision",
			method:   http.MethodPut,
			path:     automationPath,
			status:   http.StatusOK,
			response: automationResponseFixture,
			wantBody: `{"timezone":"UTC"}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.UpdateAutomation(context.Background(), contractAccountID, contractAutomationID, requests.UpdateAutomationRequest{
					Timezone: ahasend.String("UTC"),
				})
			},
		},
		{
			name:         "delete automation",
			method:       http.MethodDelete,
			path:         automationPath,
			status:       http.StatusOK,
			response:     `{"message":"automation deleted"}`,
			assertResult: assertSuccess("automation deleted"),
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.DeleteAutomation(context.Background(), contractAccountID, contractAutomationID)
			},
		},
		{
			name:           "publish automation with a revision",
			method:         http.MethodPost,
			path:           automationPath + "/publish",
			status:         http.StatusOK,
			response:       automationResponseFixture,
			idempotencyKey: "publish-automation",
			wantIfMatch:    `"3"`,
			assertResult:   assertAutomation,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.PublishAutomation(context.Background(), contractAccountID, contractAutomationID, WithIfMatchRevision(3), WithIdempotencyKey("publish-automation"))
			},
		},
		{
			name:           "publish automation without a revision",
			method:         http.MethodPost,
			path:           automationPath + "/publish",
			status:         http.StatusAccepted,
			response:       automationResponseFixture,
			idempotencyKey: "publish-automation",
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.PublishAutomation(context.Background(), contractAccountID, contractAutomationID, WithIdempotencyKey("publish-automation"))
			},
		},
		{
			name:           "pause automation",
			method:         http.MethodPost,
			path:           automationPath + "/pause",
			status:         http.StatusOK,
			response:       automationResponseFixture,
			idempotencyKey: "pause-automation",
			assertResult:   assertAutomation,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.PauseAutomation(context.Background(), contractAccountID, contractAutomationID, WithIdempotencyKey("pause-automation"))
			},
		},
		{
			name:           "resume automation",
			method:         http.MethodPost,
			path:           automationPath + "/resume",
			status:         http.StatusOK,
			response:       automationResponseFixture,
			idempotencyKey: "resume-automation",
			assertResult:   assertAutomation,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.ResumeAutomation(context.Background(), contractAccountID, contractAutomationID, WithIdempotencyKey("resume-automation"))
			},
		},
		{
			name:           "stop automation",
			method:         http.MethodPost,
			path:           automationPath + "/stop",
			status:         http.StatusOK,
			response:       automationResponseFixture,
			idempotencyKey: "stop-automation",
			assertResult:   assertAutomation,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.StopAutomation(context.Background(), contractAccountID, contractAutomationID, WithIdempotencyKey("stop-automation"))
			},
		},
		{
			name:           "cancel automation runs",
			method:         http.MethodPost,
			path:           automationPath + "/cancel-runs",
			status:         http.StatusAccepted,
			response:       `{"message":"runs are being cancelled"}`,
			idempotencyKey: "cancel-automation-runs",
			assertResult:   assertSuccess("runs are being cancelled"),
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.CancelAutomationRuns(context.Background(), contractAccountID, contractAutomationID, WithIdempotencyKey("cancel-automation-runs"))
			},
		},
		{
			name:      "get automation versions",
			method:    http.MethodGet,
			path:      automationPath + "/versions",
			status:    http.StatusOK,
			response:  `{"object":"list","data":[` + automationVersionResponseFixture + `],"pagination":{"has_more":false,"next_cursor":null,"previous_cursor":null}}`,
			wantQuery: url.Values{"limit": {"20"}},
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.GetAutomationVersions(context.Background(), contractAccountID, contractAutomationID, requests.GetAutomationVersionsParams{})
			},
			assertResult: func(t *testing.T, result any) {
				page := result.(*responses.PaginatedAutomationVersionsResponse)
				require.Len(t, page.Data, 1)
				assert.Equal(t, common.AutomationVersionPublished, page.Data[0].Status)
				require.NotNil(t, page.Data[0].PublishedAt)
			},
		},
		{
			name:     "get automation statistics",
			method:   http.MethodGet,
			path:     automationPath + "/statistics",
			status:   http.StatusOK,
			response: `{"object":"automation_statistics","automation_id":"eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee","steps":[{"step_id":"check","step_type":"condition","entered":4,"in_step":null,"exits":[{"exit":"true","outcome":"done","count":3}],"messages":null}]}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.GetAutomationStatistics(context.Background(), contractAccountID, contractAutomationID, requests.GetAutomationStatisticsParams{})
			},
			assertResult: func(t *testing.T, result any) {
				statistics := result.(*responses.AutomationStatistics)
				assert.Equal(t, contractAutomationID, statistics.AutomationID)
				require.Len(t, statistics.Steps, 1)
				require.NotNil(t, statistics.Steps[0].Entered)
				assert.Equal(t, 4, *statistics.Steps[0].Entered)
				assert.Nil(t, statistics.Steps[0].InStep)
				assert.Nil(t, statistics.Steps[0].Messages)
				require.Len(t, statistics.Steps[0].Exits, 1)
				assert.Equal(t, 3, statistics.Steps[0].Exits[0].Count)
			},
		},
		{
			name:     "get automation statistics with email counts and exit causes",
			method:   http.MethodGet,
			path:     automationPath + "/statistics",
			status:   http.StatusOK,
			response: `{"object":"automation_statistics","automation_id":"eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee","steps":[{"step_id":"welcome","step_type":"send_email","entered":6,"in_step":0,"exits":[{"exit":"default","outcome":"done","cause":null,"event":null,"count":5},{"exit":null,"outcome":"exited","cause":"not_sent","event":null,"count":1}],"messages":{"reception_count":5,"delivered_count":5,"bounced_count":0,"suppressed_count":0,"complained_count":0,"unsubscribed_count":2,"opened_count":4,"clicked_count":1}},{"step_id":"wait","step_type":"delay","entered":5,"in_step":2,"exits":[{"exit":"default","outcome":"done","cause":null,"event":null,"count":1},{"exit":null,"outcome":"exited","cause":"exit_rule","event":"order.cancelled","count":2}],"messages":null}]}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.GetAutomationStatistics(context.Background(), contractAccountID, contractAutomationID, requests.GetAutomationStatisticsParams{})
			},
			assertResult: func(t *testing.T, result any) {
				statistics := result.(*responses.AutomationStatistics)
				require.Len(t, statistics.Steps, 2)

				welcome := statistics.Steps[0]
				require.NotNil(t, welcome.Messages)
				assert.Equal(t, responses.AutomationMessageCounts{
					ReceptionCount: 5, DeliveredCount: 5, UnsubscribedCount: 2, OpenedCount: 4, ClickedCount: 1,
				}, *welcome.Messages)
				require.Len(t, welcome.Exits, 2)
				assert.Nil(t, welcome.Exits[0].Cause)
				assert.Nil(t, welcome.Exits[0].Event)
				require.NotNil(t, welcome.Exits[1].Cause)
				assert.Equal(t, common.AutomationCauseNotSent, *welcome.Exits[1].Cause)
				assert.Nil(t, welcome.Exits[1].Event)

				wait := statistics.Steps[1]
				require.Len(t, wait.Exits, 2)
				assert.Nil(t, wait.Exits[1].Exit)
				assert.Equal(t, common.AutomationOutcomeExited, wait.Exits[1].Outcome)
				require.NotNil(t, wait.Exits[1].Cause)
				assert.Equal(t, common.AutomationCauseExitRule, *wait.Exits[1].Cause)
				require.NotNil(t, wait.Exits[1].Event)
				assert.Equal(t, "order.cancelled", *wait.Exits[1].Event)
				assert.Equal(t, 2, wait.Exits[1].Count)
			},
		},
		{
			name:      "get automation statistics of a window",
			method:    http.MethodGet,
			path:      automationPath + "/statistics",
			status:    http.StatusOK,
			response:  `{"object":"automation_statistics","automation_id":"eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee","steps":[]}`,
			wantQuery: url.Values{"from_time": {"2026-11-01T00:00:00Z"}, "to_time": {"2026-12-01T00:00:00Z"}},
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.GetAutomationStatistics(context.Background(), contractAccountID, contractAutomationID, requests.GetAutomationStatisticsParams{
					FromTime: &fromTime,
					ToTime:   &toTime,
				})
			},
		},
		{
			name:           "test automation",
			method:         http.MethodPost,
			path:           automationPath + "/test",
			status:         http.StatusCreated,
			response:       automationRunResponseFixture,
			idempotencyKey: "test-automation",
			wantBody:       `{"version":"draft","contact_id":"11111111-1111-4111-8111-111111111111","sandbox":true}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.TestAutomation(context.Background(), contractAccountID, contractAutomationID, requests.TestAutomationRequest{
					Version:   common.AutomationVersionDraft,
					ContactID: &contractContactID,
					Sandbox:   ahasend.Bool(true),
				}, WithIdempotencyKey("test-automation"))
			},
			assertResult: func(t *testing.T, result any) {
				run := result.(*responses.AutomationRun)
				assert.Equal(t, contractRunID, run.ID)
				assert.True(t, run.Test)
				assert.True(t, run.Sandbox)
				require.NotNil(t, run.Trigger.EventID)
				assert.Equal(t, contractEventID, *run.Trigger.EventID)
			},
		},
		{
			name:         "get automation runs",
			method:       http.MethodGet,
			path:         automationPath + "/runs",
			status:       http.StatusOK,
			response:     runsPage,
			wantQuery:    url.Values{"limit": {"100"}},
			assertResult: assertRunsPage,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.GetAutomationRuns(context.Background(), contractAccountID, contractAutomationID, requests.GetAutomationRunsParams{})
			},
		},
		{
			name:      "get automation runs in a status",
			method:    http.MethodGet,
			path:      automationPath + "/runs",
			status:    http.StatusOK,
			response:  runsPage,
			wantQuery: url.Values{"limit": {"100"}, "status": {"active"}},
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.GetAutomationRuns(context.Background(), contractAccountID, contractAutomationID, requests.GetAutomationRunsParams{
					Status: ahasend.String(common.AutomationRunStatusActive),
				})
			},
		},
		{
			name:     "get automation run",
			method:   http.MethodGet,
			path:     runPath,
			status:   http.StatusOK,
			response: exitedRun + `,"visits":[{"step_id":"check","step_type":"condition","seq":1,"entered_at":"2026-12-01T10:00:00Z","left_at":"2026-12-01T10:00:00Z","clock_at":null,"exit":"true","outcome":"done","cause":null,"event":null,"detail":{},"message_id":null},{"step_id":"wait","step_type":"delay","seq":2,"entered_at":"2026-12-01T10:00:00Z","left_at":"2026-12-01T12:00:00Z","clock_at":null,"exit":null,"outcome":"exited","cause":"exit_rule","event":"order.cancelled","detail":null,"message_id":null}]}`,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.GetAutomationRun(context.Background(), contractAccountID, contractAutomationID, contractRunID)
			},
			assertResult: func(t *testing.T, result any) {
				run := result.(*responses.AutomationRunDetail)
				assert.Equal(t, contractRunID, run.ID)
				assert.Equal(t, common.AutomationRunStatusExited, run.Status)
				require.NotNil(t, run.EndedAt)
				require.Len(t, run.Visits, 2)
				assert.Equal(t, common.AutomationStepTypeCondition, run.Visits[0].StepType)
				assert.Nil(t, run.Visits[0].MessageID)
				assert.Nil(t, run.Visits[0].Cause)
				assert.Nil(t, run.Visits[0].Event)
				assert.Equal(t, common.AutomationOutcomeExited, run.Visits[1].Outcome)
				require.NotNil(t, run.Visits[1].Cause)
				assert.Equal(t, common.AutomationCauseExitRule, *run.Visits[1].Cause)
				require.NotNil(t, run.Visits[1].Event)
				assert.Equal(t, "order.cancelled", *run.Visits[1].Event)
			},
		},
		{
			name:           "cancel automation run",
			method:         http.MethodPost,
			path:           runPath + "/cancel",
			status:         http.StatusOK,
			response:       `{"message":"run cancelled"}`,
			idempotencyKey: "cancel-automation-run",
			assertResult:   assertSuccess("run cancelled"),
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.CancelAutomationRun(context.Background(), contractAccountID, contractAutomationID, contractRunID, WithIdempotencyKey("cancel-automation-run"))
			},
		},
		{
			name:           "skip automation run wait",
			method:         http.MethodPost,
			path:           runPath + "/skip-wait",
			status:         http.StatusOK,
			response:       `{"message":"wait skipped"}`,
			idempotencyKey: "skip-automation-run-wait",
			wantBody:       `{"step_id":"wait"}`,
			assertResult:   assertSuccess("wait skipped"),
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.SkipAutomationRunWait(context.Background(), contractAccountID, contractAutomationID, contractRunID, requests.AutomationRunSkipWaitRequest{
					StepID: "wait",
				}, WithIdempotencyKey("skip-automation-run-wait"))
			},
		},
		{
			name:           "send automation run event",
			method:         http.MethodPost,
			path:           runPath + "/event",
			status:         http.StatusOK,
			response:       `{"message":"event received"}`,
			idempotencyKey: "send-automation-run-event",
			wantBody:       `{"step_id":"wait_paid","data":{"order_id":"A-1042"}}`,
			assertResult:   assertSuccess("event received"),
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.SendAutomationRunEvent(context.Background(), contractAccountID, contractAutomationID, contractRunID, requests.AutomationRunEventRequest{
					StepID: "wait_paid",
					Data:   map[string]any{"order_id": "A-1042"},
				}, WithIdempotencyKey("send-automation-run-event"))
			},
		},
		{
			name:         "get contact automation runs",
			method:       http.MethodGet,
			path:         accountPath + "/contacts/" + escapedEmail + "/automation-runs",
			status:       http.StatusOK,
			response:     runsPage,
			wantQuery:    url.Values{"limit": {"100"}},
			assertResult: assertRunsPage,
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.GetContactAutomationRuns(context.Background(), contractAccountID, rawEmail, requests.GetContactAutomationRunsParams{})
			},
		},
		{
			name:      "get contact automation runs by ID",
			method:    http.MethodGet,
			path:      accountPath + "/contacts/" + contractContactID.String() + "/automation-runs",
			status:    http.StatusOK,
			response:  runsPage,
			wantQuery: url.Values{"limit": {"10"}, "after": {"after-cursor"}},
			call: func(client *APIClient) (any, *http.Response, error) {
				return client.AutomationsAPI.GetContactAutomationRuns(context.Background(), contractAccountID, contractContactID.String(), requests.GetContactAutomationRunsParams{
					Limit: ahasend.Int32(10),
					After: ahasend.String("after-cursor"),
				})
			},
		},
	})

	t.Run("create automation without a key", func(t *testing.T) {
		key := sentIdempotencyKey(t, http.StatusCreated, automationResponseFixture, func(client *APIClient) error {
			_, _, err := client.AutomationsAPI.CreateAutomation(context.Background(), contractAccountID, requests.CreateAutomationRequest{
				Name: "Order follow-up",
				Type: common.AutomationTypeTransactional,
			})
			return err
		})
		assert.NotEmpty(t, key)
	})
}

func TestKeyedWritesRetryWithTheirIdempotencyKey(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		response string
		call     func(*APIClient, RequestOption) (*http.Response, error)
	}{
		{
			name:     "create contact field",
			status:   http.StatusCreated,
			response: contactFieldResponseFixture,
			call: func(client *APIClient, key RequestOption) (*http.Response, error) {
				_, httpResponse, err := client.ContactFieldsAPI.CreateContactField(context.Background(), contractAccountID, requests.CreateContactFieldRequest{
					Key:  "plan_tier",
					Type: common.ContactFieldTypeString,
				}, key)
				return httpResponse, err
			},
		},
		{
			name:     "send event",
			status:   http.StatusAccepted,
			response: eventReceiptFixture,
			call: func(client *APIClient, key RequestOption) (*http.Response, error) {
				_, httpResponse, err := client.EventsAPI.SendEvent(context.Background(), contractAccountID, requests.SendEventRequest{
					Event: "order.created",
					Email: ahasend.String("ada@example.com"),
				}, key)
				return httpResponse, err
			},
		},
		{
			name:     "send event batch",
			status:   http.StatusAccepted,
			response: `{"object":"list","stored":1,"failed":0,"data":[{"position":0,"outcome":"stored","id":"cdcdcdcd-cdcd-4dcd-8dcd-cdcdcdcdcdcd"}]}`,
			call: func(client *APIClient, key RequestOption) (*http.Response, error) {
				_, httpResponse, err := client.EventsAPI.SendEventBatch(context.Background(), contractAccountID, requests.SendEventBatchRequest{
					Data: []requests.SendEventRequest{{Event: "order.created", Email: ahasend.String("ada@example.com")}},
				}, key)
				return httpResponse, err
			},
		},
		{
			name:     "create automation",
			status:   http.StatusCreated,
			response: automationResponseFixture,
			call: func(client *APIClient, key RequestOption) (*http.Response, error) {
				_, httpResponse, err := client.AutomationsAPI.CreateAutomation(context.Background(), contractAccountID, requests.CreateAutomationRequest{
					Name: "Order follow-up",
					Type: common.AutomationTypeTransactional,
				}, key)
				return httpResponse, err
			},
		},
		{
			name:     "test automation",
			status:   http.StatusCreated,
			response: automationRunResponseFixture,
			call: func(client *APIClient, key RequestOption) (*http.Response, error) {
				_, httpResponse, err := client.AutomationsAPI.TestAutomation(context.Background(), contractAccountID, contractAutomationID, requests.TestAutomationRequest{
					Version: common.AutomationVersionDraft,
					Email:   ahasend.String("ada@example.com"),
				}, key)
				return httpResponse, err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var keys []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				keys = append(keys, r.Header.Get("Idempotency-Key"))
				w.Header().Set("Content-Type", "application/json")
				if len(keys) == 1 {
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = w.Write([]byte(`{"message":"try again"}`))
					return
				}
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.response))
			}))
			defer server.Close()
			serverURL, err := url.Parse(server.URL)
			require.NoError(t, err)

			cfg := NewConfiguration()
			cfg.Host = serverURL.Host
			cfg.Scheme = serverURL.Scheme
			cfg.APIKey = "test-key"
			cfg.RetryConfig.Enabled = true
			cfg.RetryConfig.MaxRetries = 2
			cfg.RetryConfig.BaseDelay = time.Millisecond
			cfg.RetryConfig.MaxDelay = time.Millisecond
			client := NewAPIClientWithConfig(cfg)

			httpResponse, err := tt.call(client, WithIdempotencyKey("keyed-write"))

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tt.status, httpResponse.StatusCode)
			assert.Equal(t, []string{"keyed-write", "keyed-write"}, keys)
		})
	}
}

// declaredConflictRow is a refusal that a call gets, and the error type that
// the client gives it.
type declaredConflictRow struct {
	name           string
	status         int
	headers        map[string]string
	message        string
	call           func(*APIClient) error
	wantType       ErrorType
	wantRetryAfter int
}

// runDeclaredConflictRows runs each row against a server that refuses the
// call with the row's status, headers and message.
func runDeclaredConflictRows(t *testing.T, rows []declaredConflictRow) {
	t.Helper()

	for _, tt := range rows {
		t.Run(tt.name, func(t *testing.T) {
			client, cleanup := newContractTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				for key, value := range tt.headers {
					w.Header().Set(key, value)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(`{"message":"` + tt.message + `"}`))
			})
			defer cleanup()

			err := tt.call(client)

			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.status, apiErr.StatusCode)
			assert.Equal(t, tt.wantType, apiErr.Type)
			assert.Equal(t, tt.wantRetryAfter, apiErr.RetryAfter)
			assert.Equal(t, tt.message, apiErr.Message)
		})
	}
}

var inProgressHeaders = map[string]string{"Idempotent-Replayed": "false", "Retry-After": "5"}

const inProgressMessage = "request with this idempotency key is in progress"

func TestContactFieldsAPIClassifiesConflicts(t *testing.T) {
	createContactField := func(client *APIClient) error {
		_, _, err := client.ContactFieldsAPI.CreateContactField(context.Background(), contractAccountID, requests.CreateContactFieldRequest{
			Key:  "plan_tier",
			Type: common.ContactFieldTypeString,
		}, WithIdempotencyKey("create-contact-field"))
		return err
	}

	runDeclaredConflictRows(t, []declaredConflictRow{
		{
			name:     "create refusal",
			status:   http.StatusConflict,
			message:  "An account can have at most 100 contact fields. Delete a field to add another.",
			call:     createContactField,
			wantType: ErrorTypeConflict,
		},
		{
			name:    "delete refusal",
			status:  http.StatusConflict,
			message: "Used by segments: Engaged. Change those segments first.",
			call: func(client *APIClient) error {
				_, _, err := client.ContactFieldsAPI.DeleteContactField(context.Background(), contractAccountID, "plan_tier")
				return err
			},
			wantType: ErrorTypeConflict,
		},
		{
			name:           "create in progress",
			status:         http.StatusConflict,
			headers:        inProgressHeaders,
			message:        inProgressMessage,
			call:           createContactField,
			wantType:       ErrorTypeIdempotencyConflict,
			wantRetryAfter: 5,
		},
	})
}

func TestEventsAPIClassifiesConflicts(t *testing.T) {
	runDeclaredConflictRows(t, []declaredConflictRow{
		{
			name:    "delete refusal",
			status:  http.StatusConflict,
			message: "The event name has a last event.",
			call: func(client *APIClient) error {
				_, _, err := client.EventsAPI.DeleteEventName(context.Background(), contractAccountID, "order.created")
				return err
			},
			wantType: ErrorTypeConflict,
		},
		{
			name:    "send in progress",
			status:  http.StatusConflict,
			headers: inProgressHeaders,
			message: inProgressMessage,
			call: func(client *APIClient) error {
				_, _, err := client.EventsAPI.SendEvent(context.Background(), contractAccountID, requests.SendEventRequest{
					Event: "order.created",
					Email: ahasend.String("ada@example.com"),
				}, WithIdempotencyKey("send-event"))
				return err
			},
			wantType:       ErrorTypeIdempotencyConflict,
			wantRetryAfter: 5,
		},
	})
}

func TestAutomationsAPIClassifiesConflicts(t *testing.T) {
	createAutomation := func(client *APIClient) error {
		_, _, err := client.AutomationsAPI.CreateAutomation(context.Background(), contractAccountID, requests.CreateAutomationRequest{
			Name: "Order follow-up",
			Type: common.AutomationTypeTransactional,
		}, WithIdempotencyKey("create-automation"))
		return err
	}
	testAutomation := func(client *APIClient) error {
		_, _, err := client.AutomationsAPI.TestAutomation(context.Background(), contractAccountID, contractAutomationID, requests.TestAutomationRequest{
			Version: common.AutomationVersionDraft,
			Email:   ahasend.String("ada@example.com"),
		}, WithIdempotencyKey("test-automation"))
		return err
	}
	updateAutomation := func(client *APIClient) error {
		_, _, err := client.AutomationsAPI.UpdateAutomation(context.Background(), contractAccountID, contractAutomationID, requests.UpdateAutomationRequest{
			Name: ahasend.String("Order follow-up"),
		}, WithIfMatchRevision(3))
		return err
	}
	const busy = "The automation is being changed. Try again in a moment."
	const staleRevision = "This change was made from a revision that is not the automation's current one. Read the automation again, and make the change on its current revision."

	runDeclaredConflictRows(t, []declaredConflictRow{
		{
			name:     "create refusal",
			status:   http.StatusConflict,
			message:  "An account can have at most 100 automations. Delete an automation to add another.",
			call:     createAutomation,
			wantType: ErrorTypeConflict,
		},
		{
			name:     "test refusal",
			status:   http.StatusConflict,
			message:  "The automation has no draft. Save a draft first.",
			call:     testAutomation,
			wantType: ErrorTypeConflict,
		},
		{
			name:     "update busy",
			status:   http.StatusConflict,
			message:  busy,
			call:     updateAutomation,
			wantType: ErrorTypeConflict,
		},
		{
			name:           "create in progress",
			status:         http.StatusConflict,
			headers:        inProgressHeaders,
			message:        inProgressMessage,
			call:           createAutomation,
			wantType:       ErrorTypeIdempotencyConflict,
			wantRetryAfter: 5,
		},
		{
			name:           "test in progress",
			status:         http.StatusConflict,
			headers:        inProgressHeaders,
			message:        inProgressMessage,
			call:           testAutomation,
			wantType:       ErrorTypeIdempotencyConflict,
			wantRetryAfter: 5,
		},
		{
			name:     "update from an old revision",
			status:   http.StatusPreconditionFailed,
			message:  staleRevision,
			call:     updateAutomation,
			wantType: ErrorTypePreconditionFailed,
		},
		{
			name:    "publish from an old revision",
			status:  http.StatusPreconditionFailed,
			message: staleRevision,
			call: func(client *APIClient) error {
				_, _, err := client.AutomationsAPI.PublishAutomation(context.Background(), contractAccountID, contractAutomationID, WithIfMatchRevision(3))
				return err
			},
			wantType: ErrorTypePreconditionFailed,
		},
	})
}
