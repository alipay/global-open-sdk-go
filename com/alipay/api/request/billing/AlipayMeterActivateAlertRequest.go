package billing

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseBilling "github.com/alipay/global-open-sdk-go/com/alipay/api/response/billing"
)

type AlipayMeterActivateAlertRequest struct {
	AlertId string `json:"alertId,omitempty"`
}

func NewAlipayMeterActivateAlertRequest() (*request.AlipayRequest, *AlipayMeterActivateAlertRequest) {
	alipayMeterActivateAlertRequest := &AlipayMeterActivateAlertRequest{}
	alipayRequest := request.NewAlipayRequest(alipayMeterActivateAlertRequest, "/ams/api/v1/meter/activateAlert", &responseBilling.AlipayMeterActivateAlertResponse{})
	return alipayRequest, alipayMeterActivateAlertRequest
}

func (alipayMeterActivateAlertRequest *AlipayMeterActivateAlertRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayMeterActivateAlertRequest, "/ams/api/v1/meter/activateAlert", &responseBilling.AlipayMeterActivateAlertResponse{})
}
