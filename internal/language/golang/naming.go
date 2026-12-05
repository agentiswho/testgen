package golang

import (
	"fmt"
	"go/token"
	"strings"
	"unicode"
)

// Normalize capitalizes words separated by non-letters and non-digits, preserving other Unicode letters and case.
func Normalize(name string) (string, error) {
	name = strings.TrimSpace(name)
	if strings.HasPrefix(name, "Test") && token.IsIdentifier(name) && len(name) > 4 {
		r := []rune(name[4:])
		if !unicode.IsLower(r[0]) {
			return name, nil
		}
	}
	var b strings.Builder
	start := true
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if start {
				r = unicode.ToUpper(r)
			}
			b.WriteRune(r)
			start = false
		} else {
			start = true
		}
	}
	if b.Len() == 0 {
		return "", fmt.Errorf("test name must contain letters or digits")
	}
	return "Test" + b.String(), nil
}
