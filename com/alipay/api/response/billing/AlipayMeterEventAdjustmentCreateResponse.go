package responseBilling

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/response"
)

type AlipayMeterEventAdjustmentCreateResponse struct {
	response.AlipayResponse
	Result       *model.Result                       `json:"result,omitempty"`
	AdjustmentId string                              `json:"adjustmentId,omitempty"`
	EventName    string                              `json:"eventName,omitempty"`
	CustomerId   string                              `json:"customerId,omitempty"`
	Type         string                              `json:"type,omitempty"`
	Cancel       *model.MeterEventCancel             `json:"cancel,omitempty"`
	Status       string                              `json:"status,omitempty"`
	CreatedTime  string                              `json:"createdTime,omitempty"`
	InvoiceIds   []string                            `json:"invoiceIds,omitempty"`
	InvoiceItems []*model.MeterAdjustmentInvoiceItem `json:"invoiceItems,omitempty"`
}
