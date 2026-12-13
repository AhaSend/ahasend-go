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

	response, _, err := client.EventsAPI.GetEventName(ctx, accountID, "order.created")
	if err != nil {
		log.Fatalf("Error getting event name: %v", err)
	}
	for field, fieldType := range response.Fields {
		fmt.Printf("%s: %s\n", field, fieldType)
	}
}
