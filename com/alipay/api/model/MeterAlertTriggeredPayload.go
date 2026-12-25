package model

type MeterAlertTriggeredPayload struct {
	// CustomerId identifies the customer associated with the alert.
	CustomerId string `json:"customerId,omitempty"`
	// MeterId identifies the meter associated with the alert.
	MeterId string `json:"meterId,omitempty"`
	// Value is the meter value reported for the trigger event.
	Value string `json:"value,omitempty"`
}
