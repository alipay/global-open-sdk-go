package model

// CreditNoteNotificationInfo is the credit note projection for current lifecycle notifications.
type CreditNoteNotificationInfo struct {
	// Antom credit note identifier.
	CreditNoteId string `json:"creditNoteId,omitempty"`

	// Credit note type: PRE_PAYMENT against an OPEN invoice, or POST_PAYMENT against a PAID invoice.
	Type string `json:"type,omitempty"`

	// Credit note state: ISSUED, PROCESSING, REFUNDED, REFUND_FAILED, or VOIDED.
	Status string `json:"status,omitempty"`

	// Total credit amount in minor currency units.
	TotalAmount *Amount `json:"totalAmount,omitempty"`

	// Saved planned original-method refund for refund-bearing POST_PAYMENT; absent/null for note-only POST_PAYMENT and PRE_PAYMENT. This amount does not prove completion.
	RefundAmount *Amount `json:"refundAmount,omitempty"`

	// Saved refund progress: REFUND_INITIATED, REFUND_SUCCEEDED, or REFUND_FAILED. Absent/null before progress or for note-only notes; PRE_PAYMENT uses NOT_APPLICABLE where represented.
	RefundStatus string `json:"refundStatus,omitempty"`

	// Saved payment-system refund reference when obtained; absent/null beforehand, for note-only POST_PAYMENT and PRE_PAYMENT. A reference alone does not prove success.
	RefundId string `json:"refundId,omitempty"`

	// Original-method refund routing REFUND. Present when provided at creation; otherwise absent/null.
	RefundDestination string `json:"refundDestination,omitempty"`

	// Structured reason: DUPLICATE, FRAUDULENT, ORDER_CHANGE, PRODUCT_UNSATISFACTORY, PRICE_ADJUSTMENT, or OTHER.
	Reason string `json:"reason,omitempty"`

	// Merchant-authored free-text reason; may contain merchant-controlled PII.
	ReasonDescription string `json:"reasonDescription,omitempty"`

	// Merchant-authored customer-visible credit note PDF note; may contain merchant-controlled PII.
	Memo string `json:"memo,omitempty"`

	// Effective date as ISO 8601 UTC midnight text.
	EffectiveDate string `json:"effectiveDate,omitempty"`

	// ISO 8601 timestamp when the credit note was issued.
	IssuedAt string `json:"issuedAt,omitempty"`

	// ISO 8601 timestamp when refund was confirmed, present when status is REFUNDED.
	RefundedAt string `json:"refundedAt,omitempty"`

	// ISO 8601 timestamp when voided, present when status is VOIDED.
	VoidedAt string `json:"voidedAt,omitempty"`

	// ISO 8601 creation timestamp shared by all events for a credit note. Order lifecycle events using outer notify_time.
	CreatedAt string `json:"createdAt,omitempty"`

	// Credit note line items; [] when none, maximum 100.
	Items []*CreditNoteNotificationItem `json:"items,omitempty"`
}
