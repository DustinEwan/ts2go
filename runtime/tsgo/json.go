package tsgo

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/DustinEwan/ts2go/runtime/prim"
)

type jsonState struct {
	objects map[*Object]bool
	arrays  map[*Array]bool
	// space is the indentation unit for pretty-printing (JSON.stringify's third
	// argument). Empty means compact output. replacerKeys is the set of allowed
	// keys for an array replacer; nil means no key filter.
	space        string
	replacerKeys map[string]bool
}

// jsonSpaceUnit normalizes JSON.stringify's space argument into an indentation
// unit. Numbers are clamped to [0,10] as integers; strings are truncated to the
// first ten characters; anything else (including null/undefined) yields "".
func jsonSpaceUnit(v Value) string {
	switch v.kind {
	case KindNumber:
		n := v.num
		if math.IsNaN(n) || math.IsInf(n, 0) || n <= 0 {
			return ""
		}
		if n > 10 {
			n = 10
		}
		return strings.Repeat(" ", int(n))
	case KindString:
		s := v.GoString()
		if len(s) > 10 {
			s = s[:10]
		}
		return s
	}
	return ""
}

// jsonReplacerKeys builds the allowed-key set for an array replacer. A non-array
// replacer (function or null/undefined) yields nil, meaning no key filter.
func jsonReplacerKeys(replacer Value) map[string]bool {
	if replacer.kind != KindArray || replacer.array == nil {
		return nil
	}
	keys := make(map[string]bool)
	for i := 0; i < replacer.array.length; i++ {
		switch item := replacer.array.Get(i); item.kind {
		case KindString:
			keys[item.GoString()] = true
		case KindNumber:
			keys[strconv.Itoa(int(item.num))] = true
		}
	}
	return keys
}

// JSONStringify implements JSON.stringify with optional replacer and space
// arguments. Undefined properties are omitted, array holes and unsupported
// values become null, and object keys keep JavaScript enumeration order.
func JSONStringify(args ...Value) Value {
	v := Arg(args, 0)
	state := &jsonState{
		space:        jsonSpaceUnit(Arg(args, 2)),
		replacerKeys: jsonReplacerKeys(Arg(args, 1)),
	}
	var b strings.Builder
	if !stringifyValue(v, "", &b, state) {
		return Undefined
	}
	return String(b.String())
}

// JSONStringifyFast skips toJSON lookups for plain primitive trees and falls
// back to JSONStringify when a custom toJSON or unsupported value is present.
// It accepts the same (value, replacer, space) argument list as JSON.stringify.
func JSONStringifyFast(args ...Value) Value {
	v := Arg(args, 0)
	space := jsonSpaceUnit(Arg(args, 2))
	replacerKeys := jsonReplacerKeys(Arg(args, 1))
	if space == "" && replacerKeys == nil {
		var b strings.Builder
		if stringifyValueFast(v, &b, &jsonState{}) {
			return String(b.String())
		}
		return JSONStringify(args...)
	}
	state := &jsonState{space: space, replacerKeys: replacerKeys}
	var b strings.Builder
	if !stringifyValuePretty(v, "", &b, state, "") {
		return Undefined
	}
	return String(b.String())
}

