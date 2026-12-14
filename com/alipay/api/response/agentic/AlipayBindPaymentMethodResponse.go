package responseAgentic

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/response"
)

type AlipayBindPaymentMethodResponse struct {
	response.AlipayResponse
	Result                   *model.Result `json:"result,omitempty"`
	NormalUrl                string        `json:"normalUrl,omitempty"`
	BindingSessionData       string        `json:"bindingSessionData,omitempty"`
	BindingSessionExpiryTime string        `json:"bindingSessionExpiryTime,omitempty"`
}
