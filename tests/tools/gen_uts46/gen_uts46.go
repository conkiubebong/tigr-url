// gen_uts46 turns the Unicode Character Database files into url/_uts46_data.tg:
// the UTS #46 mapping table, canonical decompositions, combining classes and
// the mark ranges that Tigr's NFC and IDNA code reads.
//
//   go run gen_uts46.go <dir with IdnaMappingTable.txt UnicodeData.txt DerivedNormalizationProps.txt> <out.tg>
//
// Data: Unicode Character Database, Unicode License v3 (see LICENSE-UNICODE).
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func lines(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	var out []string
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 1<<20), 1<<20)
	for s.Scan() {
		out = append(out, s.Text())
	}
	return out
}

func hexv(s string) int {
	v, err := strconv.ParseInt(strings.TrimSpace(s), 16, 32)
	if err != nil {
		panic(s)
	}
	return int(v)
}

type rng struct {
	lo, hi int
	kind   string
	target string
}

func chunk(entries []string, per int, name string, sb *strings.Builder) {
	fmt.Fprintf(sb, "%s: list[str] = [\n", name)
	for i := 0; i < len(entries); i += per {
		j := i + per
		if j > len(entries) {
			j = len(entries)
		}
		sep := ","
		if j == len(entries) {
			sep = ""
		}
		fmt.Fprintf(sb, "    \"%s\"%s\n", strings.Join(entries[i:j], "|"), sep)
	}
	sb.WriteString("]\n\n")
}

