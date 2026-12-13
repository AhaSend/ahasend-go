package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/AhaSend/ahasend-go"
	"github.com/AhaSend/ahasend-go/api"
	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/google/uuid"
)

func main() {
	client := api.NewAPIClient(api.WithAPIKey(os.Getenv("AHASEND_API_KEY")))
	accountID := uuid.MustParse(os.Getenv("AHASEND_ACCOUNT_ID"))
	ctx := context.Background()

	// The key and the type never change; only the label can.
	response, _, err := client.ContactFieldsAPI.CreateContactField(ctx, accountID, requests.CreateContactFieldRequest{
		Key:   "plan_tier",
		Label: ahasend.String("Plan tier"),
		Type:  common.ContactFieldTypeString,
	})
	if err != nil {
		log.Fatalf("Error creating contact field: %v", err)
	}
	fmt.Printf("Created contact field %s\n", response.Key)
}
