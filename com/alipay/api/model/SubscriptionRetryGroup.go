package model

type SubscriptionRetryGroup struct {
	Enabled       *bool    `json:"enabled,omitempty"`
	IntervalsDays *[]int32 `json:"intervalsDays,omitempty"`
}
