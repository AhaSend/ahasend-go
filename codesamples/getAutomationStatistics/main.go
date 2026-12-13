package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/AhaSend/ahasend-go/api"
	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/google/uuid"
)

func main() {
	client := api.NewAPIClient(api.WithAPIKey(os.Getenv("AHASEND_API_KEY")))
	accountID := uuid.MustParse(os.Getenv("AHASEND_ACCOUNT_ID"))
	ctx := context.Background()

	automationID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	fromTime := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	toTime := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	response, _, err := client.AutomationsAPI.GetAutomationStatistics(ctx, accountID, automationID, requests.GetAutomationStatisticsParams{
		FromTime: &fromTime,
		ToTime:   &toTime,
	})
	if err != nil {
		log.Fatalf("Error getting automation statistics: %v", err)
	}
	// A number that is not read in time is nil, so check each one.
	for _, step := range response.Steps {
		entered := "not read in time"
		if step.Entered != nil {
			entered = fmt.Sprint(*step.Entered)
		}
		fmt.Printf("%s entered: %s\n", step.StepID, entered)
		if step.StepType != nil && *step.StepType == common.AutomationStepTypeSendEmail && step.Messages != nil {
			fmt.Printf("%s delivered: %d\n", step.StepID, step.Messages.DeliveredCount)
		}
	}
}
