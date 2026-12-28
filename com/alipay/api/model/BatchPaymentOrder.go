package model

type BatchPaymentOrder struct {
	PaymentRequestId   string              `json:"paymentRequestId,omitempty"`
	ReferenceOrderId   string              `json:"referenceOrderId,omitempty"`
	OrderDescription   string              `json:"orderDescription,omitempty"`
	OrderAmount        *Amount             `json:"orderAmount,omitempty"`
	SettlementStrategy *SettlementStrategy `json:"settlementStrategy,omitempty"`
	Merchant           *Merchant           `json:"merchant,omitempty"`
	Buyer              *Buyer              `json:"buyer,omitempty"`
}
