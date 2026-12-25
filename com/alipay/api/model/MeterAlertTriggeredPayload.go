package model

type MeterAlertTriggeredPayload struct {
	// CustomerId identifies the customer whose usage triggered the alert.
	CustomerId string `json:"customerId,omitempty"`
	// MeterId identifies the meter tracking usage.
	MeterId string `json:"meterId,omitempty"`
	// Value is the metered usage reported with the alert.
	Value string `json:"value,omitempty"`
}
