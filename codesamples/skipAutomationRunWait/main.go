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

	// Name the step that the test run waits in, so a request that is sent
	// again after the run moved on changes nothing.
	response, _, err := client.AutomationsAPI.SkipAutomationRunWait(ctx, accountID, automationID, runID, requests.AutomationRunSkipWaitRequest{
		StepID: "wait_paid",
	})
	if err != nil {
		log.Fatalf("Error skipping the wait: %v", err)
	}
	fmt.Println(response.Message)
}
