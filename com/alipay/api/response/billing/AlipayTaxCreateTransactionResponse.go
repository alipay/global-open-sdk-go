package responseBilling

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/response"
)

type AlipayTaxCreateTransactionResponse struct {
	response.AlipayResponse
	Result           *model.Result `json:"result,omitempty"`
	TaxCalculationId string        `json:"taxCalculationId,omitempty"`
	CollectionId     string        `json:"collectionId,omitempty"`
	ConfirmedTime    string        `json:"confirmedTime,omitempty"`
}
