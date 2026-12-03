package tsgo

import (
	"math"
	"sort"
	"strconv"
)

type property struct {
	key   string
	value Value
}

// Object is an ordered JavaScript object. Property enumeration follows the
// ECMAScript order: canonical integer keys ascending, then remaining string
// keys in insertion order.
type Object struct {
	props []property
	// hidden holds private runtime state and prototype-like members. It is
	// deliberately outside props so enumeration and JSON never see it.
	hidden map[string]any
}

// Array is sparse JavaScript array storage. Holes are simply absent entries;
// length is tracked separately so trailing holes are observable.
type Array struct {
	length int
	elems  map[int]Value
	props  []property
}

// NewObject creates an empty object value.
func NewObject() Value {
	return ObjectValue(&Object{})
}

// NewArray creates an array with the given elements. Undefined elements are
// stored as holes; in either case reading or serializing them yields undefined.
func NewArray(elements ...Value) Value {
	a := newArray()
	a.length = len(elements)
	for i, v := range elements {
		if !v.IsUndefined() {
			a.elems[i] = v
		}
	}
	return ArrayValue(a)
}

func newArray() *Array {
	return &Array{elems: make(map[int]Value)}
}

// Get returns target[key]. Missing properties and out-of-range indices read as
// undefined. String indices count UTF-16 code units.
func Get(target, key Value) Value {
	v, _ := getMember(target, propertyKey(key))
	return v
}

// Set assigns target[key] = val and returns val. Assigning a numeric array
// index extends the array's length when necessary.
func Set(target, key, val Value) Value {
	k := propertyKey(key)
	switch target.kind {
	case KindObject:
		target.object.Set(String(k), val)
	case KindArray:
		setArrayMember(target.array, k, val)
	case KindFunction:
		setProp(&target.function.props, k, val)
	}
	return val
}

// Delete removes target[key] and reports whether the property was deleted.
// Array length is not deletable; deleting an element leaves a hole.
func Delete(target, key Value) bool {
	k := propertyKey(key)
	switch target.kind {
	case KindObject:
		return target.object.Delete(String(k))
	case KindArray:
		return deleteArrayMember(target.array, k)
	case KindFunction:
		return deleteProp(&target.function.props, k)
	default:
		return true
	}
}

// Length returns the JavaScript length of arrays and strings, or the numeric
// "length" property of other object-like values.
func Length(v Value) int {
	switch v.kind {
	case KindString:
		return len(v.units)
	case KindArray:
		return v.array.length
	case KindObject, KindFunction:
		if member, ok := getMember(v, "length"); ok {
			n := member.ToInt32()
			if n < 0 {
				return 0
			}
			return int(n)
		}
	}
	return 0
}

func propertyKey(v Value) string {
	return v.ToStringValue().GoString()
}

func findProp(props []property, key string) (Value, bool) {
	for i := range props {
		if props[i].key == key {
			return props[i].value, true
		}
	}
	return Undefined, false
}

func setProp(props *[]property, key string, value Value) {
	for i := range *props {
		if (*props)[i].key == key {
			(*props)[i].value = value
			return
		}
	}
	*props = append(*props, property{key: key, value: value})
}

func deleteProp(props *[]property, key string) bool {
	for i := range *props {
		if (*props)[i].key == key {
			*props = append((*props)[:i], (*props)[i+1:]...)
			return true
		}
	}
	return false
}

// Get returns an own property of the object.
func (o *Object) Get(key Value) Value {
	if o == nil {
		return Undefined
	}
	v, _ := findProp(o.props, propertyKey(key))
	return v
}

// Set assigns an own property, preserving the insertion position on updates.
func (o *Object) Set(key Value, value Value) Value {
	if o != nil {
		setProp(&o.props, propertyKey(key), value)
	}
	return value
}

// Delete removes an own property.
func (o *Object) Delete(key Value) bool {
	if o == nil {
		return true
	}
	return deleteProp(&o.props, propertyKey(key))
}

