package model

type AgenticTokenOrder struct {
	PaymentAmount    *Amount               `json:"paymentAmount,omitempty"`
	Merchant         *AgenticOrderMerchant `json:"merchant,omitempty"`
	Goods            []*AgenticGoods       `json:"goods,omitempty"`
	ReferenceOrderId string                `json:"referenceOrderId,omitempty"`
}
