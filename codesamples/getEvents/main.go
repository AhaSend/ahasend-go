package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/AhaSend/ahasend-go"
	"github.com/AhaSend/ahasend-go/api"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/google/uuid"
)

func main() {
	client := api.NewAPIClient(api.WithAPIKey(os.Getenv("AHASEND_API_KEY")))
	accountID := uuid.MustParse(os.Getenv("AHASEND_ACCOUNT_ID"))
	ctx := context.Background()

	// The latest received events come first.
	response, _, err := client.EventsAPI.GetEvents(ctx, accountID, requests.GetEventsParams{
		Email: ahasend.String("ada@example.com"),
		Event: ahasend.String("order.created"),
	})
	if err != nil {
		log.Fatalf("Error listing events: %v", err)
	}
	for _, event := range response.Data {
		fmt.Printf("%s %s %v\n", event.Event, event.ReceivedAt, event.Data)
	}
}
