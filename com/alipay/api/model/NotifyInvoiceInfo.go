package model

type NotifyInvoiceInfo struct {
	InvoiceId string `json:"invoiceId,omitempty"`
	// Invoice lifecycle: DRAFT, OPEN, PAID, UNCOLLECTIBLE, or VOID. Typically OPEN for PRE_PAYMENT and PAID for POST_PAYMENT.
	InvoiceStatus               string  `json:"invoiceStatus,omitempty"`
	OriginalAmount              *Amount `json:"originalAmount,omitempty"`
	PrePaymentCreditNotesAmount *Amount `json:"prePaymentCreditNotesAmount,omitempty"`
	// Cumulative non-voided POST_PAYMENT credit-note amount, including processing/failed refunds until voided. Not the successfully refunded total; does not alter invoice total.
	PostPaymentCreditNotesAmount *Amount `json:"postPaymentCreditNotesAmount,omitempty"`
	AdjustedAmount               *Amount `json:"adjustedAmount,omitempty"`
}
