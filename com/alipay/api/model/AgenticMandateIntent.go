package model

type AgenticMandateIntent struct {
	DeclineThreshold   *AgenticDeclineThreshold `json:"declineThreshold,omitempty"`
	EffectiveFromTime  string                   `json:"effectiveFromTime,omitempty"`
	EffectiveUntilTime string                   `json:"effectiveUntilTime,omitempty"`
	PreferredMerchant  *AgenticIntentMerchant   `json:"preferredMerchant,omitempty"`
	AllowedMerchant    []*AgenticIntentMerchant `json:"allowedMerchant,omitempty"`
	ConsumerPrompt     string                   `json:"consumerPrompt,omitempty"`
	IntentDesc         string                   `json:"intentDesc,omitempty"`
}
