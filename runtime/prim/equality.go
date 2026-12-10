package prim

// Equality primitives implementing the ECMAScript abstract comparisons that
// do not need object identity. Object-identity equality lives in the Value
// ABI (tsgo.StrictEqual) because only the Value layer can observe object
// identity; the scalar cases are authoritative here.

// SameValueZeroString implements SameValueZero for strings (code-unit
// equality; SameValueZero coincides with strict equality for strings).
func SameValueZeroString(a, b JSString) bool { return Equal(a, b) }

// SameValueString implements SameValue for strings.
func SameValueString(a, b JSString) bool { return Equal(a, b) }

// SameValueZero reports SameValueZero for two scalar primitives of the same
// kind encoded as `any`: float64, bool, string, or nil (undefined). Mixed
// kinds are never equal. Object identity must be handled by the caller via
// the equality hook it passes to OrderedMap/OrderedSet.
func SameValueZero(a, b any) bool {
	switch av := a.(type) {
	case float64:
		bv, ok := b.(float64)
		return ok && SameValueZeroNumber(av, bv)
	case bool:
		bv, ok := b.(bool)
		return ok && av == bv
	case string:
		bv, ok := b.(string)
		return ok && av == bv
	case nil:
		return b == nil
	}
	return false
}

// SameValue reports SameValue for two scalar primitives (like SameValueZero
// but +0 and -0 differ). See SameValueZero for kind encoding.
func SameValue(a, b any) bool {
	switch av := a.(type) {
	case float64:
		bv, ok := b.(float64)
		return ok && SameValueNumber(av, bv)
	case bool:
		bv, ok := b.(bool)
		return ok && av == bv
	case string:
		bv, ok := b.(string)
		return ok && av == bv
	case nil:
		return b == nil
	}
	return false
}
