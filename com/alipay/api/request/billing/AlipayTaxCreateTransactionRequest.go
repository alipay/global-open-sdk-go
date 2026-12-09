package billing

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseBilling "github.com/alipay/global-open-sdk-go/com/alipay/api/response/billing"
)

type AlipayTaxCreateTransactionRequest struct {
	TaxCalculationId string        `json:"taxCalculationId,omitempty"`
	PaymentReference string        `json:"paymentReference,omitempty"`
	PaidAmount       *model.Amount `json:"paidAmount,omitempty"`
	PaidTime         string        `json:"paidTime,omitempty"`
	PspName          string        `json:"pspName,omitempty"`
}

func NewAlipayTaxCreateTransactionRequest() (*request.AlipayRequest, *AlipayTaxCreateTransactionRequest) {
	alipayTaxCreateTransactionRequest := &AlipayTaxCreateTransactionRequest{}
	alipayRequest := request.NewAlipayRequest(alipayTaxCreateTransactionRequest, "/ams/api/v1/tax/createTransaction", &responseBilling.AlipayTaxCreateTransactionResponse{})
	return alipayRequest, alipayTaxCreateTransactionRequest
}

func (alipayTaxCreateTransactionRequest *AlipayTaxCreateTransactionRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayTaxCreateTransactionRequest, "/ams/api/v1/tax/createTransaction", &responseBilling.AlipayTaxCreateTransactionResponse{})
}