// stringifyValuePretty is the pretty-printing serializer. It always performs
// toJSON lookups (matching JSON.stringify semantics) and honors the state's
// space and replacer key filter. indent is the current indentation prefix.
func stringifyValuePretty(v Value, key string, b *strings.Builder, state *jsonState, indent string) bool {
	if isObjectLike(v) {
		if result, ok := callMember(v, "toJSON", String(key)); ok {
			v = result
		}
	}
	switch v.kind {
	case KindUndefined, KindFunction:
		return false
	case KindNull:
		b.WriteString("null")
		return true
	case KindBoolean:
		if v.num != 0 {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
		return true
	case KindNumber:
		if math.IsNaN(v.num) || math.IsInf(v.num, 0) {
			b.WriteString("null")
		} else {
			b.WriteString(formatNumberJS(v.num))
		}
		return true
	case KindString:
		b.WriteString(quoteJSONString(v.units))
		return true
	case KindObject:
		o := v.object
		o.syncSlots()
		if o == nil {
			b.WriteString("null")
			return true
		}
		if state.objects == nil {
			state.objects = make(map[*Object]bool)
		}
		if state.objects[o] {
			Throw(TypeError("Converting circular structure to JSON"))
		}
		state.objects[o] = true
		defer delete(state.objects, o)
		childIndent := indent + state.space
		b.WriteByte('{')
		first := true
		for _, p := range orderedProps(o.props) {
			if p.value.kind == KindUndefined || p.value.kind == KindFunction {
				continue
			}
			if state.replacerKeys != nil && !state.replacerKeys[p.key] {
				continue
			}
			var valueBuilder strings.Builder
			if !stringifyValuePretty(p.value, p.key, &valueBuilder, state, childIndent) {
				continue
			}
			if !first {
				b.WriteString(",")
			}
			first = false
			if state.space != "" {
				b.WriteString("\n")
				b.WriteString(childIndent)
			}
			b.WriteString(quoteJSONGoString(p.key))
			b.WriteString(":")
			if state.space != "" {
				b.WriteString(" ")
			}
			b.WriteString(valueBuilder.String())
		}
		if first {
			b.WriteByte('}')
			return true
		}
		if state.space != "" {
			b.WriteString("\n")
			b.WriteString(indent)
		}
		b.WriteByte('}')
		return true
	case KindArray:
		a := v.array
		if a == nil {
			b.WriteString("null")
			return true
		}
		if state.arrays == nil {
			state.arrays = make(map[*Array]bool)
		}
		if state.arrays[a] {
			Throw(TypeError("Converting circular structure to JSON"))
		}
		state.arrays[a] = true
		defer delete(state.arrays, a)
		childIndent := indent + state.space
		b.WriteByte('[')
		first := true
		for i := 0; i < a.length; i++ {
			element := a.Get(i)
			if element.kind == KindUndefined || element.kind == KindFunction {
				if state.space != "" {
					if !first {
						b.WriteString(",")
					}
					first = false
					b.WriteString("\n")
					b.WriteString(childIndent)
					b.WriteString("null")
				}
				continue
			}
			var valueBuilder strings.Builder
			if !stringifyValuePretty(element, strconv.Itoa(i), &valueBuilder, state, childIndent) {
				if state.space != "" {
					if !first {
						b.WriteString(",")
					}
					first = false
					b.WriteString("\n")
					b.WriteString(childIndent)
					b.WriteString("null")
				}
				continue
			}
			if !first {
				b.WriteString(",")
			}
			first = false
			if state.space != "" {
				b.WriteString("\n")
				b.WriteString(childIndent)
			}
			b.WriteString(valueBuilder.String())
		}
		if first {
			b.WriteByte(']')
			return true
		}
		if state.space != "" {
			b.WriteString("\n")
			b.WriteString(indent)
		}
		b.WriteByte(']')
		return true
	}
	return false
}

func stringifyValueFast(v Value, b *strings.Builder, state *jsonState) bool {
	switch v.kind {
	case KindUndefined, KindFunction:
		return false
	case KindNull:
		b.WriteString("null")
		return true
	case KindBoolean:
		if v.num != 0 {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
		return true
	case KindNumber:
		if math.IsNaN(v.num) || math.IsInf(v.num, 0) {
			b.WriteString("null")
		} else {
			b.WriteString(formatNumberJS(v.num))
		}
		return true
	case KindString:
		b.WriteString(quoteJSONString(v.units))
		return true
	case KindObject:
		o := v.object
		o.syncSlots()
		if o == nil {
			b.WriteString("null")
			return true
		}
		if o.hidden != nil || o.isPromise {
			return false
		}
		if _, ok := findProp(o.props, "toJSON"); ok {
			return false
		}
		if state.objects == nil {
			state.objects = make(map[*Object]bool)
		}
		if state.objects[o] {
			Throw(TypeError("Converting circular structure to JSON"))
		}
		state.objects[o] = true
		defer delete(state.objects, o)
		b.WriteByte('{')
		first := true
		for _, p := range orderedProps(o.props) {
			if p.value.kind == KindUndefined || p.value.kind == KindFunction {
				continue
			}
			var valueBuilder strings.Builder
			if !stringifyValueFast(p.value, &valueBuilder, state) {
				return false
			}
			if !first {
				b.WriteByte(',')
			}
			first = false
			b.WriteString(quoteJSONGoString(p.key))
			b.WriteByte(':')
			b.WriteString(valueBuilder.String())
		}
		b.WriteByte('}')
		return true
	case KindArray:
		a := v.array
		if a == nil {
			b.WriteString("null")
			return true
		}
		if _, ok := findProp(a.props, "toJSON"); ok {
			return false
		}
		if state.arrays == nil {
			state.arrays = make(map[*Array]bool)
		}
		if state.arrays[a] {
			Throw(TypeError("Converting circular structure to JSON"))
		}
		state.arrays[a] = true
		defer delete(state.arrays, a)
		b.WriteByte('[')
		for i := 0; i < a.length; i++ {
			if i > 0 {
				b.WriteByte(',')
			}
			element := a.Get(i)
			if element.kind == KindUndefined || element.kind == KindFunction ||
				!stringifyValueFast(element, b, state) {
				b.WriteString("null")
			}
		}
		b.WriteByte(']')
		return true
	}
	return false
}

func stringifyValue(v Value, key string, b *strings.Builder, state *jsonState) bool {
	if isObjectLike(v) {
		if result, ok := callMember(v, "toJSON", String(key)); ok {
			v = result
		}
	}
	switch v.kind {
	case KindUndefined, KindFunction:
		return false
	case KindNull:
		b.WriteString("null")
		return true
	case KindBoolean:
		if v.num != 0 {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
		return true
	case KindNumber:
		if math.IsNaN(v.num) || math.IsInf(v.num, 0) {
			b.WriteString("null")
		} else {
			b.WriteString(formatNumberJS(v.num))
		}
		return true
	case KindString:
		b.WriteString(quoteJSONString(v.units))
		return true
	case KindObject:
		o := v.object
		o.syncSlots()
		if o == nil {
			b.WriteString("null")
			return true
		}
		if state.objects == nil {
			state.objects = make(map[*Object]bool)
		}
		if state.objects[o] {
			Throw(TypeError("Converting circular structure to JSON"))
		}
		state.objects[o] = true
		defer delete(state.objects, o)
		b.WriteByte('{')
		first := true
		for _, p := range orderedProps(o.props) {
			if p.value.kind == KindUndefined || p.value.kind == KindFunction {
				continue
			}
			var valueBuilder strings.Builder
			if !stringifyValue(p.value, p.key, &valueBuilder, state) {
				continue
			}
			if !first {
				b.WriteByte(',')
			}
			first = false
			b.WriteString(quoteJSONGoString(p.key))
			b.WriteByte(':')
			b.WriteString(valueBuilder.String())
		}
		b.WriteByte('}')
		return true
	case KindArray:
		a := v.array
		if a == nil {
			b.WriteString("null")
			return true
		}
		if state.arrays == nil {
			state.arrays = make(map[*Array]bool)
		}
		if state.arrays[a] {
			Throw(TypeError("Converting circular structure to JSON"))
		}
		state.arrays[a] = true
		defer delete(state.arrays, a)
		b.WriteByte('[')
		for i := 0; i < a.length; i++ {
			if i > 0 {
				b.WriteByte(',')
			}
			element := a.Get(i)
			if element.kind == KindUndefined || element.kind == KindFunction ||
				!stringifyValue(element, strconv.Itoa(i), b, state) {
				b.WriteString("null")
			}
		}
		b.WriteByte(']')
		return true
	}
	return false
}

func quoteJSONGoString(s string) string {
	simple := true
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c > 0x7e || c == '"' || c == '\\' {
			simple = false
			break
		}
	}
	if simple {
		var b strings.Builder
		b.Grow(len(s) + 2)
		b.WriteByte('"')
		b.WriteString(s)
		b.WriteByte('"')
		return b.String()
	}
	return quoteJSONString(utf16FromGo(s))
}

// quoteJSONString escapes only the characters required by JSON. HTML-sensitive
// characters are deliberately left unescaped, and valid surrogate pairs are
// emitted as their UTF-8 rune while lone surrogates use \u escapes. The
// UTF-16-aware escaping itself lives in prim.EscapeJSONString so the string
// representation semantics stay in one place (criterion 19).
func quoteJSONString(units []uint16) string {
	return prim.EscapeJSONString(units)
}

// JSONParse implements JSON.parse. Object key order and lone surrogate escape
// sequences are preserved.
func JSONParse(text string) Value {
	p := &jsonParser{JSONScanner: &prim.JSONScanner{Src: text, OnSyntaxError: jsonSyntaxError}}
	p.WS()
	v := p.value()
	p.WS()
	if p.Pos != len(p.Src) {
		p.Syntax("unexpected trailing characters")
	}
	return v
}

// JSONParseValue implements JSON.parse(text, reviver). Without a callable
// reviver it delegates directly to JSONParse. A function reviver is applied
// with the ECMAScript walk: children are visited before their parent, the
// root is visited last with the empty key, and each call receives the holder
// of the property as its this value. Returning undefined deletes a property.
// JSONRoundtripNumber implements JSON.parse(JSON.stringify(v), reviver) for a
// statically detected numeric-increment reviver without materializing the text.
func JSONRoundtripNumber(v Value, delta float64) Value {
	if result, ok := cloneJSONNumber(v, delta, &jsonState{}); ok {
		return result
	}
	return JSONParseNumberReviver(JSONStringify(v), delta)
}

func cloneJSONNumber(v Value, delta float64, state *jsonState) (Value, bool) {
	switch v.kind {
	case KindNull, KindBoolean, KindString:
		return v, true
	case KindNumber:
		if math.IsNaN(v.num) || math.IsInf(v.num, 0) {
			return Null, true
		}
		if delta == 0 {
			return v, true
		}
		result := v.num + delta
		if math.IsNaN(result) || math.IsInf(result, 0) {
			return Null, true
		}
		return Number(result), true
	case KindObject:
		o := v.object
		o.syncSlots()
		if o == nil {
			return Null, true
		}
		if o.hidden != nil || o.isPromise {
			return Undefined, false
		}
		if _, ok := findProp(o.props, "toJSON"); ok {
			return Undefined, false
		}
		if state.objects == nil {
			state.objects = make(map[*Object]bool)
		}
		if state.objects[o] {
			Throw(TypeError("Converting circular structure to JSON"))
		}
		state.objects[o] = true
		defer delete(state.objects, o)
		result := ObjectValue(&Object{props: make([]property, 0, len(o.props))})
		resultProps := &result.Object().props
		for _, p := range orderedProps(o.props) {
			if p.value.kind == KindUndefined || p.value.kind == KindFunction {
				continue
			}
			cloned, ok := cloneJSONNumber(p.value, delta, state)
			if !ok {
				continue
			}
			*resultProps = append(*resultProps, property{key: p.key, value: cloned})
		}
		return result, true
	case KindArray:
		a := v.array
		if a == nil {
			return Null, true
		}
		if _, ok := findProp(a.props, "toJSON"); ok {
			return Undefined, false
		}
		if state.arrays == nil {
			state.arrays = make(map[*Array]bool)
		}
		if state.arrays[a] {
			Throw(TypeError("Converting circular structure to JSON"))
		}
		state.arrays[a] = true
		defer delete(state.arrays, a)
		values := make([]Value, a.length)
		for i := range values {
			element := a.Get(i)
			if element.kind == KindUndefined || element.kind == KindFunction {
				values[i] = Null
				continue
			}
			cloned, ok := cloneJSONNumber(element, delta, state)
			if !ok {
				values[i] = Null
				continue
			}
			values[i] = cloned
		}
		return ArrayFromValues(values), true
	}
	return Undefined, false
}

// JSONParseNumberReviver applies a statically detected numeric-increment
// reviver while parsing, without invoking a JS callback for every property.
func JSONParseNumberReviver(text Value, delta float64) Value {
	p := &jsonParser{JSONScanner: &prim.JSONScanner{Src: text.GoString(), OnSyntaxError: jsonSyntaxError}, numberDelta: delta}
	p.WS()
	value := p.value()
	p.WS()
	if p.Pos != len(p.Src) {
		p.Syntax("unexpected trailing characters")
	}
	return value
}

func incrementJSONNumbers(v Value, delta float64) {
	switch v.kind {
	case KindObject:
		if v.object == nil {
			return
		}
		for i := range v.object.props {
			p := &v.object.props[i]
			if p.value.kind == KindNumber {
				p.value = Number(p.value.num + delta)
			} else {
				incrementJSONNumbers(p.value, delta)
			}
		}
	case KindArray:
		if v.array == nil {
			return
		}
		for i := 0; i < v.array.length; i++ {
			element := v.array.Get(i)
			if element.kind == KindNumber {
				v.array.Set(i, Number(element.num+delta))
			} else {
				incrementJSONNumbers(element, delta)
			}
		}
	}
}

func JSONParseValue(text Value, reviver ...Value) Value {
	parsed := JSONParse(text.GoString())
	fn := Arg(reviver, 0)
	if !callable(fn) {
		return parsed
	}
	holder := NewObject()
	holder.Object().Set(Key(""), parsed)
	internalizeJSONProperty(holder, "", fn)
	return Get(holder, Key(""))
}

// internalizeJSONProperty walks one property of a parsed JSON value, applying
// reviver to the value after all of its children have been visited.
func setMemberString(holder Value, key string, value Value) {
	switch holder.kind {
	case KindObject:
		setProp(&holder.object.props, key, value)
	case KindArray:
		if i, ok := arrayIndex(key); ok {
			holder.array.Set(i, value)
			return
		}
		setProp(&holder.array.props, key, value)
	default:
		Set(holder, Key(key), value)
	}
}

func deleteMemberString(holder Value, key string) {
	switch holder.kind {
	case KindObject:
		deleteProp(&holder.object.props, key)
	case KindArray:
		if i, ok := arrayIndex(key); ok {
			holder.array.Delete(i)
			return
		}
		deleteProp(&holder.array.props, key)
	default:
		Delete(holder, Key(key))
	}
}

func internalizeJSONProperty(holder Value, key string, reviver Value) Value {
	value, _ := getMember(holder, key)
	switch value.kind {
	case KindObject:
		keys := value.object.Keys()
		for _, child := range keys {
			internalizeJSONProperty(value, child.GoString(), reviver)
		}
	case KindArray:
		// Snapshot the present indices so reviver mutations cannot change
		// which original elements are visited.
		indices := make([]int, 0, value.array.length)
		for i := 0; i < value.array.length; i++ {
			if value.array.Has(i) {
				indices = append(indices, i)
			}
		}
		for _, index := range indices {
			internalizeJSONProperty(value, strconv.Itoa(index), reviver)
		}
	}
	replacement := CallValueOn2(reviver, holder, Key(key), value)
	if replacement.IsUndefined() {
		deleteMemberString(holder, key)
		return Undefined
	}
	setMemberString(holder, key, replacement)
	return replacement
}

// jsonParser builds tsgo Values from the Value-free prim.JSONScanner grammar
// (D6 / c19). Scanning (whitespace, strings, numbers, hex escapes) lives in
// runtime/prim; this type only adds Value construction and the numeric-reviver
// delta. Syntax errors are raised by the jsonSyntaxError callback (byte-identical
// to the previous inline syntax() throw).
type jsonParser struct {
	*prim.JSONScanner
	numberDelta float64
}

// jsonSyntaxError is the JSONScanner.OnSyntaxError callback: it raises the same
// SyntaxError the parser threw inline before the scanner extraction.
func jsonSyntaxError(what string, pos int) {
	Throw(SyntaxError(fmt.Sprintf("Unexpected token in JSON at position %d (%s)", pos, what)))
}

func (p *jsonParser) value() Value {
	p.WS()
	switch p.Peek() {
	case '{':
		return p.object()
	case '[':
		return p.array()
	case '"':
		return StringFromUTF16(p.ScanString())
	case 't':
		p.Literal("true")
		return Bool(true)
	case 'f':
		p.Literal("false")
		return Bool(false)
	case 'n':
		p.Literal("null")
		return Null
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return p.number()
	default:
		p.Syntax("unexpected token")
		return Undefined
	}
}

func (p *jsonParser) object() Value {
	p.Expect('{')
	o := NewObject()
	p.WS()
	if p.Peek() == '}' {
		p.Pos++
		return o
	}
	for {
		p.WS()
		if p.Peek() != '"' {
			p.Syntax("object key must be a string")
		}
		key := utf16ToGo(p.ScanString())
		p.WS()
		p.Expect(':')
		value := p.value()
		setProp(&o.Object().props, key, value)
		p.WS()
		switch p.Peek() {
		case '}':
			p.Pos++
			return o
		case ',':
			p.Pos++
		default:
			p.Syntax("expected , or }")
		}
	}
}

func (p *jsonParser) array() Value {
	p.Expect('[')
	a := newArray()
	p.WS()
	if p.Peek() == ']' {
		p.Pos++
		return ArrayValue(a)
	}
	for {
		a.Push(p.value())
		p.WS()
		switch p.Peek() {
		case ']':
			p.Pos++
			return ArrayValue(a)
		case ',':
			p.Pos++
		default:
			p.Syntax("expected , or ]")
		}
	}
}

func (p *jsonParser) number() Value {
	n := p.ScanNumber()
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return Null
	}
	if p.numberDelta == 0 {
		return Number(n)
	}
	result := n + p.numberDelta
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return Null
	}
	return Number(result)
}
