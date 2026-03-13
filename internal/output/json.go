package output

import (
	"encoding/json"
	"fmt"
	"os"
)

// Print writes v as JSON to stdout. If pretty is true, output is indented.
func Print(v any, pretty bool) {
	var b []byte
	var err error
	if pretty {
		b, err = json.MarshalIndent(v, "", "  ")
	} else {
		b, err = json.Marshal(v)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: marshal JSON: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(b))
}
