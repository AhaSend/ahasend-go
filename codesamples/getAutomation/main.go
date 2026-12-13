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

	response, _, err := client.AutomationsAPI.GetAutomation(ctx, accountID, automationID)
	if err != nil {
		log.Fatalf("Error getting automation: %v", err)
	}
	fmt.Printf("%s (revision %d)\n", response.State, response.Revision)
	// A publish refuses a draft with any problem.
	for _, problem := range response.Problems {
		fmt.Printf("Problem at %s: %s\n", problem.Path, problem.Message)
	}
}
