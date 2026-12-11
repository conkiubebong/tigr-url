// gen_rfc3986 resolves each "base<TAB>reference" line of the input with Go
// net/url ResolveReference. Run: go run gen_rfc3986.go cases.tsv out.tsv
package main

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

func main() {
	raw, _ := os.ReadFile(os.Args[1])
	out, _ := os.Create(os.Args[2])
	defer out.Close()
	for _, line := range strings.Split(strings.TrimRight(strings.ReplaceAll(string(raw), "\r", ""), "\n"), "\n") {
		f := strings.SplitN(line, "\t", 2)
		for len(f) < 2 {
			f = append(f, "")
		}
		b, err := url.Parse(f[0])
		res := "ERR"
		if err == nil {
			r, err2 := url.Parse(f[1])
			if err2 == nil {
				res = b.ResolveReference(r).String()
			}
		}
		fmt.Fprintf(out, "%s\t%s\t%s\n", f[0], f[1], res)
	}
}
