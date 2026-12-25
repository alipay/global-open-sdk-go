package billing

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseBilling "github.com/alipay/global-open-sdk-go/com/alipay/api/response/billing"
)

type AlipayMeterEventSummaryInquireListRequest struct {
	MeterId             string `json:"meterId,omitempty"`
	CustomerId          string `json:"customerId,omitempty"`
	StartDateTime       string `json:"startDateTime,omitempty"`
	EndDateTime         string `json:"endDateTime,omitempty"`
	ValueGroupingWindow string `json:"valueGroupingWindow,omitempty"`
	Limit               int32  `json:"limit,omitempty"`
	StartingAfter       string `json:"startingAfter,omitempty"`
	EndingBefore        string `json:"endingBefore,omitempty"`
}

func NewAlipayMeterEventSummaryInquireListRequest() (*request.AlipayRequest, *AlipayMeterEventSummaryInquireListRequest) {
	alipayMeterEventSummaryInquireListRequest := &AlipayMeterEventSummaryInquireListRequest{}
	alipayRequest := request.NewAlipayRequest(alipayMeterEventSummaryInquireListRequest, "/ams/api/v1/meter/eventSummary/inquireList", &responseBilling.AlipayMeterEventSummaryInquireListResponse{})
	return alipayRequest, alipayMeterEventSummaryInquireListRequest
}

func (alipayMeterEventSummaryInquireListRequest *AlipayMeterEventSummaryInquireListRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayMeterEventSummaryInquireListRequest, "/ams/api/v1/meter/eventSummary/inquireList", &responseBilling.AlipayMeterEventSummaryInquireListResponse{})
}
