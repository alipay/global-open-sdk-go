package model

type InlineCreatedSubscription struct {
	SubscriptionId        string                           `json:"subscriptionId,omitempty"`
	CustomerId            string                           `json:"customerId,omitempty"`
	InvoiceId             string                           `json:"invoiceId,omitempty"`
	Status                string                           `json:"status,omitempty"`
	CurrentPeriodStart    string                           `json:"currentPeriodStart,omitempty"`
	CurrentPeriodEnd      string                           `json:"currentPeriodEnd,omitempty"`
	BillingCycleAnchor    string                           `json:"billingCycleAnchor,omitempty"`
	TrialStart            string                           `json:"trialStart,omitempty"`
	TrialEnd              string                           `json:"trialEnd,omitempty"`
	Description           string                           `json:"description,omitempty"`
	CollectionMethod      string                           `json:"collectionMethod,omitempty"`
	SubscriptionNotifyUrl string                           `json:"subscriptionNotifyUrl,omitempty"`
	SendReceipt           *bool                            `json:"sendReceipt,omitempty"`
	SubscriptionItems     []*InlineCreatedSubscriptionItem `json:"subscriptionItems,omitempty"`
	Discounts             []*BillingDiscount               `json:"discounts,omitempty"`
}
