//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"github.com/go-json-experiment/json"
	"github.com/go-json-experiment/json/jsontext"
)

func main() {
	boolMarshaler := json.MarshalToFunc(
		func(enc *jsontext.Encoder, val bool) error {
			if val {
				return enc.WriteToken(jsontext.String("✓"))
			}
			return enc.WriteToken(jsontext.String("✗"))
		},
	)

	// Marshal some values.
	vals := []any{true, "off", "hello"}
	data, err := json.Marshal(vals, json.WithMarshalers(boolMarshaler))
	fmt.Println(string(data), err)
}
