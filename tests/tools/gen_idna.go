// gen_idna asks golang.org/x/net/idna (Lookup profile, non-transitional) for the
// ASCII form of each line. Run: go run gen_idna.go inputs.txt out.tsv
package main

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/net/idna"
)

func main() {
	raw, _ := os.ReadFile(os.Args[1])
	out, _ := os.Create(os.Args[2])
	defer out.Close()
	p := idna.New(idna.MapForLookup(), idna.Transitional(false), idna.StrictDomainName(false), idna.VerifyDNSLength(false), idna.CheckHyphens(false))
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r", ""), "\n") {
		line = strings.TrimPrefix(line, "\ufeff")
		if line == "" {
			continue
		}
		s, err := p.ToASCII(line)
		if err != nil {
			s = "ERR"
		}
		fmt.Fprintf(out, "%s\t%s\n", line, s)
	}
}
