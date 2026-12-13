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

	response, _, err := client.ContactFieldsAPI.UpdateContactField(ctx, accountID, "plan_tier", requests.UpdateContactFieldRequest{
		Label: "Plan level",
	})
	if err != nil {
		log.Fatalf("Error updating contact field: %v", err)
	}
	fmt.Println(response.Label)
}
