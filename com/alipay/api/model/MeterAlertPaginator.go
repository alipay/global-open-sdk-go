package model

type MeterAlertPaginator struct {
	TotalItems  int64 `json:"totalItems,omitempty"`
	CurrentPage int32 `json:"currentPage,omitempty"`
	PageSize    int32 `json:"pageSize,omitempty"`
}
