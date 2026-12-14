package model

type InlineCreatedSubscriptionItem struct {
	ItemId   string `json:"itemId,omitempty"`
	PriceId  string `json:"priceId,omitempty"`
	Quantity string `json:"quantity,omitempty"`
}
