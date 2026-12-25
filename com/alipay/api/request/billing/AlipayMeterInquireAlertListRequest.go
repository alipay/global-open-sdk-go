package billing

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseBilling "github.com/alipay/global-open-sdk-go/com/alipay/api/response/billing"
)

type AlipayMeterInquireAlertListRequest struct {
	CurrentPage            int32  `json:"currentPage,omitempty"`
	PageSize               int32  `json:"pageSize,omitempty"`
	MeterId                string `json:"meterId,omitempty"`
	Status                 string `json:"status,omitempty"`
	AlertType              string `json:"alertType,omitempty"`
	LastTriggeredStartTime string `json:"lastTriggeredStartTime,omitempty"`
	LastTriggeredEndTime   string `json:"lastTriggeredEndTime,omitempty"`
}

func NewAlipayMeterInquireAlertListRequest() (*request.AlipayRequest, *AlipayMeterInquireAlertListRequest) {
	alipayMeterInquireAlertListRequest := &AlipayMeterInquireAlertListRequest{}
	alipayRequest := request.NewAlipayRequest(alipayMeterInquireAlertListRequest, "/ams/api/v1/meter/inquireAlertList", &responseBilling.AlipayMeterInquireAlertListResponse{})
	return alipayRequest, alipayMeterInquireAlertListRequest
}

func (alipayMeterInquireAlertListRequest *AlipayMeterInquireAlertListRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayMeterInquireAlertListRequest, "/ams/api/v1/meter/inquireAlertList", &responseBilling.AlipayMeterInquireAlertListResponse{})
}
