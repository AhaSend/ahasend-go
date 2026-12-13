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

	// The field's values leave every contact in the background.
	response, _, err := client.ContactFieldsAPI.DeleteContactField(ctx, accountID, "plan_tier")
	if err != nil {
		log.Fatalf("Error deleting contact field: %v", err)
	}
	fmt.Println(response.Message)
}
