package model

import (
	"encoding/json"
	"strconv"
)

type LineItem struct {
	CreditNoteItemId string `json:"creditNoteItemId,omitempty"`
	Type             string `json:"type,omitempty"`
	InvoiceItemId    string `json:"invoiceItemId,omitempty"`
	Description      string `json:"description,omitempty"`
	// Quantity is the legacy string accessor; the wire value is an integer.
	Quantity   string            `json:"quantity,omitempty"`
	UnitAmount *Amount           `json:"unitAmount,omitempty"`
	ItemAmount *Amount           `json:"itemAmount,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	// Direction describes money flow: C credits the customer; D debits and subtracts itemAmount from the credit total.
	Direction string `json:"direction,omitempty"`
}

// QuantityValue returns a native integer, or nil when quantity is absent.
func (item LineItem) QuantityValue() (*int, error) {
	if item.Quantity == "" {
		return nil, nil
	}
	value, err := strconv.Atoi(item.Quantity)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

// SetQuantityValue sets a native integer while preserving the legacy string field.
func (item *LineItem) SetQuantityValue(value *int) {
	if value == nil {
		item.Quantity = ""
		return
	}
	item.Quantity = strconv.Itoa(*value)
}

// MarshalJSON emits quantity as a native integer and preserves other field mappings.
func (item LineItem) MarshalJSON() ([]byte, error) {
	quantity, err := item.QuantityValue()
	if err != nil {
		return nil, err
	}
	type lineItemAlias LineItem
	return json.Marshal(struct {
		*lineItemAlias
		Quantity *int `json:"quantity,omitempty"`
	}{lineItemAlias: (*lineItemAlias)(&item), Quantity: quantity})
}

// UnmarshalJSON accepts integer quantities and valid legacy integer strings.
func (item *LineItem) UnmarshalJSON(data []byte) error {
	type lineItemAlias LineItem
	decoded := lineItemAlias(*item)
	wire := struct {
		*lineItemAlias
		Quantity json.RawMessage `json:"quantity"`
	}{lineItemAlias: &decoded}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	if len(wire.Quantity) != 0 && string(wire.Quantity) != "null" {
		quantity := string(wire.Quantity)
		if wire.Quantity[0] == '"' {
			if err := json.Unmarshal(wire.Quantity, &quantity); err != nil {
				return err
			}
		}
		if _, err := strconv.Atoi(quantity); err != nil {
			return err
		}
		decoded.Quantity = quantity
	}
	*item = LineItem(decoded)
	return nil
}
