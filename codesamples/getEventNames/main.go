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

	response, _, err := client.EventsAPI.GetEventNames(ctx, accountID)
	if err != nil {
		log.Fatalf("Error listing event names: %v", err)
	}
	for _, name := range response.Data {
		lastEvent := "none"
		if name.LastEventOn != nil {
			lastEvent = *name.LastEventOn
		}
		fmt.Printf("%s (last event: %s)\n", name.Name, lastEvent)
	}
}
