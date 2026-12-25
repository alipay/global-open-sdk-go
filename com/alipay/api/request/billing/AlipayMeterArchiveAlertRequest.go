package billing

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseBilling "github.com/alipay/global-open-sdk-go/com/alipay/api/response/billing"
)

type AlipayMeterArchiveAlertRequest struct {
	AlertId string `json:"alertId,omitempty"`
}

func NewAlipayMeterArchiveAlertRequest() (*request.AlipayRequest, *AlipayMeterArchiveAlertRequest) {
	alipayMeterArchiveAlertRequest := &AlipayMeterArchiveAlertRequest{}
	alipayRequest := request.NewAlipayRequest(alipayMeterArchiveAlertRequest, "/ams/api/v1/meter/archiveAlert", &responseBilling.AlipayMeterArchiveAlertResponse{})
	return alipayRequest, alipayMeterArchiveAlertRequest
}

func (alipayMeterArchiveAlertRequest *AlipayMeterArchiveAlertRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayMeterArchiveAlertRequest, "/ams/api/v1/meter/archiveAlert", &responseBilling.AlipayMeterArchiveAlertResponse{})
}
