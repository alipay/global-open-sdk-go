package model

type CreditNoteInfo struct {
	CreditNoteId string  `json:"creditNoteId,omitempty"`
	Type         string  `json:"type,omitempty"`
	Status       string  `json:"status,omitempty"`
	TotalAmount  *Amount `json:"totalAmount,omitempty"`
	// Saved planned original-method refund for refund-bearing POST_PAYMENT. Absent/null for note-only POST_PAYMENT and PRE_PAYMENT; does not prove completion.
	RefundAmount *Amount `json:"refundAmount,omitempty"`
	// Saved refund progress: REFUND_INITIATED, REFUND_SUCCEEDED, or REFUND_FAILED. Absent/null before progress or for note-only notes; PRE_PAYMENT uses NOT_APPLICABLE where represented.
	RefundStatus string `json:"refundStatus,omitempty"`
	// Saved payment-system refund reference when obtained. Absent/null beforehand, for note-only POST_PAYMENT and PRE_PAYMENT; does not prove success.
	RefundId string `json:"refundId,omitempty"`
	// Original-method refund routing REFUND. Present when supplied at creation; otherwise absent/null.
	RefundDestination string `json:"refundDestination,omitempty"`
	// Structured reason: DUPLICATE, FRAUDULENT, ORDER_CHANGE, PRODUCT_UNSATISFACTORY, PRICE_ADJUSTMENT, or OTHER.
	Reason            string      `json:"reason,omitempty"`
	ReasonDescription string      `json:"reasonDescription,omitempty"`
	Memo              string      `json:"memo,omitempty"`
	EffectiveDate     string      `json:"effectiveDate,omitempty"`
	IssuedAt          string      `json:"issuedAt,omitempty"`
	RefundedAt        string      `json:"refundedAt,omitempty"`
	VoidedAt          string      `json:"voidedAt,omitempty"`
	CreatedAt         string      `json:"createdAt,omitempty"`
	Items             []*LineItem `json:"items,omitempty"`
}
