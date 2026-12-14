package model

type AgenticBindPaymentMethod struct {
	PaymentMethodType   string                          `json:"paymentMethodType,omitempty"`
	PaymentMethodDetail *AgenticBindPaymentMethodDetail `json:"paymentMethodDetail,omitempty"`
}
