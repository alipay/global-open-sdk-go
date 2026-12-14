package agentic

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseAgentic "github.com/alipay/global-open-sdk-go/com/alipay/api/response/agentic"
)

type AlipayBindPaymentMethodRequest struct {
	BindingRequestId       string                          `json:"bindingRequestId,omitempty"`
	UserLoginId            string                          `json:"userLoginId,omitempty"`
	Agent                  *model.AgenticAgentInfo         `json:"agent,omitempty"`
	UserRegion             string                          `json:"userRegion,omitempty"`
	Env                    *model.Env                      `json:"env,omitempty"`
	RedirectUrl            string                          `json:"redirectUrl,omitempty"`
	BindingNotificationUrl string                          `json:"bindingNotificationUrl,omitempty"`
	PaymentMethod          *model.AgenticBindPaymentMethod `json:"paymentMethod,omitempty"`
}

func NewAlipayBindPaymentMethodRequest() (*request.AlipayRequest, *AlipayBindPaymentMethodRequest) {
	alipayBindPaymentMethodRequest := &AlipayBindPaymentMethodRequest{}
	alipayRequest := request.NewAlipayRequest(alipayBindPaymentMethodRequest, "/ams/api/v1/agenticPayment/bindPaymentMethod", &responseAgentic.AlipayBindPaymentMethodResponse{})
	return alipayRequest, alipayBindPaymentMethodRequest
}

func (alipayBindPaymentMethodRequest *AlipayBindPaymentMethodRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipayBindPaymentMethodRequest, "/ams/api/v1/agenticPayment/bindPaymentMethod", &responseAgentic.AlipayBindPaymentMethodResponse{})
}
