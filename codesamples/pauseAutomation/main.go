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

	// No run starts, and each live run holds in its step until a resume.
	response, _, err := client.AutomationsAPI.PauseAutomation(ctx, accountID, automationID)
	if err != nil {
		log.Fatalf("Error pausing automation: %v", err)
	}
	fmt.Println(response.State)
}
