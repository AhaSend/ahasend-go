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

	// A test run acts for real on its contact, with a clock of its own that
	// only SkipAutomationRunWait moves. With Sandbox, its emails are sandbox
	// messages, which are not delivered.
	response, _, err := client.AutomationsAPI.TestAutomation(ctx, accountID, automationID, requests.TestAutomationRequest{
		Version: common.AutomationVersionDraft,
		Email:   ahasend.String("ada@example.com"),
		Data:    map[string]any{"order_id": "A-1042", "total": 129.5},
		Sandbox: ahasend.Bool(true),
	})
	if err != nil {
		log.Fatalf("Error testing automation: %v", err)
	}
	fmt.Printf("Test run %s %s at step %s\n", response.ID, response.Status, response.StepID)
}
