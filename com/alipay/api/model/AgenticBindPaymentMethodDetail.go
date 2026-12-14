package model

type AgenticBindPaymentMethodDetail struct {
	Card      *AgenticBindCard `json:"card,omitempty"`
	CardToken string           `json:"cardToken,omitempty"`
}