func main() {
	dir := os.Args[1]
	var ver string
	var mapping []rng
	for _, l := range lines(filepath.Join(dir, "IdnaMappingTable.txt")) {
		if strings.HasPrefix(l, "# Version:") {
			ver = strings.TrimSpace(strings.TrimPrefix(l, "# Version:"))
		}
		if i := strings.Index(l, "#"); i >= 0 {
			l = l[:i]
		}
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		f := strings.Split(l, ";")
		r := strings.TrimSpace(f[0])
		lo, hi := 0, 0
		if k := strings.Index(r, ".."); k >= 0 {
			lo, hi = hexv(r[:k]), hexv(r[k+2:])
		} else {
			lo = hexv(r)
			hi = lo
		}
		st := strings.TrimSpace(f[1])
		switch st {
		case "ignored":
			mapping = append(mapping, rng{lo, hi, "I", ""})
		case "disallowed":
			mapping = append(mapping, rng{lo, hi, "D", ""})
		case "mapped", "disallowed_STD3_mapped":
			var t []string
			for _, x := range strings.Fields(f[2]) {
				t = append(t, x)
			}
			mapping = append(mapping, rng{lo, hi, "M", strings.Join(t, " ")})
		}
	}
	// merge adjacent I/D ranges
	var merged []rng
	for _, r := range mapping {
		if n := len(merged); n > 0 && merged[n-1].kind == r.kind && r.kind != "M" && merged[n-1].hi+1 == r.lo {
			merged[n-1].hi = r.hi
			continue
		}
		merged = append(merged, r)
	}
	var mapEntries []string
	for _, r := range merged {
		mapEntries = append(mapEntries, fmt.Sprintf("%X,%X,%s,%s", r.lo, r.hi, r.kind, r.target))
	}

	// FCE set
	fce := map[int]bool{}
	for _, l := range lines(filepath.Join(dir, "DerivedNormalizationProps.txt")) {
		if !strings.Contains(l, "; Full_Composition_Exclusion") {
			continue
		}
		l = l[:strings.Index(l, ";")]
		r := strings.TrimSpace(l)
		lo, hi := 0, 0
		if k := strings.Index(r, ".."); k >= 0 {
			lo, hi = hexv(r[:k]), hexv(r[k+2:])
		} else {
			lo = hexv(r)
			hi = lo
		}
		for c := lo; c <= hi; c++ {
			fce[c] = true
		}
	}

	var decomp []string
	ccc := map[int]int{}
	var marks []int
	bidi := map[int]string{}
	bidiClass := func(c string) string {
		switch c {
		case "R", "AL", "EN", "ES", "CS", "ET", "AN", "NSM", "BN", "ON", "B", "S", "WS", "L":
			return c
		}
		return "X"
	}
	var rangeStart = -1
	for _, l := range lines(filepath.Join(dir, "UnicodeData.txt")) {
		f := strings.Split(l, ";")
		if len(f) < 6 {
			continue
		}
		cp := hexv(f[0])
		name := f[1]
		if strings.HasSuffix(name, ", First>") {
			rangeStart = cp
			continue
		}
		if strings.HasSuffix(name, ", Last>") {
			if strings.HasPrefix(f[2], "M") {
				for c := rangeStart; c <= cp; c++ {
					marks = append(marks, c)
				}
			}
			for c := rangeStart; c <= cp; c++ {
				bidi[c] = bidiClass(f[4])
			}
			continue
		}
		bidi[cp] = bidiClass(f[4])
		if c, _ := strconv.Atoi(f[3]); c != 0 {
			ccc[cp] = c
		}
		if strings.HasPrefix(f[2], "M") {
			marks = append(marks, cp)
		}
		d := f[5]
		if d != "" && !strings.HasPrefix(d, "<") {
			parts := strings.Fields(d)
			comp := "0"
			if len(parts) == 2 && !fce[cp] {
				comp = "1"
			}
			decomp = append(decomp, fmt.Sprintf("%X,%s,%s", cp, strings.Join(parts, " "), comp))
		}
	}
	// ccc ranges
	var keys []int
	for k := range ccc {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	var cccEntries []string
	for i := 0; i < len(keys); {
		j := i
		for j+1 < len(keys) && keys[j+1] == keys[j]+1 && ccc[keys[j+1]] == ccc[keys[i]] {
			j++
		}
		cccEntries = append(cccEntries, fmt.Sprintf("%X,%X,%d", keys[i], keys[j], ccc[keys[i]]))
		i = j + 1
	}
	sort.Ints(marks)
	var markEntries []string
	for i := 0; i < len(marks); {
		j := i
		for j+1 < len(marks) && marks[j+1] == marks[j]+1 {
			j++
		}
		markEntries = append(markEntries, fmt.Sprintf("%X,%X", marks[i], marks[j]))
		i = j + 1
	}

	// Bidi classes: only code points whose class is not L, as ranges.
	var bkeys []int
	for k, v := range bidi {
		if v != "L" {
			bkeys = append(bkeys, k)
		}
	}
	sort.Ints(bkeys)
	var bidiEntries []string
	for i := 0; i < len(bkeys); {
		j := i
		for j+1 < len(bkeys) && bkeys[j+1] == bkeys[j]+1 && bidi[bkeys[j+1]] == bidi[bkeys[i]] {
			j++
		}
		bidiEntries = append(bidiEntries, fmt.Sprintf("%X,%X,%s", bkeys[i], bkeys[j], bidi[bkeys[i]]))
		i = j + 1
	}

	// Joining types D, L, R and T as ranges (DerivedJoiningType.txt).
	var joinEntries []string
	for _, l := range lines(filepath.Join(dir, "DerivedJoiningType.txt")) {
		if i := strings.Index(l, "#"); i >= 0 {
			l = l[:i]
		}
		f := strings.Split(l, ";")
		if len(f) < 2 {
			continue
		}
		jt := strings.TrimSpace(f[1])
		if jt != "D" && jt != "L" && jt != "R" && jt != "T" {
			continue
		}
		r := strings.TrimSpace(f[0])
		lo, hi := 0, 0
		if k := strings.Index(r, ".."); k >= 0 {
			lo, hi = hexv(r[:k]), hexv(r[k+2:])
		} else {
			lo = hexv(r)
			hi = lo
		}
		joinEntries = append(joinEntries, fmt.Sprintf("%X,%X,%s", lo, hi, jt))
	}
	sort.Slice(joinEntries, func(a, b int) bool {
		return hexv(strings.Split(joinEntries[a], ",")[0]) < hexv(strings.Split(joinEntries[b], ",")[0])
	})

	var sb strings.Builder
	sb.WriteString("\"\"\"Generated by tests/tools/gen_uts46/gen_uts46.go. Do not edit.\n\n")
	sb.WriteString("Source: Unicode Character Database and IDNA mapping table, Unicode License v3 (LICENSE-UNICODE).\n\"\"\"\n\n")
	fmt.Fprintf(&sb, "UNICODE_VERSION: str = \"%s\"\n\n", ver)
	chunk(mapEntries, 60, "MAPPING", &sb)
	chunk(decomp, 80, "DECOMPOSITION", &sb)
	chunk(cccEntries, 80, "COMBINING_CLASS", &sb)
	chunk(markEntries, 80, "MARKS", &sb)
	chunk(bidiEntries, 80, "BIDI", &sb)
	chunk(joinEntries, 80, "JOINING", &sb)
	os.WriteFile(os.Args[2], []byte(sb.String()), 0644)
	fmt.Fprintln(os.Stderr, "version", ver, "map", len(mapEntries), "decomp", len(decomp), "ccc", len(cccEntries), "marks", len(markEntries), "bytes", sb.Len())
}
