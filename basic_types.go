package ahasend

import "time"

func String(str string) *string {
	return &str
}

func Bool(b bool) *bool {
	return &b
}

func Int(i int) *int {
	return &i
}

func Int32(i int32) *int32 {
	return &i
}

func Int64(i int64) *int64 {
	return &i
}

// Float64 returns a pointer to f, for an optional number such as
// common.AutomationCampaignCount.Count or common.AutomationValue.Number.
func Float64(f float64) *float64 {
	return &f
}

func Time(t time.Time) *time.Time {
	return &t
}
