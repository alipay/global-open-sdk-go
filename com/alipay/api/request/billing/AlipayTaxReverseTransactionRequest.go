package billing

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseBilling "github.com/alipay/global-open-sdk-go/com/alipay/api/response/billing"
)

type AlipayTaxReverseTransactionRequest struct {
	TaxCalculationId string        `json:"taxCalculationId,omitempty"`
	RefundRequestId  string        `json:"refundRequestId,omitempty"`
	RefundReference  string        `json:"refundReference,omitempty"`
	RefundedAmount   *model.Amount `json:"refundedAmount,omitempty"`
	RefundedTime     string        `json:"refundedTime,omitempty"`
	PspName          string        `json:"pspName,omitempty"`
}

func NewAlipayTaxReverseTransactionRequest() (*request.AlipayRequest, *AlipayTaxReverseTransactionRequest) {
	alipayTaxReverseTransactionRequest := &AlipayTaxReverseTransactionRequest{}
	alipayRequest := request.NewAlipayRequest(alipayTaxReverseTransactionRequest, "/ams/api/v1/tax/reverseTransaction", &responseBilling.AlipayTaxReverseTransactionResponse{})
	return alipayRequest, alipayTaxReverseTransactionRequest
}

func (alipayTaxReverseTransactionRequest *AlipayTaxReverseTransactionRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayTaxReverseTransactionRequest, "/ams/api/v1/tax/reverseTransaction", &responseBilling.AlipayTaxReverseTransactionResponse{})
}
