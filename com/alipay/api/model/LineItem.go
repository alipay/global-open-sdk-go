package model

type LineItem struct {
	CreditNoteItemId string `json:"creditNoteItemId,omitempty"`
	Type             string `json:"type,omitempty"`
	InvoiceItemId    string `json:"invoiceItemId,omitempty"`
	Description      string `json:"description,omitempty"`
	// Quantity credited, from 1 to 999. Present only in quantity mode.
	Quantity   int               `json:"quantity,omitempty"`
	UnitAmount *Amount           `json:"unitAmount,omitempty"`
	ItemAmount *Amount           `json:"itemAmount,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	// Money flow: C credits the customer; D debits the customer and subtracts itemAmount from the total.
	Direction string `json:"direction,omitempty"`
}
