package model

type MeterEventSummary struct {
	SummaryId       string `json:"summaryId,omitempty"`
	MeterId         string `json:"meterId,omitempty"`
	AggregatedValue string `json:"aggregatedValue,omitempty"`
	StartDateTime   string `json:"startDateTime,omitempty"`
	EndDateTime     string `json:"endDateTime,omitempty"`
}
