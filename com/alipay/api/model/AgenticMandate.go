package model

type AgenticMandate struct {
	MandateId string                `json:"mandateId,omitempty"`
	Intent    *AgenticMandateIntent `json:"intent,omitempty"`
	Order     *AgenticSessionOrder  `json:"order,omitempty"`
}
