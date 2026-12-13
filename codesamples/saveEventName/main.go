package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/AhaSend/ahasend-go/api"
	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/google/uuid"
)

func main() {
	client := api.NewAPIClient(api.WithAPIKey(os.Getenv("AHASEND_API_KEY")))
	accountID := uuid.MustParse(os.Getenv("AHASEND_ACCOUNT_ID"))
	ctx := context.Background()

	// The types replace all the types that the name had, and hold for the
	// events that come after the save.
	response, _, err := client.EventsAPI.SaveEventName(ctx, accountID, "order.created", requests.SaveEventNameRequest{
		Fields: common.EventNameFields{
			"total":   common.EventFieldTypeNumber,
			"paid_at": common.EventFieldTypeDate,
		},
	})
	if err != nil {
		log.Fatalf("Error saving event name: %v", err)
	}
	for field, fieldType := range response.Fields {
		fmt.Printf("%s: %s\n", field, fieldType)
	}
}
