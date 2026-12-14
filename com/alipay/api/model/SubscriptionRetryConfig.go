package model

type SubscriptionRetryConfig struct {
	Card                    *SubscriptionRetryGroup `json:"card,omitempty"`
	NonCard                 *SubscriptionRetryGroup `json:"nonCard,omitempty"`
	SubscriptionFinalStatus string                  `json:"subscriptionFinalStatus,omitempty"`
	InvoiceFinalStatus      string                  `json:"invoiceFinalStatus,omitempty"`
	ReactivationCondition   string                  `json:"reactivationCondition,omitempty"`
}
