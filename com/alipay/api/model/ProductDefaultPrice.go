package model

type ProductDefaultPrice struct {
	PriceId          string                 `json:"priceId,omitempty"`
	ProductId        string                 `json:"productId,omitempty"`
	Name             string                 `json:"name,omitempty"`
	PricingModel     string                 `json:"pricingModel,omitempty"`
	UsageType        string                 `json:"usageType,omitempty"`
	DefaultPrice     bool                   `json:"defaultPrice,omitempty"`
	UnitLabel        string                 `json:"unitLabel,omitempty"`
	MeterId          string                 `json:"meterId,omitempty"`
	UnitAmount       *Amount                `json:"unitAmount,omitempty"`
	Recurring        *RecurringSettings     `json:"recurring,omitempty"`
	Active           bool                   `json:"active,omitempty"`
	IncludedQuantity int64                  `json:"includedQuantity,omitempty"`
	TiersMode        string                 `json:"tiersMode,omitempty"`
	Tiers            []*Tier                `json:"tiers,omitempty"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt        string                 `json:"createdAt,omitempty"`
	DeactivatedAt    string                 `json:"deactivatedAt,omitempty"`
	UpdatedAt        string                 `json:"updatedAt,omitempty"`
}
