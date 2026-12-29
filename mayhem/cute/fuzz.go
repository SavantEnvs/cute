// Package fuzz: go-fuzz harness for cute's JSON body asserts (JSONPath via ojg).
package fuzz

import (
	"github.com/ozontech/cute/asserts/json"
)

// Input layout: data[0] = length of the JSONPath expression, then the
// expression, then the response body. Errors are expected and ignored; the
// assert closures must be invoked with the body, otherwise nothing runs.
func Fuzz(data []byte) int {
	if len(data) < 2 {
		return -1
	}
	n := int(data[0])
	rest := data[1:]
	if n > len(rest) {
		return -1
	}
	expr := string(rest[:n])
	body := rest[n:]

	_, _ = json.GetValueFromJSON(body, expr)

	var nothing interface{}
	asserts := []func([]byte) error{
		json.Contains(expr, "a"),
		json.Equal(expr, 1),
		json.Equal(expr, nothing),
		json.NotEqual(expr, "x"),
		json.Length(expr, 1),
		json.LengthGreaterThan(expr, 0),
		json.LengthGreaterOrEqualThan(expr, 1),
		json.LengthLessThan(expr, 3),
		json.LengthLessOrEqualThan(expr, 3),
		json.Present(expr),
		json.NotEmpty(expr),
		json.NotPresent(expr),
	}
	for _, a := range asserts {
		_ = a(body)
	}
	return 0
}