// Keys returns own enumerable keys in JavaScript property order.
func (o *Object) Keys() []Value {
	if o == nil {
		return nil
	}
	keys := make([]Value, 0, len(o.props))
	for _, p := range orderedProps(o.props) {
		keys = append(keys, String(p.key))
	}
	return keys
}

// Len returns the number of own properties.
func (o *Object) Len() int {
	if o == nil {
		return 0
	}
	return len(o.props)
}

// setHidden stores private runtime state. Hidden entries are only reachable
// through explicit member lookup; they are never enumerated or serialized.
func (o *Object) setHidden(key string, value any) {
	if o == nil {
		return
	}
	if o.hidden == nil {
		o.hidden = make(map[string]any)
	}
	o.hidden[key] = value
}

// hiddenValue returns private runtime state stored under key.
func (o *Object) hiddenValue(key string) (any, bool) {
	if o == nil || o.hidden == nil {
		return nil, false
	}
	value, ok := o.hidden[key]
	return value, ok
}

// hiddenMember returns a prototype-like member stored privately on o.
func (o *Object) hiddenMember(key string) (Value, bool) {
	raw, ok := o.hiddenValue(key)
	if !ok {
		return Undefined, false
	}
	value, ok := raw.(Value)
	return value, ok
}

// Len returns the array length, including trailing holes.
func (a *Array) Len() int {
	if a == nil {
		return 0
	}
	return a.length
}

// Get reads the element at i. Negative and out-of-range indices are undefined.
func (a *Array) Get(i int) Value {
	if a == nil || i < 0 || i >= a.length {
		return Undefined
	}
	if v, ok := a.elems[i]; ok {
		return v
	}
	return Undefined
}

// Set writes the element at i, extending the array when needed. Assigning
// undefined creates a hole.
func (a *Array) Set(i int, v Value) {
	if a == nil || i < 0 {
		return
	}
	if v.IsUndefined() {
		delete(a.elems, i)
		return
	}
	a.elems[i] = v
	if i >= a.length {
		a.length = i + 1
	}
}

// Has reports whether i is present (that is, not a hole).
func (a *Array) Has(i int) bool {
	if a == nil || i < 0 || i >= a.length {
		return false
	}
	_, ok := a.elems[i]
	return ok
}

// Delete removes the element at i, leaving a hole without changing length.
func (a *Array) Delete(i int) bool {
	if a == nil || i < 0 || i >= a.length {
		return false
	}
	_, ok := a.elems[i]
	delete(a.elems, i)
	return ok
}

// SetLength changes the array length, dropping elements at or beyond n.
func (a *Array) SetLength(n int) {
	if a == nil {
		return
	}
	if n < 0 || n > 4294967295 {
		Throw(RangeError("Invalid array length"))
	}
	for i := range a.elems {
		if i >= n {
			delete(a.elems, i)
		}
	}
	a.length = n
}

// Push appends values and returns the new length.
func (a *Array) Push(values ...Value) int {
	if a == nil {
		return 0
	}
	for _, v := range values {
		a.Set(a.length, v)
	}
	return a.length
}

// Pop removes and returns the last element.
func (a *Array) Pop() Value {
	if a == nil || a.length == 0 {
		return Undefined
	}
	i := a.length - 1
	v := a.Get(i)
	delete(a.elems, i)
	a.length = i
	return v
}

// Keys returns the present indices in ascending order.
func (a *Array) Keys() []Value {
	if a == nil {
		return nil
	}
	keys := make([]Value, 0, len(a.elems))
	for i := 0; i < a.length; i++ {
		if _, ok := a.elems[i]; ok {
			keys = append(keys, Number(float64(i)))
		}
	}
	return keys
}

func setArrayMember(a *Array, key string, val Value) {
	if a == nil {
		return
	}
	if i, ok := arrayIndex(key); ok {
		a.Set(i, val)
		return
	}
	if key == "length" {
		n := val.ToNumber()
		if math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || math.Trunc(n) != n || n > 4294967295 {
			Throw(RangeError("Invalid array length"))
		}
		a.SetLength(int(n))
		return
	}
	setProp(&a.props, key, val)
}

