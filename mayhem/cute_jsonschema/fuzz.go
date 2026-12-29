// Package fuzz: go-fuzz harness for the JSON-schema validation path of cute.
//
// cute's checkJSONSchema/createJSONSchemaError are unexported, so this
// reproduces checkJSONSchema's exact call (gojsonschema.Validate with a bytes
// loader for the schema and for the document) and runs the same error
// formatting that createJSONSchemaError feeds on (Type/String/Details).
package fuzz

import (
	"fmt"

	"github.com/xeipuuv/gojsonschema"
)

// Input layout: data[0] = length of the schema; the remainder is the document.
func Fuzz(data []byte) int {
	if len(data) < 2 {
		return -1
	}
	n := int(data[0])
	rest := data[1:]
	if n > len(rest) {
		return -1
	}
	res, err := gojsonschema.Validate(gojsonschema.NewBytesLoader(rest[:n]), gojsonschema.NewBytesLoader(rest[n:]))
	if err != nil {
		return 0
	}
	for _, e := range res.Errors() {
		d := e.Details()
		_ = fmt.Sprintf("%v %v %v %v %v", d["context"], d["field"], e.String(), e.Type(), d["given"])
	}
	return 0
}
