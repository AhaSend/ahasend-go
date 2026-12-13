package common

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// automationDefinitionExample is the AutomationDefinition example of the API
// specification.
const automationDefinitionExample = `{
	"schema_version":1,
	"triggers":[
		{"type":"event","event":"order.created","filter":{"match":"all","conditions":[
			{"field":"event.data.total","op":"greater","value":100}
		]}},
		{"type":"list","list_id":"6f1c2a52-8f2e-4d8e-9a3b-1c2d3e4f5a6b","on":"subscribed"}
	],
	"entry":{"mode":"once","key":"trigger.data.order_id"},
	"exit_on":[{"type":"event","event":"order.cancelled"}],
	"start":"welcome",
	"steps":[
		{"id":"welcome","type":"send_email","config":{
			"template_id":"9a2e7c41-0b3d-4f5e-8a6b-7c8d9e0f1a2b",
			"domain_id":"14b3c2d1-5e6f-4a7b-8c9d-0e1f2a3b4c5d",
			"from":"hello","from_name":"Shop"
		},"next":{"default":"wait_paid"}},
		{"id":"wait_paid","type":"wait_for_event","config":{
			"event":"order.paid","timeout":"3d",
			"filter":{"match":"all","conditions":[
				{"field":"event.data.order_id","op":"equal","value":{"path":"trigger.data.order_id"}}
			]}
		},"next":{"received":"thanks","timeout":"remind"}},
		{"id":"thanks","type":"update_contact","config":{"fields":{
			"attributes.last_order":{"path":"trigger.data.order_id"}
		}}},
		{"id":"remind","type":"send_email","config":{
			"template_id":"2c4e6a8b-1d3f-4a5b-9c7d-8e0f1a2b3c4d",
			"domain_id":"14b3c2d1-5e6f-4a7b-8c9d-0e1f2a3b4c5d",
			"from":"hello","from_name":"Shop"
		}}
	]
}`

func TestAutomationDefinitionRoundTripsTheSpecExample(t *testing.T) {
	var definition AutomationDefinition
	require.NoError(t, json.Unmarshal([]byte(automationDefinitionExample), &definition))

	assert.Equal(t, AutomationSchemaVersion, definition.SchemaVersion)
	require.Len(t, definition.Triggers, 2)
	require.NotNil(t, definition.Triggers[0].Event)
	require.NotNil(t, definition.Triggers[1].List)
	require.NotNil(t, definition.Entry)
	assert.Equal(t, AutomationEntryOnce, definition.Entry.Mode)
	require.Len(t, definition.ExitOn, 1)
	require.NotNil(t, definition.ExitOn[0].Event)
	assert.Equal(t, "welcome", definition.Start)
	require.Len(t, definition.Steps, 4)
	require.NotNil(t, definition.Steps[0].SendEmail)
	require.NotNil(t, definition.Steps[1].WaitForEvent)
	require.NotNil(t, definition.Steps[2].UpdateContact)
	require.NotNil(t, definition.Steps[3].SendEmail)

	filter := definition.Steps[1].WaitForEvent.Config.Filter
	require.NotNil(t, filter)
	require.Len(t, filter.Conditions, 1)
	require.NotNil(t, filter.Conditions[0].Condition)
	value := filter.Conditions[0].Condition.Value
	require.NotNil(t, value)
	assert.Equal(t, &AutomationPathValue{Path: "trigger.data.order_id"}, value.Path)

	encoded, err := json.Marshal(definition)
	require.NoError(t, err)
	assert.JSONEq(t, automationDefinitionExample, string(encoded))
}

