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

	response, _, err := client.EventsAPI.SendEventBatch(ctx, accountID, requests.SendEventBatchRequest{
		Data: []requests.SendEventRequest{
			{
				Event: "order.created",
				Email: ahasend.String("ada@example.com"),
				Data:  map[string]any{"order_id": "A-1042"},
			},
			{
				Event:      "order.created",
				Email:      ahasend.String("grace@example.com"),
				ExternalID: ahasend.String("crm-1042"),
				Data:       map[string]any{"order_id": "A-1043"},
			},
		},
	})
	if err != nil {
		log.Fatalf("Error sending events: %v", err)
	}
	// Each event is checked alone: a refused event does not stop the others.
	fmt.Printf("Stored %d, failed %d\n", response.Stored, response.Failed)
	for _, result := range response.Data {
		if result.Outcome == common.EventOutcomeFailed {
			fmt.Printf("Event %d failed: %s\n", result.Position, result.Reason)
		}
	}
}
