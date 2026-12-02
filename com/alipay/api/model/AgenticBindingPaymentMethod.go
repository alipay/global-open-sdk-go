package model

type AgenticBindingPaymentMethod struct {
	PaymentMethodType string `json:"paymentMethodType,omitempty"`
	SelectedCardBrand string `json:"selectedCardBrand,omitempty"`
}
