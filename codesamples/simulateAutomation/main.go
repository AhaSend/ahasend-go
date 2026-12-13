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

	// The simulation stores no run, sends no email and changes no contact.
	response, _, err := client.AutomationsAPI.SimulateAutomation(ctx, accountID, requests.SimulateAutomationRequest{
		Type: common.AutomationTypeTransactional,
		Definition: common.AutomationDefinition{
			SchemaVersion: common.AutomationSchemaVersion,
			Triggers: []common.AutomationTrigger{
				{Event: &common.AutomationEventTrigger{Event: "order.created"}},
			},
			Start: "store_order",
			Steps: []common.AutomationStep{
				{UpdateContact: &common.AutomationUpdateContactStep{
					ID: "store_order",
					Config: &common.AutomationUpdateContactConfig{
						Fields: map[string]*common.AutomationValue{
							"attributes.last_order": {Path: &common.AutomationPathValue{Path: "trigger.data.order_id"}},
						},
					},
				}},
			},
		},
		Email: ahasend.String("ada@example.com"),
		Data:  map[string]any{"order_id": "A-1042", "total": 129.5},
	})
	if err != nil {
		log.Fatalf("Error simulating automation: %v", err)
	}
	fmt.Printf("Status: %s\n", response.Status)
	for _, step := range response.Steps {
		fmt.Printf("%s: %s\n", step.StepType, step.Outcome)
	}
}
