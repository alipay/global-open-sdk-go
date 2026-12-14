package model

type InlineSubscriptionCustomerDetails struct {
	BillingAddress  *InlineSubscriptionAddress `json:"billingAddress,omitempty"`
	ShippingAddress *InlineSubscriptionAddress `json:"shippingAddress,omitempty"`
}
