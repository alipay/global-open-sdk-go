package responseBilling

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/response"
)

type AlipayMeterEventSummaryInquireListResponse struct {
	response.AlipayResponse
	Result              *model.Result              `json:"result,omitempty"`
	HasMore             bool                       `json:"hasMore,omitempty"`
	MeterEventSummaries []*model.MeterEventSummary `json:"meterEventSummaries,omitempty"`
}
