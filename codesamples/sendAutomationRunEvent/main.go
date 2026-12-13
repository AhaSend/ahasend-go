package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/AhaSend/ahasend-go/api"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/google/uuid"
)

func main() {
	client := api.NewAPIClient(api.WithAPIKey(os.Getenv("AHASEND_API_KEY")))
	accountID := uuid.MustParse(os.Getenv("AHASEND_ACCOUNT_ID"))
	ctx := context.Background()

	automationID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	runID := uuid.MustParse("22222222-2222-4222-8222-222222222222")

	// The event is for this test run alone: it is not stored.
	response, _, err := client.AutomationsAPI.SendAutomationRunEvent(ctx, accountID, automationID, runID, requests.AutomationRunEventRequest{
		StepID: "wait_paid",
		Data:   map[string]any{"order_id": "A-1042"},
	})
	if err != nil {
		log.Fatalf("Error sending the run its event: %v", err)
	}
	fmt.Println(response.Message)
}
