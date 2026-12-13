package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/AhaSend/ahasend-go/api"
	"github.com/google/uuid"
)

func main() {
	client := api.NewAPIClient(api.WithAPIKey(os.Getenv("AHASEND_API_KEY")))
	accountID := uuid.MustParse(os.Getenv("AHASEND_ACCOUNT_ID"))
	ctx := context.Background()

	automationID := uuid.MustParse("11111111-1111-4111-8111-111111111111")

	// The runs end shortly after the answer; the automation's state stays.
	response, _, err := client.AutomationsAPI.CancelAutomationRuns(ctx, accountID, automationID)
	if err != nil {
		log.Fatalf("Error cancelling automation runs: %v", err)
	}
	fmt.Println(response.Message)
}
