package notify

import "github.com/alipay/global-open-sdk-go/com/alipay/api/model"

// AlipayCreditNoteResultNotify is the CREDIT_NOTE_RESULT payload. Delivery notify_id belongs to the outer envelope.
type AlipayCreditNoteResultNotify struct {
	AlipayNotify

	// Merchant credit note creation request ID shared by all events for a credit note. Deduplicate deliveries using outer notify_id.
	CreditNoteRequestId string `json:"creditNoteRequestId,omitempty"`

	// Lifecycle event: CREATED, VOIDED, REFUND_SUCCEEDED, or REFUND_FAILED.
	CreditNoteNotificationType string `json:"creditNoteNotificationType,omitempty"`

	// Customer ID associated with the credit note.
	CustomerId string `json:"customerId,omitempty"`

	// Credit note notification projection. Detail-only merchant metadata is not included.
	CreditNote *model.CreditNoteNotificationInfo `json:"creditNote,omitempty"`

	// Associated invoice context and cumulative credit note amounts, captured at the event time.
	Invoice *model.NotifyInvoiceInfo `json:"invoice,omitempty"`
}
