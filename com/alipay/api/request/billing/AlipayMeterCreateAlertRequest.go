package billing

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseBilling "github.com/alipay/global-open-sdk-go/com/alipay/api/response/billing"
)

type AlipayMeterCreateAlertRequest struct {
	AlertRequestId string `json:"alertRequestId,omitempty"`
	AlertName      string `json:"alertName,omitempty"`
	MeterId        string `json:"meterId,omitempty"`
	Threshold      int64  `json:"threshold,omitempty"`
	Recurrence     string `json:"recurrence,omitempty"`
	CustomerScope  string `json:"customerScope,omitempty"`
	CustomerId     string `json:"customerId,omitempty"`
}

func NewAlipayMeterCreateAlertRequest() (*request.AlipayRequest, *AlipayMeterCreateAlertRequest) {
	alipayMeterCreateAlertRequest := &AlipayMeterCreateAlertRequest{}
	alipayRequest := request.NewAlipayRequest(alipayMeterCreateAlertRequest, "/ams/api/v1/meter/createAlert", &responseBilling.AlipayMeterCreateAlertResponse{})
	return alipayRequest, alipayMeterCreateAlertRequest
}

func (alipayMeterCreateAlertRequest *AlipayMeterCreateAlertRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayMeterCreateAlertRequest, "/ams/api/v1/meter/createAlert", &responseBilling.AlipayMeterCreateAlertResponse{})
}
