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

	automationID := uuid.MustParse("11111111-1111-4111-8111-111111111111")

	// The definition replaces the draft.
	definition := common.AutomationDefinition{
		SchemaVersion: common.AutomationSchemaVersion,
		Triggers: []common.AutomationTrigger{
			{Event: &common.AutomationEventTrigger{Event: "order.created"}},
		},
		Start: "wait",
		Steps: []common.AutomationStep{
			{Delay: &common.AutomationDelayStep{
				ID:     "wait",
				Config: &common.AutomationDelayConfig{Duration: "1d"},
				Next:   map[string]string{common.AutomationNextDefault: "review"},
			}},
			{SendEmail: &common.AutomationSendEmailStep{
				ID: "review",
				Config: &common.AutomationSendEmailConfig{
					TemplateID: "9a2e7c41-0b3d-4f5e-8a6b-7c8d9e0f1a2b",
					DomainID:   "14b3c2d1-5e6f-4a7b-8c9d-0e1f2a3b4c5d",
					From:       "hello",
					FromName:   "Shop",
				},
			}},
		},
	}

	// 3 is the Revision of the automation that the change is made from.
	// When a later save changed it, the API refuses the update with 412.
	response, _, err := client.AutomationsAPI.UpdateAutomation(ctx, accountID, automationID, requests.UpdateAutomationRequest{
		Name:       ahasend.String("Review request"),
		Definition: &definition,
	}, api.WithIfMatchRevision(3))
	if err != nil {
		log.Fatalf("Error updating automation: %v", err)
	}
	// Problems lists the first problems that the checks find; ProblemsTotal
	// counts them all.
	problems := 0
	if response.ProblemsTotal != nil {
		problems = *response.ProblemsTotal
	}
	fmt.Printf("Revision %d, %d problems\n", response.Revision, problems)
}
