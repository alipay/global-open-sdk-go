package model

type NotifyInvoiceInfo struct {
	InvoiceId                   string  `json:"invoiceId,omitempty"`
	InvoiceStatus               string  `json:"invoiceStatus,omitempty"`
	OriginalAmount              *Amount `json:"originalAmount,omitempty"`
	PrePaymentCreditNotesAmount *Amount `json:"prePaymentCreditNotesAmount,omitempty"`
	// Cumulative non-voided POST_PAYMENT credit note amount, including processing and failed refunds until voided; not the successfully refunded amount. Quoted zero when none.
	PostPaymentCreditNotesAmount *Amount `json:"postPaymentCreditNotesAmount,omitempty"`
	AdjustedAmount               *Amount `json:"adjustedAmount,omitempty"`
}
