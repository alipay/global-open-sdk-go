package billing

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseBilling "github.com/alipay/global-open-sdk-go/com/alipay/api/response/billing"
)

type AlipaySubscriptionSettingsUpdateRetrySettingRequest struct {
	Settings *model.SubscriptionRetryConfig `json:"settings,omitempty"`
}

func NewAlipaySubscriptionSettingsUpdateRetrySettingRequest() (*request.AlipayRequest, *AlipaySubscriptionSettingsUpdateRetrySettingRequest) {
	alipaySubscriptionSettingsUpdateRetrySettingRequest := &AlipaySubscriptionSettingsUpdateRetrySettingRequest{}
	alipayRequest := request.NewAlipayRequest(alipaySubscriptionSettingsUpdateRetrySettingRequest, "/ams/api/v1/billing/subscriptionSettings/updateRetrySetting", &responseBilling.AlipaySubscriptionSettingsUpdateRetrySettingResponse{})
	return alipayRequest, alipaySubscriptionSettingsUpdateRetrySettingRequest
}

func (alipaySubscriptionSettingsUpdateRetrySettingRequest *AlipaySubscriptionSettingsUpdateRetrySettingRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipaySubscriptionSettingsUpdateRetrySettingRequest, "/ams/api/v1/billing/subscriptionSettings/updateRetrySetting", &responseBilling.AlipaySubscriptionSettingsUpdateRetrySettingResponse{})
}
