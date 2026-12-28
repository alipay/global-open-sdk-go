package model

type AccountRiskEnv struct {
	TerminalType  string `json:"terminalType,omitempty"`
	DeviceTokenId string `json:"deviceTokenId,omitempty"`
	ClientIp      string `json:"clientIp,omitempty"`
}
