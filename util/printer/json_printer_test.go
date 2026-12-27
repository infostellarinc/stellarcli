package printer

import (
	"bytes"
	"strings"
	"testing"
)

func TestJSONPrinterList(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows []map[string]interface{}
		want string
	}{
		{"nil", nil, "[]"},
		{"empty", []map[string]interface{}{}, "[]"},
		{"one plan", []map[string]interface{}{{"id": "a&b"}}, "[\n  {\n    \"id\": \"a&b\"\n  }\n]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			p := NewJSONPrinter(NewJSONPrinterOptions(&out))
			p.WriteWithTemplate(tc.rows, nil)
			p.Flush()
			if got := strings.TrimSpace(out.String()); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
