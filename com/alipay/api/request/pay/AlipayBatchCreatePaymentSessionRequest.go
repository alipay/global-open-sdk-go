package pay

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responsePay "github.com/alipay/global-open-sdk-go/com/alipay/api/response/pay"
)

type AlipayBatchCreatePaymentSessionRequest struct {
	BatchPaymentRequestId string                     `json:"batchPaymentRequestId,omitempty"`
	ProductCode           string                     `json:"productCode,omitempty"`
	PaymentMethod         *model.PaymentMethod       `json:"paymentMethod,omitempty"`
	PaymentAmount         *model.Amount              `json:"paymentAmount,omitempty"`
	MerchantAccountId     string                     `json:"merchantAccountId,omitempty"`
	Env                   *model.Env                 `json:"env,omitempty"`
	PaymentRedirectUrl    string                     `json:"paymentRedirectUrl,omitempty"`
	PaymentNotifyUrl      string                     `json:"paymentNotifyUrl,omitempty"`
	OrderList             []*model.BatchPaymentOrder `json:"orderList,omitempty"`
}

func NewAlipayBatchCreatePaymentSessionRequest() (*request.AlipayRequest, *AlipayBatchCreatePaymentSessionRequest) {
	alipayBatchCreatePaymentSessionRequest := &AlipayBatchCreatePaymentSessionRequest{}
	alipayRequest := request.NewAlipayRequest(alipayBatchCreatePaymentSessionRequest, "/ams/api/v1/payments/batchCreatePaymentSession", &responsePay.AlipayBatchCreatePaymentSessionResponse{})
	return alipayRequest, alipayBatchCreatePaymentSessionRequest
}

func (alipayBatchCreatePaymentSessionRequest *AlipayBatchCreatePaymentSessionRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayBatchCreatePaymentSessionRequest, "/ams/api/v1/payments/batchCreatePaymentSession", &responsePay.AlipayBatchCreatePaymentSessionResponse{})
}
