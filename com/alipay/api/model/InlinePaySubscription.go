package model

type InlinePaySubscription struct {
	CustomerId            string                             `json:"customerId,omitempty"`
	CustomerEmail         string                             `json:"customerEmail,omitempty"`
	PriceItems            []*InlineSubscriptionPriceItem     `json:"priceItems,omitempty"`
	TrialSettings         *InlineSubscriptionTrialSettings   `json:"trialSettings,omitempty"`
	PaymentBehavior       string                             `json:"paymentBehavior,omitempty"`
	CollectionMethod      string                             `json:"collectionMethod,omitempty"`
	CancelAtPeriodEnd     *bool                              `json:"cancelAtPeriodEnd,omitempty"`
	Description           string                             `json:"description,omitempty"`
	Discounts             []*BillingDiscount                 `json:"discounts,omitempty"`
	SubscriptionNotifyUrl string                             `json:"subscriptionNotifyUrl,omitempty"`
	AutomaticTax          *AutomaticTax                      `json:"automaticTax,omitempty"`
	TaxCalculationId      string                             `json:"taxCalculationId,omitempty"`
	SendReceipt           *bool                              `json:"sendReceipt,omitempty"`
	CustomerDetails       *InlineSubscriptionCustomerDetails `json:"customerDetails,omitempty"`
}
