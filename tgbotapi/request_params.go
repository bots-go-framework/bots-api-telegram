package tgbotapi

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"fmt"
	"net/url"
	"strconv"
)

// requestParams accumulates the parameters of a Telegram request. The first JSON encoding failure is
// remembered and reported once by Values, so builders don't need to check every field.
type requestParams struct {
	values url.Values
	err    error
}

var _ WithValues = (*requestParams)(nil)

func newRequestParams() *requestParams {
	return &requestParams{values: url.Values{}}
}

func (p *requestParams) add(name, value string) {
	p.values.Add(name, value)
}

func (p *requestParams) addInt(name string, value int64) {
	p.add(name, strconv.FormatInt(value, 10))
}

// addString adds a parameter unless the value is empty.
func (p *requestParams) addString(name, value string) {
	if value != "" {
		p.add(name, value)
	}
}

// addNonZero adds a parameter unless the value is zero.
func (p *requestParams) addNonZero(name string, value int64) {
	if value != 0 {
		p.addInt(name, value)
	}
}

// addTrue adds a parameter only when the flag is set.
func (p *requestParams) addTrue(name string, value bool) {
	if value {
		p.add(name, "true")
	}
}

// addJSON adds a JSON-serialized parameter.
func (p *requestParams) addJSON(name string, value any) {
	if p.err != nil {
		return
	}
	data, err := encodeToJson(value)
	if err != nil {
		p.err = fmt.Errorf("failed to marshal %s as JSON: %w", name, err)
		return
	}
	p.add(name, string(data))
}

// Values returns the accumulated parameters, or the first encoding error.
func (p *requestParams) Values() (url.Values, error) {
	return p.values, p.err
}

// flattenValues converts parameters to the shape used by multipart uploads.
func flattenValues(values url.Values) map[string]string {
	params := make(map[string]string, len(values))
	for name := range values {
		params[name] = values.Get(name)
	}
	return params
}

// requestResult makes a request and decodes its result.
func requestResult[T any](bot *BotAPI, method string, params *requestParams) (result T, err error) {
	resp, err := bot.MakeRequestFromMessageWithValues(method, params)
	if err != nil {
		return result, err
	}
	if err = json.Unmarshal(resp.Result, &result, jsonv1.DefaultOptionsV1()); err != nil {
		var zero T
		return zero, err
	}
	bot.debugLog(method, params.values, result)
	return result, nil
}
