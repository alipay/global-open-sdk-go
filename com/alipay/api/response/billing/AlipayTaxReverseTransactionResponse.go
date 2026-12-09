package responseBilling

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/response"
)

type AlipayTaxReverseTransactionResponse struct {
	response.AlipayResponse
	Result               *model.Result `json:"result,omitempty"`
	TaxCalculationId     string        `json:"taxCalculationId,omitempty"`
	RefundRequestId      string        `json:"refundRequestId,omitempty"`
	RefundConfirmationId string        `json:"refundConfirmationId,omitempty"`
	RefundedAmount       *model.Amount `json:"refundedAmount,omitempty"`
	RefundedTaxAmount    *model.Amount `json:"refundedTaxAmount,omitempty"`
	ConfirmedTime        string        `json:"confirmedTime,omitempty"`
}
