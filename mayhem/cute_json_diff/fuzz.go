// Package fuzz: go-fuzz harness for cute's JSON diff asserts (josephburnett/jd).
package fuzz

import (
	"github.com/ozontech/cute/asserts/json"
)

// Input layout: data[0] = length of the first JSON document, which is the
// "original"/expected one; the remainder is the response body.
func Fuzz(data []byte) int {
	if len(data) < 2 {
		return -1
	}
	n := int(data[0])
	rest := data[1:]
	if n > len(rest) {
		return -1
	}
	original := rest[:n]
	body := rest[n:]

	_ = json.Diff(string(original))(body)
	_ = json.EqualJSON("$", original)(body)
	_ = json.NotEqualJSON("$", original)(body)
	_ = json.EqualJSON("$..a", original)(body)
	return 0
}
