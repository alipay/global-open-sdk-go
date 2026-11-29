package model

// CreditNoteNotificationItem is a credit note line item for current lifecycle notifications.
type CreditNoteNotificationItem struct {
	// Credit note item business identifier.
	CreditNoteItemId string `json:"creditNoteItemId,omitempty"`

	// Line item type: INVOICE_LINE_ITEM or CUSTOM_LINE_ITEM.
	Type string `json:"type,omitempty"`

	// Referenced invoice item ID, present only for INVOICE_LINE_ITEM.
	InvoiceItemId string `json:"invoiceItemId,omitempty"`

	// Line item description; required for CUSTOM_LINE_ITEM.
	Description string `json:"description,omitempty"`

	// Quantity credited, from 1 to 999; present only in quantity mode.
	Quantity *int `json:"quantity,omitempty"`

	// Money flow: C credits the customer; D debits the customer. Always populated; service defaults to C at creation. D itemAmount is subtracted from the credit total.
	Direction string `json:"direction,omitempty"`

	// Unit amount in quantity mode: system-resolved for INVOICE_LINE_ITEM, merchant-supplied for CUSTOM_LINE_ITEM.
	UnitAmount *Amount `json:"unitAmount,omitempty"`

	// Line item amount; quantity mode derives unitAmount times quantity. D items subtract this magnitude from the credit total.
	ItemAmount *Amount `json:"itemAmount,omitempty"`
}
