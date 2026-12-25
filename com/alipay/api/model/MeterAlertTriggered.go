package model

type MeterAlertTriggered struct {
	// TriggerEventId identifies the trigger event.
	TriggerEventId string `json:"triggerEventId,omitempty"`
	// AlertId identifies the meter alert.
	AlertId string `json:"alertId,omitempty"`
	// Title is the title of the meter alert.
	Title string `json:"title,omitempty"`
	// Threshold is the configured meter alert threshold.
	Threshold *int64 `json:"threshold,omitempty"`
	// TriggerTime is the ISO 8601 timestamp of the trigger event.
	TriggerTime string `json:"triggerTime,omitempty"`
	// Payload contains meter data for the trigger event.
	Payload *MeterAlertTriggeredPayload `json:"payload,omitempty"`
}
