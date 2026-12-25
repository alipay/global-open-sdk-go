package billing

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseBilling "github.com/alipay/global-open-sdk-go/com/alipay/api/response/billing"
)

type AlipayMeterEventAdjustmentCreateRequest struct {
	RequestId  string                  `json:"requestId,omitempty"`
	EventName  string                  `json:"eventName,omitempty"`
	CustomerId string                  `json:"customerId,omitempty"`
	Type       string                  `json:"type,omitempty"`
	Cancel     *model.MeterEventCancel `json:"cancel,omitempty"`
}

func NewAlipayMeterEventAdjustmentCreateRequest() (*request.AlipayRequest, *AlipayMeterEventAdjustmentCreateRequest) {
	alipayMeterEventAdjustmentCreateRequest := &AlipayMeterEventAdjustmentCreateRequest{}
	alipayRequest := request.NewAlipayRequest(alipayMeterEventAdjustmentCreateRequest, "/ams/api/v1/meter/eventAdjustment/create", &responseBilling.AlipayMeterEventAdjustmentCreateResponse{})
	return alipayRequest, alipayMeterEventAdjustmentCreateRequest
}

func (alipayMeterEventAdjustmentCreateRequest *AlipayMeterEventAdjustmentCreateRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayMeterEventAdjustmentCreateRequest, "/ams/api/v1/meter/eventAdjustment/create", &responseBilling.AlipayMeterEventAdjustmentCreateResponse{})
}
