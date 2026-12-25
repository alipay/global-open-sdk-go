package billing

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseBilling "github.com/alipay/global-open-sdk-go/com/alipay/api/response/billing"
)

type AlipayMeterEventCreateRequest struct {
	EventName      string            `json:"eventName,omitempty"`
	UsageScenario  string            `json:"usageScenario,omitempty"`
	IdempotencyKey string            `json:"idempotencyKey,omitempty"`
	EventTimestamp int64             `json:"eventTimestamp,omitempty"`
	Payload        map[string]string `json:"payload,omitempty"`
}

func NewAlipayMeterEventCreateRequest() (*request.AlipayRequest, *AlipayMeterEventCreateRequest) {
	alipayMeterEventCreateRequest := &AlipayMeterEventCreateRequest{}
	alipayRequest := request.NewAlipayRequest(alipayMeterEventCreateRequest, "/ams/api/v1/meter/event/create", &responseBilling.AlipayMeterEventCreateResponse{})
	return alipayRequest, alipayMeterEventCreateRequest
}

func (alipayMeterEventCreateRequest *AlipayMeterEventCreateRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayMeterEventCreateRequest, "/ams/api/v1/meter/event/create", &responseBilling.AlipayMeterEventCreateResponse{})
}
