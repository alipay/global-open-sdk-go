package model

type ErrorEvent struct {
	ErrorCode      string `json:"errorCode,omitempty"`
	IdempotencyKey string `json:"idempotencyKey,omitempty"`
	// The optional original event time in ISO 8601 UTC format with second precision,
	// for example 2026-12-30T06:00:00Z. Omitted if the time is missing or cannot be parsed.
	EventTimestamp string        `json:"eventTimestamp,omitempty"`
	Payload        *EventPayload `json:"payload,omitempty"`
}
