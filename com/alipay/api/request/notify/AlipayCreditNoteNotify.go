package notify

import "github.com/alipay/global-open-sdk-go/com/alipay/api/model"

// AlipayCreditNoteNotify is the legacy entry. Use AlipayCreditNoteResultNotify for the current payload contract.
type AlipayCreditNoteNotify struct {
	AlipayNotify
	// Legacy property. Current delivery notify_id belongs to the outer envelope, not the payload.
	NotifyId                   string                   `json:"notifyId,omitempty"`
	CreditNoteRequestId        string                   `json:"creditNoteRequestId,omitempty"`
	CreditNoteNotificationType string                   `json:"creditNoteNotificationType,omitempty"`
	CustomerId                 string                   `json:"customerId,omitempty"`
	CreditNote                 *model.CreditNoteInfo    `json:"creditNote,omitempty"`
	Invoice                    *model.NotifyInvoiceInfo `json:"invoice,omitempty"`
}
