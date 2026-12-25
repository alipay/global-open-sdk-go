package billing

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseBilling "github.com/alipay/global-open-sdk-go/com/alipay/api/response/billing"
)

type AlipayMeterInquireAlertDetailRequest struct {
	AlertId string `json:"alertId,omitempty"`
}

func NewAlipayMeterInquireAlertDetailRequest() (*request.AlipayRequest, *AlipayMeterInquireAlertDetailRequest) {
	alipayMeterInquireAlertDetailRequest := &AlipayMeterInquireAlertDetailRequest{}
	alipayRequest := request.NewAlipayRequest(alipayMeterInquireAlertDetailRequest, "/ams/api/v1/meter/inquireAlertDetail", &responseBilling.AlipayMeterInquireAlertDetailResponse{})
	return alipayRequest, alipayMeterInquireAlertDetailRequest
}

func (alipayMeterInquireAlertDetailRequest *AlipayMeterInquireAlertDetailRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayMeterInquireAlertDetailRequest, "/ams/api/v1/meter/inquireAlertDetail", &responseBilling.AlipayMeterInquireAlertDetailResponse{})
}
