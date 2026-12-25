package responseBilling

import (
	"github.com/alipay/global-open-sdk-go/com/alipay/api/model"
	"github.com/alipay/global-open-sdk-go/com/alipay/api/response"
)

type AlipayMeterCreateAlertResponse struct {
	response.AlipayResponse
	Result  *model.Result     `json:"result,omitempty"`
	AlertId string            `json:"alertId,omitempty"`
	Alert   *model.MeterAlert `json:"alert,omitempty"`
}
