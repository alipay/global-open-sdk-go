package model

type MeterAlert struct {
	AlertId         string `json:"alertId,omitempty"`
	AlertName       string `json:"alertName,omitempty"`
	AlertType       string `json:"alertType,omitempty"`
	Recurrence      string `json:"recurrence,omitempty"`
	Status          string `json:"status,omitempty"`
	MeterId         string `json:"meterId,omitempty"`
	MeterName       string `json:"meterName,omitempty"`
	Threshold       int64  `json:"threshold,omitempty"`
	CustomerScope   string `json:"customerScope,omitempty"`
	CustomerId      string `json:"customerId,omitempty"`
	CustomerName    string `json:"customerName,omitempty"`
	LastTriggerTime string `json:"lastTriggerTime,omitempty"`
	CreateTime      string `json:"createTime,omitempty"`
	UpdateTime      string `json:"updateTime,omitempty"`
}
