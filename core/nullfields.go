package core

import "encoding/json"

// MarshalWithNulls encodes v, which must encode to a JSON object, and then sets
// each named field to null. The update requests use it to clear a stored value,
// which an omitted pointer field cannot do.
func MarshalWithNulls(v any, nullFields []string) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil || len(nullFields) == 0 {
		return b, err
	}
	m := map[string]json.RawMessage{}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	for _, f := range nullFields {
		m[f] = json.RawMessage("null")
	}
	return json.Marshal(m)
}
