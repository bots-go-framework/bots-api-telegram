package tgbotapi

import (
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	"encoding/json/v2"
)

func encodeToJson(v any) ([]byte, error) {
	b, err := json.Marshal(v, jsonv1.DefaultOptionsV1(), jsontext.EscapeForHTML(false))
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// marshalWithSortedKeys encodes a struct as a JSON object with its keys in alphabetical order. Types
// that project extra fields onto their wire format use it to keep their established encoding.
func marshalWithSortedKeys(v any) ([]byte, error) {
	raw, err := json.Marshal(v, jsonv1.DefaultOptionsV1())
	var object map[string]jsontext.Value
	if err == nil {
		err = json.Unmarshal(raw, &object, jsonv1.DefaultOptionsV1())
	}
	if err != nil {
		return nil, err
	}
	return json.Marshal(object, jsonv1.DefaultOptionsV1())
}
