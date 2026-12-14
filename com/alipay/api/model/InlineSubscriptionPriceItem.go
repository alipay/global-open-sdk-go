package model

type InlineSubscriptionPriceItem struct {
	PriceId                    string  `json:"priceId,omitempty"`
	Quantity                   *int32  `json:"quantity,omitempty"`
	PaymentWithSpecifiedAmount *Amount `json:"paymentWithSpecifiedAmount,omitempty"`
}
