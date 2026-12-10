package tsgo

import (
	"github.com/DustinEwan/ts2go/runtime/prim"
)

// Map support. A Map is an ordinary tsgo Object whose ordered entries live in
// private hidden storage, so enumeration, Get, and JSON never observe them.
// The ordered storage itself is prim.OrderedMap (insertion order, replace-in-
// place, SameValueZero key equality via a pluggable hook); the Value ABI
// supplies mapSameValueZero so object-identity keys keep working.
// Method lookup is dispatched through builtinMember via mapMember; the `size`
// property is resolved in getMember via mapSize.

// valueEquality adapts mapSameValueZero to prim's any-based equality hook.
func valueEquality(a, b any) bool {
	av, aok := a.(Value)
	bv, bok := b.(Value)
	if !aok || !bok {
		return prim.SameValueZero(a, b)
	}
	return mapSameValueZero(av, bv)
}

type mapData struct {
	entries *prim.OrderedMap
}

func newMapData() *mapData {
	return &mapData{entries: prim.NewOrderedMap(valueEquality)}
}

// mapIndexOf returns whether key is present using SameValueZero semantics (so
// NaN matches NaN). Kept for call sites that only need membership.
func (m *mapData) mapIndexOf(key Value) int {
	if !m.entries.Has(key) {
		return -1
	}
	// Position is only used for membership at call sites; return the index
	// implied by insertion order.
	keys := m.entries.Keys()
	for i, k := range keys {
		if kv, ok := k.(Value); ok && mapSameValueZero(kv, key) {
			return i
		}
	}
	return -1
}

// mapLen returns the number of entries.
func (m *mapData) mapLen() int { return m.entries.Len() }

// mapSameValueZero is JavaScript's SameValueZero: strict equality except that
// NaN equals NaN.
func mapSameValueZero(a, b Value) bool {
	if a.kind == KindNumber && b.kind == KindNumber {
		aNaN := isNaNNum(a.num)
		bNaN := isNaNNum(b.num)
		if aNaN || bNaN {
			return aNaN && bNaN
		}
	}
	return StrictEqual(a, b)
}

func isNaNNum(n float64) bool { return n != n }

// mapHiddenKey is the private storage key holding a Map's *mapData.
const mapHiddenKey = "@@ts2go-map"

// NewMap creates a Map. An optional single iterable argument of [key, value]
// pairs seeds the entries.
func NewMap(entries ...Value) Value {
	m := newMapData()
	if len(entries) == 1 {
		seed := entries[0]
		if arr := seed.Array(); arr != nil {
			for i := 0; i < arr.length; i++ {
				pair := arr.Get(i)
				if p := pair.Array(); p != nil && p.length >= 2 {
					m.entries.Set(p.Get(0), p.Get(1))
				}
			}
		}
	}
	obj := &Object{}
	obj.setHidden(mapHiddenKey, m)
	return ObjectValue(obj)
}

// IsMap reports whether v is a tsgo Map.
func IsMap(v Value) bool {
	if v.kind != KindObject || v.object == nil {
		return false
	}
	_, ok := v.object.hiddenValue(mapHiddenKey)
	return ok
}

// mapMember supplies the Map prototype methods. It returns (Undefined, false)
// for non-Map values and for names that are not Map methods.
func mapMember(v Value, name string) (Value, bool) {
	if !IsMap(v) {
		return Undefined, false
	}
	m, _ := v.object.hiddenValue(mapHiddenKey)
	md := m.(*mapData)
	switch name {
	case "set":
		return Func(func(_ Value, args ...Value) Value {
			md.entries.Set(Arg(args, 0), Arg(args, 1))
			return v
		}), true
	case "get":
		return Func(func(_ Value, args ...Value) Value {
			if val, ok := md.entries.Get(Arg(args, 0)); ok {
				return val.(Value)
			}
			return Undefined
		}), true
	case "has":
		return Func(func(_ Value, args ...Value) Value {
			return Bool(md.entries.Has(Arg(args, 0)))
		}), true
	case "delete":
		return Func(func(_ Value, args ...Value) Value {
			return Bool(md.entries.Delete(Arg(args, 0)))
		}), true
	case "clear":
		return Func(func(_ Value, _ ...Value) Value {
			md.entries.Clear()
			return Undefined
		}), true
	case "keys":
		return Func(func(_ Value, _ ...Value) Value {
			return mapIteratorValues(md, false)
		}), true
	case "values":
		return Func(func(_ Value, _ ...Value) Value {
			return mapIteratorValues(md, true)
		}), true
	case "entries":
		return Func(func(_ Value, _ ...Value) Value {
			out := NewArray()
			for _, e := range md.entries.Entries() {
				out = arrayAppend(out, NewArray(e[0].(Value), e[1].(Value)))
			}
			return out
		}), true
	case "forEach":
		return Func(func(_ Value, args ...Value) Value {
			fn := Arg(args, 0)
			thisArg := Arg(args, 1)
			for _, e := range md.entries.Entries() {
				CallValueOn(fn, thisArg, e[1].(Value), e[0].(Value), v)
			}
			return Undefined
		}), true
	}
	return Undefined, false
}

// arrayAppend appends a value to an array value and returns it.
func arrayAppend(arr Value, value Value) Value {
	a := arr.array
	if a == nil {
		return arr
	}
	a.items = append(a.items, value)
	a.length = len(a.items)
	return arr
}

