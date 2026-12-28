package risk

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseRisk "github.com/alipay/global-open-sdk-go/com/alipay/api/response/risk"
)

type AlipayRiskSendAccountResultRequest struct {
	EvaluationRequestId string `json:"evaluationRequestId,omitempty"`
	MerchantAction      string `json:"merchantAction,omitempty"`
}

func NewAlipayRiskSendAccountResultRequest() (*request.AlipayRequest, *AlipayRiskSendAccountResultRequest) {
	alipayRiskSendAccountResultRequest := &AlipayRiskSendAccountResultRequest{}
	alipayRequest := request.NewAlipayRequest(alipayRiskSendAccountResultRequest, "/ams/api/v1/risk/accounts/sendAccountResult", &responseRisk.AlipayRiskSendAccountResultResponse{})
	return alipayRequest, alipayRiskSendAccountResultRequest
}

func (alipayRiskSendAccountResultRequest *AlipayRiskSendAccountResultRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayRiskSendAccountResultRequest, "/ams/api/v1/risk/accounts/sendAccountResult", &responseRisk.AlipayRiskSendAccountResultResponse{})
}
