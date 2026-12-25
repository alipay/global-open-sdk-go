package billing

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseBilling "github.com/alipay/global-open-sdk-go/com/alipay/api/response/billing"
)

type AlipayMeterDeactivateAlertRequest struct {
	AlertId string `json:"alertId,omitempty"`
}

func NewAlipayMeterDeactivateAlertRequest() (*request.AlipayRequest, *AlipayMeterDeactivateAlertRequest) {
	alipayMeterDeactivateAlertRequest := &AlipayMeterDeactivateAlertRequest{}
	alipayRequest := request.NewAlipayRequest(alipayMeterDeactivateAlertRequest, "/ams/api/v1/meter/deactivateAlert", &responseBilling.AlipayMeterDeactivateAlertResponse{})
	return alipayRequest, alipayMeterDeactivateAlertRequest
}

func (alipayMeterDeactivateAlertRequest *AlipayMeterDeactivateAlertRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayMeterDeactivateAlertRequest, "/ams/api/v1/meter/deactivateAlert", &responseBilling.AlipayMeterDeactivateAlertResponse{})
}
