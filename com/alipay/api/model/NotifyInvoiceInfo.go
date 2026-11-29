package model

type NotifyInvoiceInfo struct {
	InvoiceId                   string  `json:"invoiceId,omitempty"`
	InvoiceStatus               string  `json:"invoiceStatus,omitempty"`
	OriginalAmount              *Amount `json:"originalAmount,omitempty"`
	PrePaymentCreditNotesAmount *Amount `json:"prePaymentCreditNotesAmount,omitempty"`
	// Cumulative non-voided POST_PAYMENT amount, including processing and failed refunds until voided. It is not the successfully refunded amount; quoted zero when none.
	PostPaymentCreditNotesAmount *Amount `json:"postPaymentCreditNotesAmount,omitempty"`
	AdjustedAmount               *Amount `json:"adjustedAmount,omitempty"`
}
