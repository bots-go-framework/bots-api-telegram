package tgbotapi

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

func encodeToJson(v any) ([]byte, error) {
	return json.Marshal(v, jsontext.EscapeForHTML(false))
}
