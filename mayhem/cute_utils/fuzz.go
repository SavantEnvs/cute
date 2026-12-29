// Package fuzz: go-fuzz harness for cute's internal body helpers.
package fuzz

import (
	"bytes"
	"io"

	"github.com/ozontech/cute/internal/utils"
)

func Fuzz(data []byte) int {
	_, _ = utils.PrettyJSON(data)

	r1, r2, err := utils.DrainBody(io.NopCloser(bytes.NewReader(data)))
	if err != nil {
		return 0
	}
	a, _ := io.ReadAll(r1)
	b, _ := io.ReadAll(r2)
	if !bytes.Equal(a, data) || !bytes.Equal(b, data) {
		panic("DrainBody returned readers that do not replay the body")
	}
	got, _ := utils.GetBody(io.NopCloser(bytes.NewReader(data)))
	if !bytes.Equal(got, data) {
		panic("GetBody did not return the body")
	}
	return 0
}
