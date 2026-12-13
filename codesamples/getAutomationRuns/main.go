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

	response, _, err := client.AutomationsAPI.GetAutomationRuns(ctx, accountID, automationID, requests.GetAutomationRunsParams{
		Status: ahasend.String(common.AutomationRunStatusActive),
	})
	if err != nil {
		log.Fatalf("Error listing automation runs: %v", err)
	}
	for _, run := range response.Data {
		fmt.Printf("Run %s of contact %s at step %s\n", run.ID, run.ContactID, run.StepID)
	}
}
