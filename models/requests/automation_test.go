package requests

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateAutomationRequestWithNothingEncodesAsAnEmptyObject(t *testing.T) {
	encoded, err := json.Marshal(UpdateAutomationRequest{})
	require.NoError(t, err)
	assert.JSONEq(t, `{}`, string(encoded))
}

func TestCreateAutomationRequestWithoutDefinitionOrTimezoneSendsNameAndType(t *testing.T) {
	encoded, err := json.Marshal(CreateAutomationRequest{Name: "Order follow-up", Type: common.AutomationTypeTransactional})
	require.NoError(t, err)
	assert.JSONEq(t, `{"name":"Order follow-up","type":"transactional"}`, string(encoded))
}

func TestTestAutomationRequestSendsATriggerPositionOfZero(t *testing.T) {
	first := 0

	encoded, err := json.Marshal(TestAutomationRequest{Version: common.AutomationVersionDraft, TriggerPosition: &first})
	require.NoError(t, err)
	assert.Contains(t, string(encoded), `"trigger_position":0`)
}

func TestPreviewAutomationRequestWritesFromTimeAsRFC3339(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)

	encoded, err := json.Marshal(PreviewAutomationRequest{
		Type:       common.AutomationTypeMarketing,
		Definition: common.AutomationDefinition{SchemaVersion: common.AutomationSchemaVersion},
		FromTime:   &from,
	})
	require.NoError(t, err)
	assert.JSONEq(t, `{"type":"marketing","definition":{"schema_version":1},"from_time":"2026-11-01T00:00:00Z"}`, string(encoded))
}
