package model

type AccountRiskCustomer struct {
	CustomerId          string `json:"customerId,omitempty"`
	ReferenceCustomerId string `json:"referenceCustomerId,omitempty"`
	Email               string `json:"email,omitempty"`
	FirstName           string `json:"firstName,omitempty"`
	LastName            string `json:"lastName,omitempty"`
}