func TestAutomationOneOfWrappersRefuseToEncode(t *testing.T) {
	unknown := json.RawMessage(`{"type":"later"}`)

	tests := []struct {
		name  string
		value any
	}{
		{name: "trigger with no variant", value: AutomationTrigger{}},
		{name: "trigger with two variants", value: AutomationTrigger{Event: &AutomationEventTrigger{}, List: &AutomationListTrigger{}}},
		{name: "trigger with Unknown and a variant", value: AutomationTrigger{Contact: &AutomationContactTrigger{}, Unknown: unknown}},
		{name: "trigger whose variant holds another type", value: AutomationTrigger{Event: &AutomationEventTrigger{Type: AutomationTriggerTypeList}}},
		{name: "exit rule with no variant", value: AutomationExitRule{}},
		{name: "exit rule with two variants", value: AutomationExitRule{Event: &AutomationEventExitRule{}, Segment: &AutomationSegmentExitRule{}}},
		{name: "exit rule with Unknown and a variant", value: AutomationExitRule{Segment: &AutomationSegmentExitRule{}, Unknown: unknown}},
		{name: "exit rule whose variant holds another type", value: AutomationExitRule{Segment: &AutomationSegmentExitRule{Type: AutomationTriggerTypeEvent}}},
		{name: "step with no variant", value: AutomationStep{}},
		{name: "step with two variants", value: AutomationStep{Delay: &AutomationDelayStep{ID: "wait"}, Exit: &AutomationExitStep{ID: "end"}}},
		{name: "step with Unknown and a variant", value: AutomationStep{Delay: &AutomationDelayStep{ID: "wait"}, Unknown: unknown}},
		{name: "step whose variant holds another type", value: AutomationStep{Delay: &AutomationDelayStep{ID: "wait", Type: AutomationStepTypeExit}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := json.Marshal(tt.value)
			assert.Error(t, err)
		})
	}
}

func TestAutomationOneOfWrappersWriteTheTypeOfAVariantWithoutOne(t *testing.T) {
	trigger := &AutomationEventTrigger{Event: "order.created"}
	rule := &AutomationSegmentExitRule{SegmentID: "3b2a1c0d-4e5f-4a6b-8c7d-9e0f1a2b3c4d", On: AutomationOnEntered}
	step := &AutomationDelayStep{ID: "wait", Config: &AutomationDelayConfig{Duration: "3d"}}

	tests := []struct {
		name        string
		value       any
		want        string
		variantType *string
	}{
		{name: "trigger", value: AutomationTrigger{Event: trigger}, want: `{"type":"event","event":"order.created"}`, variantType: &trigger.Type},
		{name: "exit rule", value: AutomationExitRule{Segment: rule}, want: `{"type":"segment","segment_id":"3b2a1c0d-4e5f-4a6b-8c7d-9e0f1a2b3c4d","on":"entered"}`, variantType: &rule.Type},
		{name: "step", value: AutomationStep{Delay: step}, want: `{"id":"wait","type":"delay","config":{"duration":"3d"}}`, variantType: &step.Type},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(tt.value)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(encoded))
			assert.Equal(t, "", *tt.variantType, "the caller's variant keeps its empty Type")
		})
	}
}

// automationOneOfTargets makes an empty value of each one-of wrapper to
// decode into.
var automationOneOfTargets = []struct {
	name   string
	target func() any
}{
	{name: "trigger", target: func() any { return &AutomationTrigger{} }},
	{name: "exit rule", target: func() any { return &AutomationExitRule{} }},
	{name: "step", target: func() any { return &AutomationStep{} }},
}

func TestAutomationOneOfWrappersRefuseToDecode(t *testing.T) {
	inputs := []struct {
		name string
		json string
	}{
		{name: "null", json: `null`},
		{name: "object without type", json: `{"event":"order.created"}`},
		{name: "type that is a number", json: `{"type":1}`},
		{name: "array", json: `[{"type":"event"}]`},
		{name: "string", json: `"event"`},
		{name: "number", json: `1`},
	}

	for _, wrapper := range automationOneOfTargets {
		for _, input := range inputs {
			t.Run(wrapper.name+"/"+input.name, func(t *testing.T) {
				assert.Error(t, json.Unmarshal([]byte(input.json), wrapper.target()))
			})
		}
	}
}

func TestAutomationOneOfWrappersKeepAnUnknownTypeAsItIs(t *testing.T) {
	const later = `{"type":"later","config":{"anything":[1,"two",null]},"next":{"default":"end"}}`

	for _, wrapper := range automationOneOfTargets {
		t.Run(wrapper.name, func(t *testing.T) {
			target := wrapper.target()
			require.NoError(t, json.Unmarshal([]byte(later), target))

			value := reflect.ValueOf(target).Elem().Interface()
			assert.Equal(t, []string{"Unknown"}, setVariants(value))
			assert.JSONEq(t, later, string(reflect.ValueOf(target).Elem().FieldByName("Unknown").Bytes()))

			encoded, err := json.Marshal(value)
			require.NoError(t, err)
			assert.JSONEq(t, later, string(encoded))
		})
	}
}

