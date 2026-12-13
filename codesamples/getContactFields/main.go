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

	response, _, err := client.ContactFieldsAPI.GetContactFields(ctx, accountID)
	if err != nil {
		log.Fatalf("Error listing contact fields: %v", err)
	}
	for _, field := range response.Data {
		fmt.Printf("%s %q (%s)\n", field.Key, field.Label, field.Type)
	}
}
