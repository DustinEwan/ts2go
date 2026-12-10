package prim

import "fmt"

// Throw model: JavaScript exceptions are arbitrary values raised as Go
// panics with a private payload, so ordinary Go panics are never mistaken
// for JS throws. prim carries the thrown value as `any`; the Value ABI
// (runtime/tsgo) wraps its Value in this payload and recovers it with the
// same helpers, keeping exactly one panic representation.

// ErrorKind names the standard ECMAScript error constructors.
type ErrorKind uint8

const (
	KindError ErrorKind = iota
	KindTypeError
	KindRangeError
	KindSyntaxError
	KindReferenceError
	KindURIError
)

// String returns the error name as it appears in Error.prototype.toString.
func (k ErrorKind) String() string {
	switch k {
	case KindTypeError:
		return "TypeError"
	case KindRangeError:
		return "RangeError"
	case KindSyntaxError:
		return "SyntaxError"
	case KindReferenceError:
		return "ReferenceError"
	case KindURIError:
		return "URIError"
	}
	return "Error"
}

// Exception is a structured JS error. The Value ABI constructs error objects
// from these; prim code that needs to raise a typed error uses Throw with
// one of these (or any other value).
type Exception struct {
	Kind    ErrorKind
	Message string
}

func (e *Exception) Error() string { return e.Kind.String() + ": " + e.Message }

// TypeErrorf builds a TypeError exception.
func TypeErrorf(format string, args ...any) *Exception {
	return &Exception{Kind: KindTypeError, Message: fmt.Sprintf(format, args...)}
}

// RangeErrorf builds a RangeError exception.
func RangeErrorf(format string, args ...any) *Exception {
	return &Exception{Kind: KindRangeError, Message: fmt.Sprintf(format, args...)}
}

type thrownPayload struct{ value any }

// Throw raises a JavaScript value as a runtime exception.
func Throw(value any) {
	panic(thrownPayload{value: value})
}

// RecoverThrown extracts a thrown JavaScript value from a recover() result.
// Ordinary Go panics are never treated as JS throws.
func RecoverThrown(r any) (any, bool) {
	switch x := r.(type) {
	case thrownPayload:
		return x.value, true
	case *thrownPayload:
		if x != nil {
			return x.value, true
		}
	}
	return nil, false
}

// IsThrown reports whether r is a JS-throw payload (without unwrapping).
func IsThrown(r any) bool {
	_, ok := RecoverThrown(r)
	return ok
}

// TryCatch runs body, calling catch with the thrown JavaScript value if body
// throws. If catch is nil, the throw is re-raised. Go panics are not caught.
func TryCatch(body func(), catch func(value any)) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		v, ok := RecoverThrown(r)
		if !ok || catch == nil {
			panic(r)
		}
		catch(v)
	}()
	body()
}
