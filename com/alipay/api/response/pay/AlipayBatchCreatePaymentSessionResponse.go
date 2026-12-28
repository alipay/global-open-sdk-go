package responsePay

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/response"
)

type AlipayBatchCreatePaymentSessionResponse struct {
	response.AlipayResponse
	Result                   *model.Result `json:"result,omitempty"`
	PaymentSessionId         string        `json:"paymentSessionId,omitempty"`
	PaymentSessionData       string        `json:"paymentSessionData,omitempty"`
	PaymentSessionExpiryTime string        `json:"paymentSessionExpiryTime,omitempty"`
	NormalUrl                string        `json:"normalUrl,omitempty"`
}
