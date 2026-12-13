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

	// The preview reads only the triggers and the entry rule, over the last
	// 30 days, and saves nothing.
	response, _, err := client.AutomationsAPI.PreviewAutomation(ctx, accountID, requests.PreviewAutomationRequest{
		Type: common.AutomationTypeTransactional,
		Definition: common.AutomationDefinition{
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
		},
	})
	if err != nil {
		log.Fatalf("Error previewing automation: %v", err)
	}
	for _, trigger := range response.Triggers {
		if trigger.Events == nil || trigger.Runs == nil {
			fmt.Printf("Trigger %d: not read in time\n", trigger.Position)
			continue
		}
		fmt.Printf("Trigger %d: %d events, %d runs\n", trigger.Position, *trigger.Events, *trigger.Runs)
	}
}
