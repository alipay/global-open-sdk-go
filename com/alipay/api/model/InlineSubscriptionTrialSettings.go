package model

type InlineSubscriptionTrialSettings struct {
	TrialPeriodDays *int32 `json:"trialPeriodDays,omitempty"`
	TrialEnd        string `json:"trialEnd,omitempty"`
}
