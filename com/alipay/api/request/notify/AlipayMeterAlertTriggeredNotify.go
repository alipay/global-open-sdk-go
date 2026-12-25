package notify

import "github.com/alipay/global-open-sdk-go/com/alipay/api/model"

type AlipayMeterAlertTriggeredNotify struct {
	AlipayNotify
	// AlertTriggered describes the meter alert that triggered this notification.
	AlertTriggered *model.MeterAlertTriggered `json:"alertTriggered,omitempty"`
}
