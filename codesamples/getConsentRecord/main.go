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

	recordID := uuid.MustParse("11111111-1111-4111-8111-111111111111")

	record, _, err := client.ConsentRecordsAPI.GetConsentRecord(ctx, accountID, recordID)
	if err != nil {
		log.Fatalf("Error getting consent record: %v", err)
	}
	fmt.Printf("%s agreed to: %s\n", record.Email, record.ConsentText)
	for _, list := range record.Lists {
		// EndReason is nil while the consent for the list holds.
		if list.EndReason != nil {
			fmt.Printf("%s: ended (%s)\n", list.ListName, *list.EndReason)
		} else {
			fmt.Printf("%s: holds\n", list.ListName)
		}
	}
}
