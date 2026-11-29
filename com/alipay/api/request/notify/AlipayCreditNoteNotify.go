package notify

import "github.com/alipay/global-open-sdk-go/com/alipay/api/model"

type AlipayCreditNoteNotify struct {
	AlipayNotify
	// Legacy payload notification ID. Current delivery deduplication uses notify_id in the outer envelope.
	NotifyId string `json:"notifyId,omitempty"`
	// Merchant credit note creation request ID shared by all lifecycle events. Used for correlation; deduplicate deliveries with outer notify_id.
	CreditNoteRequestId        string                   `json:"creditNoteRequestId,omitempty"`
	CreditNoteNotificationType string                   `json:"creditNoteNotificationType,omitempty"`
	CustomerId                 string                   `json:"customerId,omitempty"`
	CreditNote                 *model.CreditNoteInfo    `json:"creditNote,omitempty"`
	Invoice                    *model.NotifyInvoiceInfo `json:"invoice,omitempty"`
}
