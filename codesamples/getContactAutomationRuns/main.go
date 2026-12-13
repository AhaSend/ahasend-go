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

	// Pass the raw email; the SDK encodes it once in the path.
	response, _, err := client.AutomationsAPI.GetContactAutomationRuns(ctx, accountID, "User+Tag@Example.COM", requests.GetContactAutomationRunsParams{})
	if err != nil {
		log.Fatalf("Error listing the contact's automation runs: %v", err)
	}
	for _, run := range response.Data {
		fmt.Printf("Automation %s: %s\n", run.AutomationID, run.Status)
	}
}