func TestAutomationVariantsRoundTrip(t *testing.T) {
	trigger := func() any { return &AutomationTrigger{} }
	rule := func() any { return &AutomationExitRule{} }
	step := func() any { return &AutomationStep{} }

	tests := []struct {
		name    string
		target  func() any
		json    string
		variant string
	}{
		{
			name:    "event trigger",
			target:  trigger,
			json:    `{"type":"event","event":"order.created","filter":{"match":"all","conditions":[{"field":"event.data.total","op":"greater","value":100}]}}`,
			variant: "Event",
		},
		{
			name:    "list trigger",
			target:  trigger,
			json:    `{"type":"list","list_id":"6f1c2a52-8f2e-4d8e-9a3b-1c2d3e4f5a6b","on":"subscribed"}`,
			variant: "List",
		},
		{
			name:    "segment trigger",
			target:  trigger,
			json:    `{"type":"segment","segment_id":"3b2a1c0d-4e5f-4a6b-8c7d-9e0f1a2b3c4d","on":"entered"}`,
			variant: "Segment",
		},
		{
			name:    "contact trigger",
			target:  trigger,
			json:    `{"type":"contact","on":"created"}`,
			variant: "Contact",
		},
		{
			name:    "event exit rule",
			target:  rule,
			json:    `{"type":"event","event":"order.cancelled"}`,
			variant: "Event",
		},
		{
			name:    "segment exit rule",
			target:  rule,
			json:    `{"type":"segment","segment_id":"3b2a1c0d-4e5f-4a6b-8c7d-9e0f1a2b3c4d","on":"exited"}`,
			variant: "Segment",
		},
		{
			name:   "send email step",
			target: step,
			json: `{"id":"welcome","name":"Welcome","description":"Greets the contact.","type":"send_email","config":{` +
				`"template_id":"9a2e7c41-0b3d-4f5e-8a6b-7c8d9e0f1a2b","domain_id":"14b3c2d1-5e6f-4a7b-8c9d-0e1f2a3b4c5d",` +
				`"from":"hello","from_name":"Shop","reply_to":"replies@example.com","reply_to_name":"Shop team",` +
				`"subject":"Welcome","preview_text":"Your order is in"},"next":{"default":"wait","not_sent":"end"}}`,
			variant: "SendEmail",
		},
		{
			name:    "delay step",
			target:  step,
			json:    `{"id":"wait","type":"delay","config":{"duration":"3d"},"next":{"default":"check"}}`,
			variant: "Delay",
		},
		{
			name:   "condition step",
			target: step,
			json: `{"id":"check","type":"condition","config":{"match":"any","conditions":[` +
				`{"field":"segment","op":"in","value":"3b2a1c0d-4e5f-4a6b-8c7d-9e0f1a2b3c4d"},` +
				`{"match":"all","conditions":[{"field":"campaign_count","op":"opened_at_least","value":{"count":3,"since":"90 days ago"}}]}` +
				`]},"next":{"true":"tag","false":"end"}}`,
			variant: "Condition",
		},
		{
			name:   "wait for event step",
			target: step,
			json: `{"id":"wait_paid","type":"wait_for_event","config":{"event":"order.paid","timeout":"3d","filter":{"match":"all","conditions":[` +
				`{"field":"event.data.order_id","op":"equal","value":{"path":"trigger.data.order_id"}}]}},` +
				`"next":{"received":"thanks","timeout":"remind"}}`,
			variant: "WaitForEvent",
		},
		{
			name:   "update contact step",
			target: step,
			json: `{"id":"tag","type":"update_contact","config":{"fields":{"first_name":"Ada","attributes.score":12.5,` +
				`"attributes.vip":true,"attributes.old":null,"attributes.last_order":{"path":"trigger.data.order_id"}}},` +
				`"next":{"default":"join"}}`,
			variant: "UpdateContact",
		},
		{
			name:    "add to list step",
			target:  step,
			json:    `{"id":"join","type":"add_to_list","config":{"list_id":"6f1c2a52-8f2e-4d8e-9a3b-1c2d3e4f5a6b"},"next":{"default":"leave"}}`,
			variant: "AddToList",
		},
		{
			name:    "remove from list step",
			target:  step,
			json:    `{"id":"leave","type":"remove_from_list","config":{"list_id":"6f1c2a52-8f2e-4d8e-9a3b-1c2d3e4f5a6b"},"next":{"default":"end"}}`,
			variant: "RemoveFromList",
		},
		{
			name:    "exit step",
			target:  step,
			json:    `{"id":"end","type":"exit","config":{"reason":"The order was paid"}}`,
			variant: "Exit",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := tt.target()
			require.NoError(t, json.Unmarshal([]byte(tt.json), target))

			value := reflect.ValueOf(target).Elem().Interface()
			assert.Equal(t, []string{tt.variant}, setVariants(value))

			encoded, err := json.Marshal(value)
			require.NoError(t, err)
			assert.JSONEq(t, tt.json, string(encoded))
		})
	}
}

