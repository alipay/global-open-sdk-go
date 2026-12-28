package risk

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseRisk "github.com/alipay/global-open-sdk-go/com/alipay/api/response/risk"
)

type AlipayRiskAccountDecideRequest struct {
	EvaluationRequestId string                     `json:"evaluationRequestId,omitempty"`
	EventType           string                     `json:"eventType,omitempty"`
	Customer            *model.AccountRiskCustomer `json:"customer,omitempty"`
	Env                 *model.AccountRiskEnv      `json:"env,omitempty"`
}

func NewAlipayRiskAccountDecideRequest() (*request.AlipayRequest, *AlipayRiskAccountDecideRequest) {
	alipayRiskAccountDecideRequest := &AlipayRiskAccountDecideRequest{}
	alipayRequest := request.NewAlipayRequest(alipayRiskAccountDecideRequest, "/ams/api/v1/risk/accounts/decide", &responseRisk.AlipayRiskAccountDecideResponse{})
	return alipayRequest, alipayRiskAccountDecideRequest
}

func (alipayRiskAccountDecideRequest *AlipayRiskAccountDecideRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayRiskAccountDecideRequest, "/ams/api/v1/risk/accounts/decide", &responseRisk.AlipayRiskAccountDecideResponse{})
}
