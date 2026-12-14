package model

type AgenticBindCard struct {
	CardNo      string `json:"cardNo,omitempty"`
	Cvv         string `json:"cvv,omitempty"`
	ExpiryMonth string `json:"expiryMonth,omitempty"`
	ExpiryYear  string `json:"expiryYear,omitempty"`
	CardBrand   string `json:"cardBrand,omitempty"`
}
