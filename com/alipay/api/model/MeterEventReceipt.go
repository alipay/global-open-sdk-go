package model

type MeterEventReceipt struct {
	MeterId        string `json:"meterId,omitempty"`
	EventName      string `json:"eventName,omitempty"`
	CustomerId     string `json:"customerId,omitempty"`
	IdempotencyKey string `json:"idempotencyKey,omitempty"`
	EventTimestamp int64  `json:"eventTimestamp,omitempty"`
}
