package model

type MerchantSubscriptionInfo struct {
	PeriodRule            *PeriodRule `json:"periodRule,omitempty"`
	IsAuthorizationAndPay bool        `json:"isAuthorizationAndPay,omitempty"`
	SingleAmount          *Amount     `json:"singleAmount,omitempty"`
	TotalAmount           *Amount     `json:"totalAmount,omitempty"`
	TotalPaymentTime      int32       `json:"totalPaymentTime,omitempty"`
}
