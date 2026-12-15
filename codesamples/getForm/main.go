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

	formID := uuid.MustParse("11111111-1111-4111-8111-111111111111")

	response, _, err := client.FormsAPI.GetForm(ctx, accountID, formID)
	if err != nil {
		log.Fatalf("Error getting form: %v", err)
	}
	fmt.Printf("%s is %s at %s\n", response.Name, response.State, response.URLs.Page)
	// Publish is nil when the last publish went through.
	if response.Publish != nil {
		fmt.Printf("Last publish: %s: %s\n", response.Publish.Status, response.Publish.Message)
	}
}