func deleteArrayMember(a *Array, key string) bool {
	if a == nil {
		return true
	}
	if i, ok := arrayIndex(key); ok {
		return a.Delete(i)
	}
	if key == "length" {
		return false
	}
	return deleteProp(&a.props, key)
}

// arrayIndex recognizes canonical array-index property keys (0 through
// 2^32-2). Keys such as "01" or "-1" are ordinary string properties.
func arrayIndex(s string) (int, bool) {
	if s == "" || (len(s) > 1 && s[0] == '0') {
		return 0, false
	}
	var n uint64
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		n = n*10 + uint64(s[i]-'0')
		if n > 4294967294 {
			return 0, false
		}
	}
	return int(n), true
}

func orderedProps(props []property) []property {
	type indexed struct {
		index int
		prop  property
	}
	numeric := make([]indexed, 0, len(props))
	others := make([]property, 0, len(props))
	for _, p := range props {
		if i, ok := arrayIndex(p.key); ok {
			numeric = append(numeric, indexed{index: i, prop: p})
		} else {
			others = append(others, p)
		}
	}
	sort.SliceStable(numeric, func(i, j int) bool { return numeric[i].index < numeric[j].index })
	out := make([]property, 0, len(props))
	for _, p := range numeric {
		out = append(out, p.prop)
	}
	return append(out, others...)
}

func getMember(v Value, key string) (Value, bool) {
	switch v.kind {
	case KindString:
		return getStringMember(v.units, key)
	case KindObject:
		if p, ok := findProp(v.object.props, key); ok {
			return p, true
		}
		if p, ok := v.object.hiddenMember(key); ok {
			return p, true
		}
	case KindArray:
		if i, ok := arrayIndex(key); ok {
			return v.array.Get(i), true
		}
		if key == "length" {
			return Number(float64(v.array.length)), true
		}
		if p, ok := findProp(v.array.props, key); ok {
			return p, true
		}
	case KindFunction:
		if p, ok := findProp(v.function.props, key); ok {
			return p, true
		}
		if key == "length" {
			return Number(0), true
		}
	}
	if m, ok := builtinMember(v, key); ok {
		return m, true
	}
	return Undefined, false
}

func getStringMember(units []uint16, key string) (Value, bool) {
	if key == "length" {
		return Number(float64(len(units))), true
	}
	if i, ok := arrayIndex(key); ok {
		if i < len(units) {
			return StringFromUTF16([]uint16{units[i]}), true
		}
		return Undefined, true
	}
	if m, ok := builtinMember(StringFromUTF16(units), key); ok {
		return m, true
	}
	return Undefined, false
}

func callMember(v Value, name string, args ...Value) (Value, bool) {
	m, ok := getMember(v, name)
	if !ok || m.kind != KindFunction {
		return Undefined, false
	}
	return CallValueOn(m, v, args...), true
}

const (
	hintDefault = iota
	hintString
	hintNumber
)

func toPrimitive(v Value, hint int) Value {
	if !isObjectLike(v) {
		return v
	}
	names := [2]string{"valueOf", "toString"}
	if hint == hintString {
		names[0], names[1] = names[1], names[0]
	}
	for _, name := range names {
		if result, ok := callMember(v, name); ok && !isObjectLike(result) {
			return result
		}
	}
	Throw(TypeError("cannot convert object to primitive value"))
	return Undefined
}

// parseIntLength converts a length value using ToUint32, rejecting invalid
// array lengths. It is shared by array builtins.
func parseIntLength(v Value) int {
	n := v.ToNumber()
	if math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || math.Trunc(n) != n {
		return 0
	}
	u := floatToUint32(n)
	return int(u)
}

func parseIntegerString(s string, fallback int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return n
}
