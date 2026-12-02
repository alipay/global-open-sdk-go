package model

type AgenticSessionOrder struct {
	PaymentAmount    *Amount               `json:"paymentAmount,omitempty"`
	Merchant         *AgenticOrderMerchant `json:"merchant,omitempty"`
	Goods            []*AgenticGoods       `json:"goods,omitempty"`
	CheckoutJwt      string                `json:"checkoutJwt,omitempty"`
	ReferenceOrderId string                `json:"referenceOrderId,omitempty"`
}
