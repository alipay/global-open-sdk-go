package pay

import "encoding/json"

// MarshalJSON preserves the shared Order type and adapts only pay's wire body.
func (r AlipayPayRequest) MarshalJSON() ([]byte, error) {
	type plain AlipayPayRequest
	body, err := json.Marshal(plain(r))
	if err != nil || r.Order == nil || r.Order.NeedDeclaration == nil {
		return body, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	var order map[string]json.RawMessage
	if err := json.Unmarshal(fields["order"], &order); err != nil {
		return nil, err
	}
	if *r.Order.NeedDeclaration {
		order["needDeclaration"] = json.RawMessage(`"true"`)
	} else {
		order["needDeclaration"] = json.RawMessage(`"false"`)
	}
	fields["order"], err = json.Marshal(order)
	if err != nil {
		return nil, err
	}
	return json.Marshal(fields)
}
