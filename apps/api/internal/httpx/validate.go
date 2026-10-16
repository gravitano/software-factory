package httpx

import (
	"sort"
	"strings"
	"unicode/utf8"
)

// Problems collects field validation messages into a single 400 error:
//
//	var p httpx.Problems
//	p.Check("name", httpx.Runes(in.Name) <= 200, "must be at most 200 characters")
//	return p.Err()
type Problems []string

func (p *Problems) Check(field string, ok bool, message string) {
	if !ok {
		*p = append(*p, field+": "+message)
	}
}

// Err returns nil when there are no problems, otherwise a 400 listing them
// in a stable order.
func (p Problems) Err() error {
	if len(p) == 0 {
		return nil
	}
	sort.Strings(p)
	return BadRequest(strings.Join(p, "; "))
}

// Runes counts characters (not bytes) for length limits.
func Runes(s string) int { return utf8.RuneCountInString(s) }
