package model

type MeterAdjustmentInvoiceItem struct {
	InvoiceId string `json:"invoiceId,omitempty"`
	MeterId   string `json:"meterId,omitempty"`
}
