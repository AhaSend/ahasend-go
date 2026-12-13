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

	response, _, err := client.AutomationsAPI.GetAutomations(ctx, accountID, requests.GetAutomationsParams{})
	if err != nil {
		log.Fatalf("Error listing automations: %v", err)
	}
	for _, automation := range response.Data {
		fmt.Printf("%s %s (revision %d)\n", automation.Name, automation.State, automation.Revision)
	}
}
