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
	runID := uuid.MustParse("22222222-2222-4222-8222-222222222222")

	response, _, err := client.AutomationsAPI.GetAutomationRun(ctx, accountID, automationID, runID)
	if err != nil {
		log.Fatalf("Error getting automation run: %v", err)
	}
	fmt.Printf("Status: %s\n", response.Status)
	for _, visit := range response.Visits {
		exit := "none"
		if visit.Exit != nil {
			exit = *visit.Exit
		}
		fmt.Printf("%s: exit %s, %s\n", visit.StepID, exit, visit.Outcome)
	}
}
