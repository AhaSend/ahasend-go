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

	// A form that a list uses for double opt-in can't be deleted until the
	// list changes.
	response, _, err := client.FormsAPI.DeleteForm(ctx, accountID, formID)
	if err != nil {
		log.Fatalf("Error deleting form: %v", err)
	}
	fmt.Println(response.Message)
}
