package prim

// OrderedMap is an insertion-ordered key/value collection with pluggable key
// equality (JS Map semantics: set replaces in place preserving position;
// iteration follows insertion order). The Value ABI supplies the equality
// hook so object-identity keys keep working; for scalar keys pass
// SameValueZero.
type OrderedMap struct {
	keys   []any
	values []any
	equal  func(a, b any) bool
}

// NewOrderedMap creates an empty OrderedMap. equal implements SameValueZero
// over the key representation; nil means prim.SameValueZero.
func NewOrderedMap(equal func(a, b any) bool) *OrderedMap {
	if equal == nil {
		equal = SameValueZero
	}
	return &OrderedMap{equal: equal}
}

// NewOrderedMapFromKeys creates an OrderedMap with the given equality hook
// (exported for callers that need custom key semantics).
func NewOrderedMapFromKeys(equal func(a, b any) bool) *OrderedMap { return NewOrderedMap(equal) }

func (m *OrderedMap) indexOf(key any) int {
	for i, k := range m.keys {
		if m.equal(k, key) {
			return i
		}
	}
	return -1
}

// Len returns the number of entries.
func (m *OrderedMap) Len() int { return len(m.keys) }

// Has reports whether key is present.
func (m *OrderedMap) Has(key any) bool { return m.indexOf(key) >= 0 }

// Get returns the value for key.
func (m *OrderedMap) Get(key any) (any, bool) {
	if i := m.indexOf(key); i >= 0 {
		return m.values[i], true
	}
	return nil, false
}

// Set inserts or replaces key. Replacement updates the value in place,
// preserving insertion order.
func (m *OrderedMap) Set(key, value any) {
	if i := m.indexOf(key); i >= 0 {
		m.values[i] = value
		return
	}
	m.keys = append(m.keys, key)
	m.values = append(m.values, value)
}

// Delete removes key, returning whether it was present. Remaining entries
// keep their relative order.
func (m *OrderedMap) Delete(key any) bool {
	i := m.indexOf(key)
	if i < 0 {
		return false
	}
	m.keys = append(m.keys[:i], m.keys[i+1:]...)
	m.values = append(m.values[:i], m.values[i+1:]...)
	return true
}

// Clear removes all entries.
func (m *OrderedMap) Clear() {
	m.keys = nil
	m.values = nil
}

// Keys returns the keys in insertion order.
func (m *OrderedMap) Keys() []any { return append([]any(nil), m.keys...) }

// Values returns the values in insertion order.
func (m *OrderedMap) Values() []any { return append([]any(nil), m.values...) }

// Entries returns [key, value] pairs in insertion order.
func (m *OrderedMap) Entries() [][2]any {
	out := make([][2]any, len(m.keys))
	for i := range m.keys {
		out[i] = [2]any{m.keys[i], m.values[i]}
	}
	return out
}

// OrderedSet is an insertion-ordered set of unique elements with pluggable
// equality (JS Set semantics: add is a no-op for existing elements;
// iteration follows insertion order).
type OrderedSet struct {
	items []any
	equal func(a, b any) bool
}

// NewOrderedSet creates an empty OrderedSet. equal implements SameValueZero;
// nil means prim.SameValueZero.
func NewOrderedSet(equal func(a, b any) bool) *OrderedSet {
	if equal == nil {
		equal = SameValueZero
	}
	return &OrderedSet{equal: equal}
}

func (s *OrderedSet) indexOf(v any) int {
	for i, item := range s.items {
		if s.equal(item, v) {
			return i
		}
	}
	return -1
}

// Len returns the number of elements.
func (s *OrderedSet) Len() int { return len(s.items) }

// Has reports whether v is present.
func (s *OrderedSet) Has(v any) bool { return s.indexOf(v) >= 0 }

// Add inserts v unless already present (SameValueZero).
func (s *OrderedSet) Add(v any) bool {
	if s.indexOf(v) >= 0 {
		return false
	}
	s.items = append(s.items, v)
	return true
}

// Delete removes v, returning whether it was present.
func (s *OrderedSet) Delete(v any) bool {
	i := s.indexOf(v)
	if i < 0 {
		return false
	}
	s.items = append(s.items[:i], s.items[i+1:]...)
	return true
}

// Clear removes all elements.
func (s *OrderedSet) Clear() { s.items = nil }

// Items returns the elements in insertion order.
func (s *OrderedSet) Items() []any { return append([]any(nil), s.items...) }
