package model

type AccountRiskSignal struct {
	RiskType  string `json:"riskType,omitempty"`
	RiskScore int32  `json:"riskScore,omitempty"`
	RiskLevel string `json:"riskLevel,omitempty"`
}
