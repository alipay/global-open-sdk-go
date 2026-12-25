package model

type MeterAlertTriggered struct {
	// TriggerEventId identifies this alert occurrence.
	TriggerEventId string `json:"triggerEventId,omitempty"`
	// AlertId identifies the meter alert.
	AlertId string `json:"alertId,omitempty"`
	// Title is the title of the meter alert.
	Title string `json:"title,omitempty"`
	// Threshold is the configured meter alert threshold.
	Threshold int64 `json:"threshold,omitempty"`
	// TriggerTime is the ISO 8601 time when the alert triggered.
	TriggerTime string `json:"triggerTime,omitempty"`
	// Payload contains the customer and usage details for this occurrence.
	Payload *MeterAlertTriggeredPayload `json:"payload,omitempty"`
}
