package responseRisk

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/response"
)

type AlipayRiskAccountDecideResponse struct {
	response.AlipayResponse
	Result             *model.Result              `json:"result,omitempty"`
	Decision           string                     `json:"decision,omitempty"`
	AccountRiskSignals []*model.AccountRiskSignal `json:"accountRiskSignals,omitempty"`
}
