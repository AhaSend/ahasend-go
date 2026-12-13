package responses

import (
	"encoding/json"
	"testing"

	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// automationFixture is a draft automation, without its draft, problems and
// problem count.
const automationFixture = `{
	"object":"automation",
	"id":"eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee",
	"created_at":"2026-12-01T10:00:00Z",
	"updated_at":"2026-12-01T11:00:00Z",
	"name":"Order follow-up",
	"type":"transactional",
	"state":"draft",
	"timezone":"UTC",
	"revision":3,
	"active_since":null,
	"published":null`

// automationRunFixture is a live test run, without its closing brace.
const automationRunFixture = `{
	"object":"automation_run",
	"id":"ffffffff-ffff-4fff-8fff-ffffffffffff",
	"automation_id":"eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee",
	"version_id":"abababab-abab-4bab-8bab-abababababab",
	"contact_id":"11111111-1111-4111-8111-111111111111",
	"status":"active",
	"reason":null,
	"step_id":"wait_paid",
	"test":true,
	"sandbox":true,
	"created_at":"2026-12-01T10:00:00Z",
	"updated_at":"2026-12-01T10:05:00Z",
	"entered_step_at":"2026-12-01T10:05:00Z",
	"wake_at":null,
	"clock_at":"2026-12-01T10:00:00Z",
	"clock_wake_at":"2026-12-04T10:00:00Z",
	"ended_at":null,
	"trigger":{"type":"event","event":"order.created","event_id":null,"occurred_at":"2026-12-01T10:00:00Z","data":{"order_id":"A-1042","total":129.5}}`

func TestAutomationDecodesNullVersionsAndProblemsAsNil(t *testing.T) {
	payload := automationFixture + `,"draft":null,"problems":null,"problems_total":null}`

	var automation Automation
	require.NoError(t, json.Unmarshal([]byte(payload), &automation))

	assert.Equal(t, uuid.MustParse("eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"), automation.ID)
	assert.Equal(t, int64(3), automation.Revision)
	assert.Nil(t, automation.ActiveSince)
	assert.Nil(t, automation.Published)
	assert.Nil(t, automation.Draft)
	assert.Nil(t, automation.Problems)
	assert.Nil(t, automation.ProblemsTotal)
}

func TestAutomationDecodesAnEmptyProblemListAsEmpty(t *testing.T) {
	payload := automationFixture + `,"draft":null,"problems":[],"problems_total":0}`

	var automation Automation
	require.NoError(t, json.Unmarshal([]byte(payload), &automation))

	require.NotNil(t, automation.Problems)
	assert.Empty(t, automation.Problems)
	require.NotNil(t, automation.ProblemsTotal)
	assert.Equal(t, 0, *automation.ProblemsTotal)
}

func TestAutomationVersionWithoutDefinitionHasNone(t *testing.T) {
	payload := automationFixture + `,
		"draft":{"object":"automation_version","id":"abababab-abab-4bab-8bab-abababababab","number":1,"status":"draft","check_note":null,"created_at":"2026-12-01T10:00:00Z","published_at":null},
		"problems":null,
		"problems_total":null
	}`

	var automation Automation
	require.NoError(t, json.Unmarshal([]byte(payload), &automation))

	require.NotNil(t, automation.Draft)
	assert.Equal(t, common.AutomationVersionDraft, automation.Draft.Status)
	assert.Nil(t, automation.Draft.Definition)
	assert.Nil(t, automation.Draft.CheckNote)
	assert.Nil(t, automation.Draft.PublishedAt)
}

func TestAutomationRunDetailDecodesItsRunAndVisits(t *testing.T) {
	payload := automationRunFixture + `,
		"visits":[
			{"step_id":"welcome","step_type":"send_email","seq":0,"entered_at":"2026-12-01T10:00:00Z","left_at":"2026-12-01T10:05:00Z","clock_at":"2026-12-01T10:00:00Z","exit":"default","outcome":"done","detail":null,"message_id":"cdcdcdcd-cdcd-4dcd-8dcd-cdcdcdcdcdcd"}
		]
	}`

	var run AutomationRunDetail
	require.NoError(t, json.Unmarshal([]byte(payload), &run))

	assert.Equal(t, uuid.MustParse("ffffffff-ffff-4fff-8fff-ffffffffffff"), run.ID)
	assert.Equal(t, common.AutomationRunStatusActive, run.Status)
	assert.True(t, run.Test)
	assert.Nil(t, run.WakeAt)
	require.NotNil(t, run.ClockWakeAt)
	assert.Equal(t, common.AutomationTriggerTypeEvent, run.Trigger.Type)
	assert.Nil(t, run.Trigger.EventID)
	assert.Equal(t, "A-1042", run.Trigger.Data["order_id"])
	require.Len(t, run.Visits, 1)
	visit := run.Visits[0]
	assert.Equal(t, common.AutomationStepTypeSendEmail, visit.StepType)
	require.NotNil(t, visit.Exit)
	assert.Equal(t, common.AutomationNextDefault, *visit.Exit)
	assert.Equal(t, common.AutomationOutcomeDone, visit.Outcome)
	assert.Nil(t, visit.Detail)
	require.NotNil(t, visit.MessageID)
	assert.Equal(t, uuid.MustParse("cdcdcdcd-cdcd-4dcd-8dcd-cdcdcdcdcdcd"), *visit.MessageID)
}

func TestAutomationStepStatisticsDecodesNumbersNotReadInTimeAsNil(t *testing.T) {
	var step AutomationStepStatistics
	require.NoError(t, json.Unmarshal([]byte(`{"step_id":"welcome","step_type":"send_email","entered":null,"in_step":null,"exits":null,"messages":null}`), &step))

	require.NotNil(t, step.StepType)
	assert.Equal(t, common.AutomationStepTypeSendEmail, *step.StepType)
	assert.Nil(t, step.Entered)
	assert.Nil(t, step.InStep)
	assert.Nil(t, step.Exits)
	assert.Nil(t, step.Messages)
}

func TestAutomationTriggerPreviewDecodesCountsNotReadInTimeAsNil(t *testing.T) {
	var trigger AutomationTriggerPreview
	require.NoError(t, json.Unmarshal([]byte(`{"position":1,"events":null,"runs":null}`), &trigger))

	assert.Equal(t, 1, trigger.Position)
	assert.Nil(t, trigger.Events)
	assert.Nil(t, trigger.Runs)
}
