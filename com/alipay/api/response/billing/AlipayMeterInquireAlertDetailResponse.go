package responseBilling

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/response"
)

type AlipayMeterInquireAlertDetailResponse struct {
	response.AlipayResponse
	Result *model.Result     `json:"result,omitempty"`
	Alert  *model.MeterAlert `json:"alert,omitempty"`
}
