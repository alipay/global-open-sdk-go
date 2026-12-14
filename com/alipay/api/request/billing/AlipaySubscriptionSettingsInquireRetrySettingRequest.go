package billing

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/request"
	responseBilling "github.com/alipay/global-open-sdk-go/com/alipay/api/response/billing"
)

type AlipaySubscriptionSettingsInquireRetrySettingRequest struct {
}

func NewAlipaySubscriptionSettingsInquireRetrySettingRequest() (*request.AlipayRequest, *AlipaySubscriptionSettingsInquireRetrySettingRequest) {
	alipaySubscriptionSettingsInquireRetrySettingRequest := &AlipaySubscriptionSettingsInquireRetrySettingRequest{}
	alipayRequest := request.NewAlipayRequest(alipaySubscriptionSettingsInquireRetrySettingRequest, "/ams/api/v1/billing/subscriptionSettings/inquireRetrySetting", &responseBilling.AlipaySubscriptionSettingsInquireRetrySettingResponse{})
	return alipayRequest, alipaySubscriptionSettingsInquireRetrySettingRequest
}

func (alipaySubscriptionSettingsInquireRetrySettingRequest *AlipaySubscriptionSettingsInquireRetrySettingRequest) NewRequest() *request.AlipayRequest {
	return request.NewAlipayRequest(&alipaySubscriptionSettingsInquireRetrySettingRequest, "/ams/api/v1/billing/subscriptionSettings/inquireRetrySetting", &responseBilling.AlipaySubscriptionSettingsInquireRetrySettingResponse{})
}