// setVariants names the fields of a one-of wrapper that are set.
func setVariants(wrapper any) []string {
	value := reflect.ValueOf(wrapper)
	var names []string
	for i := 0; i < value.NumField(); i++ {
		if !value.Field(i).IsNil() {
			names = append(names, value.Type().Field(i).Name)
		}
	}
	return names
}

func TestAutomationConditionRuleDecodesGroupsAndConditionsAsTheAPIDoes(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		isGroup bool
	}{
		{name: "empty conditions", json: `{"conditions":[]}`, isGroup: true},
		{name: "match alone", json: `{"match":"any"}`, isGroup: true},
		{name: "match with null conditions", json: `{"match":"any","conditions":null}`, isGroup: true},
		{name: "condition", json: `{"field":"trigger.event","op":"equal","value":"x"}`},
		{name: "condition with an empty match", json: `{"match":"","field":"trigger.event","op":"is_null"}`},
		{name: "condition with null conditions", json: `{"conditions":null,"field":"trigger.event","op":"is_null"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var rule AutomationConditionRule
			require.NoError(t, json.Unmarshal([]byte(tt.json), &rule))

			if tt.isGroup {
				assert.NotNil(t, rule.Group)
				assert.Nil(t, rule.Condition)
				return
			}
			assert.NotNil(t, rule.Condition)
			assert.Nil(t, rule.Group)
		})
	}
}

func TestAutomationConditionRuleRefusesNull(t *testing.T) {
	var group AutomationConditionGroup
	err := json.Unmarshal([]byte(`{"match":"all","conditions":[null]}`), &group)
	require.Error(t, err)
}

func TestAutomationConditionRuleRefusesBothOrNeitherPart(t *testing.T) {
	condition := &AutomationCondition{Field: "trigger.event", Op: SegmentOpIsNotNull}
	group := &AutomationNestedConditionGroup{Match: AutomationMatchAll, Conditions: []AutomationCondition{*condition}}

	tests := []struct {
		name string
		rule AutomationConditionRule
	}{
		{name: "both", rule: AutomationConditionRule{Condition: condition, Group: group}},
		{name: "neither", rule: AutomationConditionRule{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := json.Marshal(tt.rule)
			assert.Error(t, err)
		})
	}
}

func TestAutomationNestedGroupWithoutConditionsStaysAGroup(t *testing.T) {
	encoded, err := json.Marshal(AutomationNestedConditionGroup{})
	require.NoError(t, err)
	assert.JSONEq(t, `{"conditions":[]}`, string(encoded))

	encoded, err = json.Marshal(AutomationConditionRule{Group: &AutomationNestedConditionGroup{}})
	require.NoError(t, err)
	assert.JSONEq(t, `{"conditions":[]}`, string(encoded))

	var rule AutomationConditionRule
	require.NoError(t, json.Unmarshal(encoded, &rule))
	assert.NotNil(t, rule.Group)
	assert.Nil(t, rule.Condition)
}

func TestAutomationNestedGroupWritesItsMatch(t *testing.T) {
	x := "x"
	encoded, err := json.Marshal(AutomationNestedConditionGroup{
		Match:      AutomationMatchAny,
		Conditions: []AutomationCondition{{Field: "trigger.event", Op: SegmentOpEqual, Value: &AutomationValue{String: &x}}},
	})
	require.NoError(t, err)
	assert.JSONEq(t, `{"match":"any","conditions":[{"field":"trigger.event","op":"equal","value":"x"}]}`, string(encoded))
}

func TestAutomationNestedGroupRoundTripsThroughARule(t *testing.T) {
	const nested = `{"match":"any","conditions":[{"field":"trigger.event","op":"equal","value":"x"}]}`

	var rule AutomationConditionRule
	require.NoError(t, json.Unmarshal([]byte(nested), &rule))
	require.NotNil(t, rule.Group)

	encoded, err := json.Marshal(rule)
	require.NoError(t, err)
	assert.JSONEq(t, nested, string(encoded))
}

func TestAutomationConditionGroupWithNothingEncodesAsAnEmptyObject(t *testing.T) {
	encoded, err := json.Marshal(AutomationConditionGroup{})
	require.NoError(t, err)
	assert.JSONEq(t, `{}`, string(encoded))
}

func TestAutomationValueRoundTrips(t *testing.T) {
	text := "x"
	whole := float64(3)
	decimal := 1.5
	yes := true
	no := false
	three := float64(3)
	zero := float64(0)

	tests := []struct {
		name  string
		json  string
		value AutomationValue
	}{
		{name: "string", json: `"x"`, value: AutomationValue{String: &text}},
		{name: "whole number", json: `3`, value: AutomationValue{Number: &whole}},
		{name: "decimal", json: `1.5`, value: AutomationValue{Number: &decimal}},
		{name: "true", json: `true`, value: AutomationValue{Bool: &yes}},
		{name: "false", json: `false`, value: AutomationValue{Bool: &no}},
		{name: "count", json: `{"count":3,"since":"90 days ago"}`, value: AutomationValue{Count: &AutomationCampaignCount{Count: &three, Since: "90 days ago"}}},
		{name: "decimal count", json: `{"count":1.5,"since":"90 days ago"}`, value: AutomationValue{Count: &AutomationCampaignCount{Count: &decimal, Since: "90 days ago"}}},
		{name: "count without a count", json: `{"since":"90 days ago"}`, value: AutomationValue{Count: &AutomationCampaignCount{Since: "90 days ago"}}},
		{name: "empty object", json: `{}`, value: AutomationValue{Count: &AutomationCampaignCount{}}},
		{name: "count of zero", json: `{"count":0}`, value: AutomationValue{Count: &AutomationCampaignCount{Count: &zero}}},
		{name: "path", json: `{"path":"trigger.data.order_id"}`, value: AutomationValue{Path: &AutomationPathValue{Path: "trigger.data.order_id"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var decoded AutomationValue
			require.NoError(t, json.Unmarshal([]byte(tt.json), &decoded))
			assert.Equal(t, tt.value, decoded)

			encoded, err := json.Marshal(decoded)
			require.NoError(t, err)
			assert.JSONEq(t, tt.json, string(encoded))
		})
	}
}

func TestAutomationValueRefusesNoFieldOrTwoFields(t *testing.T) {
	text := "x"
	yes := true

	tests := []struct {
		name  string
		value AutomationValue
	}{
		{name: "no field", value: AutomationValue{}},
		{name: "two fields", value: AutomationValue{String: &text, Bool: &yes}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := json.Marshal(tt.value)
			assert.Error(t, err)
		})
	}
}

func TestAutomationValueRefusesAnArray(t *testing.T) {
	var value AutomationValue
	assert.Error(t, json.Unmarshal([]byte(`[1]`), &value))
}

func TestAutomationUpdateContactConfigWritesANilValueAsNull(t *testing.T) {
	encoded, err := json.Marshal(AutomationUpdateContactConfig{Fields: map[string]*AutomationValue{"first_name": nil}})
	require.NoError(t, err)
	assert.JSONEq(t, `{"fields":{"first_name":null}}`, string(encoded))

	var config AutomationUpdateContactConfig
	require.NoError(t, json.Unmarshal([]byte(`{"fields":{"first_name":null}}`), &config))
	value, ok := config.Fields["first_name"]
	assert.True(t, ok, "the field stays present")
	assert.Nil(t, value)
}

func TestAutomationStepWithoutConfigOrNextOmitsThem(t *testing.T) {
	const wait = `{"id":"wait","type":"delay"}`

	var step AutomationStep
	require.NoError(t, json.Unmarshal([]byte(wait), &step))
	require.NotNil(t, step.Delay)
	assert.Nil(t, step.Delay.Config)
	assert.Nil(t, step.Delay.Next)

	encoded, err := json.Marshal(step)
	require.NoError(t, err)
	assert.JSONEq(t, wait, string(encoded))
}

func TestAutomationConditionWithoutAValueOmitsIt(t *testing.T) {
	encoded, err := json.Marshal(AutomationCondition{Field: "trigger.event", Op: SegmentOpIsNull})
	require.NoError(t, err)
	assert.JSONEq(t, `{"field":"trigger.event","op":"is_null"}`, string(encoded))
}
