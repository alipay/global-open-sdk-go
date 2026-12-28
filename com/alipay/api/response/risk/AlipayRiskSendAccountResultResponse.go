package responseRisk

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/response"
)

type AlipayRiskSendAccountResultResponse struct {
	response.AlipayResponse
	Result *model.Result `json:"result,omitempty"`
}
