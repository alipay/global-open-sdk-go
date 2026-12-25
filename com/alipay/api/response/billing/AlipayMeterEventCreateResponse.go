package responseBilling

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/response"
)

type AlipayMeterEventCreateResponse struct {
	response.AlipayResponse
	Result     *model.Result            `json:"result,omitempty"`
	MeterEvent *model.MeterEventReceipt `json:"meterEvent,omitempty"`
	RetryAfter int64                    `json:"retryAfter,omitempty"`
}