func mapIteratorValues(md *mapData, values bool) Value {
	out := NewArray()
	if values {
		for _, val := range md.entries.Values() {
			out = arrayAppend(out, val.(Value))
		}
	} else {
		for _, key := range md.entries.Keys() {
			out = arrayAppend(out, key.(Value))
		}
	}
	return out
}

// --- Set -------------------------------------------------------------------

type setData struct {
	items *prim.OrderedSet
}

func newSetData() *setData {
	return &setData{items: prim.NewOrderedSet(valueEquality)}
}

const setHiddenKey = "@@ts2go-set"

func (s *setData) setIndexOf(v Value) int {
	if !s.items.Has(v) {
		return -1
	}
	items := s.items.Items()
	for i, it := range items {
		if iv, ok := it.(Value); ok && mapSameValueZero(iv, v) {
			return i
		}
	}
	return -1
}

func (s *setData) setLen() int { return s.items.Len() }

// NewSet creates a Set seeded from an optional iterable of values.
func NewSet(values ...Value) Value {
	s := newSetData()
	if len(values) == 1 {
		if arr := values[0].Array(); arr != nil {
			for i := 0; i < arr.length; i++ {
				s.items.Add(arr.Get(i))
			}
		}
	}
	obj := &Object{}
	obj.setHidden(setHiddenKey, s)
	return ObjectValue(obj)
}

func setMember(v Value, name string) (Value, bool) {
	if v.kind != KindObject || v.object == nil {
		return Undefined, false
	}
	raw, ok := v.object.hiddenValue(setHiddenKey)
	if !ok {
		return Undefined, false
	}
	sd := raw.(*setData)
	switch name {
	case "add":
		return Func(func(_ Value, args ...Value) Value {
			sd.items.Add(Arg(args, 0))
			return v
		}), true
	case "has":
		return Func(func(_ Value, args ...Value) Value {
			return Bool(sd.items.Has(Arg(args, 0)))
		}), true
	case "delete":
		return Func(func(_ Value, args ...Value) Value {
			return Bool(sd.items.Delete(Arg(args, 0)))
		}), true
	case "clear":
		return Func(func(_ Value, _ ...Value) Value {
			sd.items.Clear()
			return Undefined
		}), true
	case "values", "keys", "entries":
		return Func(func(_ Value, _ ...Value) Value {
			out := NewArray()
			for _, it := range sd.items.Items() {
				out = arrayAppend(out, it.(Value))
			}
			return out
		}), true
	case "forEach":
		return Func(func(_ Value, args ...Value) Value {
			fn := Arg(args, 0)
			for _, it := range sd.items.Items() {
				CallValueOn(fn, Arg(args, 1), it.(Value), it.(Value), v)
			}
			return Undefined
		}), true
	}
	return Undefined, false
}

// --- WeakMap ----------------------------------------------------------------

type weakMapData struct {
	keys   []Value
	values []Value
}

const weakMapHiddenKey = "@@ts2go-weakmap"

func wmIndexOf(md *weakMapData, key Value) int {
	for i, k := range md.keys {
		if mapSameValueZero(k, key) {
			return i
		}
	}
	return -1
}

// NewWeakMap creates a WeakMap seeded from an optional array of [key, value] pairs.
func NewWeakMap(entries ...Value) Value {
	md := &weakMapData{}
	if len(entries) == 1 {
		if arr := entries[0].Array(); arr != nil {
			for i := 0; i < arr.length; i++ {
				pair := arr.Get(i)
				if p := pair.Array(); p != nil && p.length >= 2 {
					md.keys = append(md.keys, p.Get(0))
					md.values = append(md.values, p.Get(1))
				}
			}
		}
	}
	obj := &Object{}
	obj.setHidden(weakMapHiddenKey, md)
	return ObjectValue(obj)
}

func weakMapMember(v Value, name string) (Value, bool) {
	if v.kind != KindObject || v.object == nil {
		return Undefined, false
	}
	raw, ok := v.object.hiddenValue(weakMapHiddenKey)
	if !ok {
		return Undefined, false
	}
	md := raw.(*weakMapData)
	switch name {
	case "set":
		return Func(func(_ Value, args ...Value) Value {
			key := Arg(args, 0)
			value := Arg(args, 1)
			if i := wmIndexOf(md, key); i >= 0 {
				md.values[i] = value
			} else {
				md.keys = append(md.keys, key)
				md.values = append(md.values, value)
			}
			return v
		}), true
	case "get":
		return Func(func(_ Value, args ...Value) Value {
			if i := wmIndexOf(md, Arg(args, 0)); i >= 0 {
				return md.values[i]
			}
			return Undefined
		}), true
	case "has":
		return Func(func(_ Value, args ...Value) Value {
			return Bool(wmIndexOf(md, Arg(args, 0)) >= 0)
		}), true
	case "delete":
		return Func(func(_ Value, args ...Value) Value {
			if i := wmIndexOf(md, Arg(args, 0)); i >= 0 {
				md.keys = append(md.keys[:i], md.keys[i+1:]...)
				md.values = append(md.values[:i], md.values[i+1:]...)
				return Bool(true)
			}
			return Bool(false)
		}), true
	}
	return Undefined, false
}
