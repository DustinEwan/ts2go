package prim

import (
	"fmt"
	"strings"
	"unicode/utf16"
)

// EscapeJSONString quotes a UTF-16 code-unit sequence as a JSON string literal.
// It escapes only the characters JSON requires: the quote, the backslash, and
// the C0 control characters (the short \b \f \n \r \t escapes where they exist,
// \uXXXX otherwise). HTML-sensitive characters are deliberately left unescaped.
// Valid surrogate pairs are emitted as their single UTF-8 rune; lone surrogates
// use \uXXXX escapes so they round-trip losslessly.
//
// This lives in prim because it is the UTF-16-aware string escaping that
// JSON.stringify (and, more generally, any JS string-to-text serialization)
// builds on; runtime/tsgo's json.go delegates here so the string representation
// semantics stay in one place.
func EscapeJSONString(units []uint16) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(units); i++ {
		u := units[i]
		switch u {
		case '"':
			b.WriteString(`\"`)
			continue
		case '\\':
			b.WriteString(`\\`)
			continue
		case '\b':
			b.WriteString(`\b`)
			continue
		case '\f':
			b.WriteString(`\f`)
			continue
		case '\n':
			b.WriteString(`\n`)
			continue
		case '\r':
			b.WriteString(`\r`)
			continue
		case '\t':
			b.WriteString(`\t`)
			continue
		}
		if u < 0x20 {
			fmt.Fprintf(&b, `\u%04x`, u)
			continue
		}
		if u >= 0xd800 && u <= 0xdfff {
			if u <= 0xdbff && i+1 < len(units) && IsSurrogatePair(u, units[i+1]) {
				b.WriteRune(utf16.DecodeRune(rune(u), rune(units[i+1])))
				i++
				continue
			}
			fmt.Fprintf(&b, `\u%04x`, u)
			continue
		}
		b.WriteRune(rune(u))
	}
	b.WriteByte('"')
	return b.String()
}
