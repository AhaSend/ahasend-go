package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/AhaSend/ahasend-go"
	"github.com/AhaSend/ahasend-go/api"
	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/google/uuid"
)

func main() {
	client := api.NewAPIClient(api.WithAPIKey(os.Getenv("AHASEND_API_KEY")))
	accountID := uuid.MustParse(os.Getenv("AHASEND_ACCOUNT_ID"))
	ctx := context.Background()

	// IDs in a definition are strings.
	listID := "6f1c2a52-8f2e-4d8e-9a3b-1c2d3e4f5a6b"
	domainID := "14b3c2d1-5e6f-4a7b-8c9d-0e1f2a3b4c5d"

	// An order over 100, or a new confirmed list member, starts a run, once
	// per order. The run thanks the contact, waits up to 3 days for the
	// order to be paid, and stores the order on the contact or sends a
	// reminder. A cancelled order ends the run.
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
			{List: &common.AutomationListTrigger{
				ListID: listID,
				On:     common.AutomationOnSubscribed,
			}},
		},
		Entry: &common.AutomationEntry{
			Mode: common.AutomationEntryOnce,
			Key:  "trigger.data.order_id",
		},
		ExitOn: []common.AutomationExitRule{
			{Event: &common.AutomationEventExitRule{Event: "order.cancelled"}},
		},
		Start: "welcome",
		Steps: []common.AutomationStep{
			{SendEmail: &common.AutomationSendEmailStep{
				ID: "welcome",
				Config: &common.AutomationSendEmailConfig{
					TemplateID: "9a2e7c41-0b3d-4f5e-8a6b-7c8d9e0f1a2b",
					DomainID:   domainID,
					From:       "hello",
					FromName:   "Shop",
				},
				Next: map[string]string{common.AutomationNextDefault: "wait_paid"},
			}},
			{WaitForEvent: &common.AutomationWaitForEventStep{
				ID: "wait_paid",
				Config: &common.AutomationWaitForEventConfig{
					Event:   "order.paid",
					Timeout: "3d",
					Filter: &common.AutomationConditionGroup{
						Match: common.AutomationMatchAll,
						Conditions: []common.AutomationConditionRule{
							{Condition: &common.AutomationCondition{
								Field: "event.data.order_id",
								Op:    common.SegmentOpEqual,
								Value: &common.AutomationValue{Path: &common.AutomationPathValue{Path: "trigger.data.order_id"}},
							}},
						},
					},
				},
				Next: map[string]string{
					common.AutomationNextReceived: "thanks",
					common.AutomationNextTimeout:  "remind",
				},
			}},
			{UpdateContact: &common.AutomationUpdateContactStep{
				ID: "thanks",
				Config: &common.AutomationUpdateContactConfig{
					Fields: map[string]*common.AutomationValue{
						"attributes.last_order": {Path: &common.AutomationPathValue{Path: "trigger.data.order_id"}},
					},
				},
			}},
			{SendEmail: &common.AutomationSendEmailStep{
				ID: "remind",
				Config: &common.AutomationSendEmailConfig{
					TemplateID: "2c4e6a8b-1d3f-4a5b-9c7d-8e0f1a2b3c4d",
					DomainID:   domainID,
					From:       "hello",
					FromName:   "Shop",
				},
			}},
		},
	}

	// The SDK sends a fresh Idempotency-Key with this POST and reuses it on
	// its own retries, so a retried request creates no second automation.
	response, _, err := client.AutomationsAPI.CreateAutomation(ctx, accountID, requests.CreateAutomationRequest{
		Name:       "Order follow-up",
		Type:       common.AutomationTypeTransactional,
		Timezone:   ahasend.String("Europe/Berlin"),
		Definition: &definition,
	})
	if err != nil {
		log.Fatalf("Error creating automation: %v", err)
	}
	fmt.Printf("Created automation %s (%s)\n", response.ID, response.State)
	// A draft can be unfinished; a publish refuses it while it has problems.
	for _, problem := range response.Problems {
		fmt.Printf("Problem at %s: %s\n", problem.Path, problem.Message)
	}
}
