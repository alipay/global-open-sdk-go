package responseBilling

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/response"
)

type AlipayMeterInquireAlertListResponse struct {
	response.AlipayResponse
	Result    *model.Result              `json:"result,omitempty"`
	Alerts    []*model.MeterAlert        `json:"alerts,omitempty"`
	Paginator *model.MeterAlertPaginator `json:"paginator,omitempty"`
}
