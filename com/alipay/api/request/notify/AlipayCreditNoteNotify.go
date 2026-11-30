package notify

import "github.com/alipay/global-open-sdk-go/com/alipay/api/model"

type AlipayCreditNoteNotify struct {
	AlipayNotify
	// Legacy payload notification ID. Delivery deduplication uses outer envelope notify_id.
	NotifyId string `json:"notifyId,omitempty"`
	// Merchant-assigned creation request ID shared across lifecycle events. Use it for correlation, not delivery deduplication.
	CreditNoteRequestId        string                   `json:"creditNoteRequestId,omitempty"`
	CreditNoteNotificationType string                   `json:"creditNoteNotificationType,omitempty"`
	CustomerId                 string                   `json:"customerId,omitempty"`
	CreditNote                 *model.CreditNoteInfo    `json:"creditNote,omitempty"`
	Invoice                    *model.NotifyInvoiceInfo `json:"invoice,omitempty"`
}
