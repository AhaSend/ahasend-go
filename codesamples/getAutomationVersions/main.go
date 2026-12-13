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

	response, _, err := client.AutomationsAPI.GetAutomationVersions(ctx, accountID, automationID, requests.GetAutomationVersionsParams{})
	if err != nil {
		log.Fatalf("Error listing automation versions: %v", err)
	}
	for _, version := range response.Data {
		publishedAt := "not published"
		if version.PublishedAt != nil {
			publishedAt = version.PublishedAt.String()
		}
		fmt.Printf("Version %d %s (%s)\n", version.Number, version.Status, publishedAt)
	}
}
