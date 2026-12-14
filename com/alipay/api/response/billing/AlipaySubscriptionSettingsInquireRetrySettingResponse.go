package responseBilling

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/response"
)

type AlipaySubscriptionSettingsInquireRetrySettingResponse struct {
	response.AlipayResponse
	Result     *model.Result                  `json:"result,omitempty"`
	Settings   *model.SubscriptionRetryConfig `json:"settings,omitempty"`
	UpdateTime string                         `json:"updateTime,omitempty"`
}
