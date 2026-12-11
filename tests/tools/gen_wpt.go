// gen_wpt converts web-platform-tests urltestdata.json into a tab separated
// fixture for the Tigr tests, and records what Go net/url makes of the same
// inputs. Run: go run gen_wpt.go urltestdata.json out_wpt.tsv out_go.tsv
package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
	"unicode/utf8"
)

func esc(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\t", "\\t")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	return s
}

func main() {
	raw, _ := os.ReadFile(os.Args[1])
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		panic(err)
	}
	w, _ := os.Create(os.Args[2])
	g, _ := os.Create(os.Args[3])
	defer w.Close()
	defer g.Close()
	n := 0
	for _, it := range items {
		var m map[string]interface{}
		json.Unmarshal(it, &m)
		input, ok := m["input"].(string)
		if !ok {
			continue
		}
		if strings.ContainsRune(input, utf8.RuneError) {
			continue
		}
		base, hasBase := m["base"].(string)
		if strings.ContainsRune(base, utf8.RuneError) {
			continue
		}
		hb := "0"
		if hasBase {
			hb = "1"
		}
		fail := "ok"
		if f, _ := m["failure"].(bool); f {
			fail = "fail"
		}
		get := func(k string) string { s, _ := m[k].(string); return esc(s) }
		fields := []string{hb, esc(base), esc(input), fail, get("href"), get("protocol"), get("username"), get("password"), get("host"), get("hostname"), get("port"), get("pathname"), get("search"), get("hash"), get("origin")}
		fmt.Fprintln(w, strings.Join(fields, "\t"))
		n++
		// Go golden: parse (and resolve against the base when present).
		res := "fail"
		var u *url.URL
		var err error
		if hasBase {
			var b *url.URL
			b, err = url.Parse(base)
			if err == nil {
				var r *url.URL
				r, err = url.Parse(input)
				if err == nil {
					u = b.ResolveReference(r)
				}
			}
		} else {
			u, err = url.Parse(input)
		}
		if err == nil && u != nil {
			res = "ok\t" + esc(u.String())
		}
		fmt.Fprintf(g, "%s\t%s\t%s\t%s\n", hb, esc(base), esc(input), res)
	}
	fmt.Fprintln(os.Stderr, "cases", n)
}
