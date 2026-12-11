// gen_idna_wpt converts the web-platform-tests IDNA files (toascii.json and
// IdnaTestV2.json, objects with "input" and "output") into "input<TAB>output"
// lines; a null output becomes FAIL. Run: go run gen_idna_wpt.go out.tsv in1.json [in2.json...]
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func esc(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\t", "\\t")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return strings.ReplaceAll(s, "\r", "\\r")
}

func main() {
	out, _ := os.Create(os.Args[1])
	defer out.Close()
	n := 0
	for _, path := range os.Args[2:] {
		raw, _ := os.ReadFile(path)
		var items []json.RawMessage
		if err := json.Unmarshal(raw, &items); err != nil {
			panic(err)
		}
		for _, it := range items {
			var m struct {
				Input  *string `json:"input"`
				Output *string `json:"output"`
			}
			if json.Unmarshal(it, &m) != nil || m.Input == nil {
				continue
			}
			if strings.ContainsRune(*m.Input, '\uFFFD') {
				continue
			}
			o := "FAIL"
			if m.Output != nil {
				o = "OK:" + *m.Output
			}
			fmt.Fprintf(out, "%s\t%s\n", esc(*m.Input), esc(o))
			n++
		}
	}
	fmt.Fprintln(os.Stderr, "cases", n)
}
