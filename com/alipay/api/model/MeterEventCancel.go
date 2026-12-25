package model

type MeterEventCancel struct {
	IdempotencyKey string `json:"idempotencyKey,omitempty"`
}
