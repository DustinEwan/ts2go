// Package builtins is the single machine-readable authority for the
// compiler-visible JavaScript surface: which built-in methods, ambient
// globals, and namespace members the compiler admits, which intrinsic family
// owns each method, and how each surface lowers.
//
// Validation (TSG3001/TSG3002 gates), emitter dispatch, the generated runtime
// catalog (runtime/tsgo/catalog.go), and docs/support-matrix.md all derive
// from this table. There is deliberately no second hand-maintained copy.
//
// Phase 1 of the native-lowering refactor: every entry is TierRuntime. Later
// phases re-tier entries to TierKernel/TierNative as static lowerings land.
package builtins

import (
	"sort"
	"strings"
)

// Kind identifies the shape of a compiler-visible surface.
type Kind uint8

const (
	// KindMethod is an instance method: receiver.Member (e.g. String.slice).
	KindMethod Kind = iota
	// KindGlobalFunction is an ambient callable global (e.g. setTimeout).
	KindGlobalFunction
	// KindNamespaceMember is a static member of an ambient namespace
	// (e.g. Math.floor, process.env).
	KindNamespaceMember
)

// Receiver identifies the intrinsic family that owns a method.
type Receiver uint8

const (
	ReceiverUnknown Receiver = iota
	ReceiverString
	ReceiverArray
	ReceiverObject
	ReceiverFunction
	ReceiverPromise
	ReceiverNumber
	ReceiverRegExp
	ReceiverMap
	ReceiverSet
	ReceiverWeakMap
)

// receiverRuntimeNames maps receivers to the runtime's dispatch-family names
// used by the generated catalog and parity tests.
var receiverRuntimeNames = map[Receiver]string{
	ReceiverString:   "string",
	ReceiverArray:    "array",
	ReceiverObject:   "object",
	ReceiverFunction: "function",
	ReceiverPromise:  "promise",
	ReceiverNumber:   "number",
}

// RuntimeName returns the runtime dispatch-family name for a receiver.
func (r Receiver) RuntimeName() (string, bool) {
	name, ok := receiverRuntimeNames[r]
	return name, ok
}

// Surface describes how a method is dispatched at runtime.
type Surface uint8

const (
	// SurfacePrototype members are dispatched through the runtime's dynamic
	// builtin dispatch (builtinMember/stringMethod/arrayMethod/...) and must
	// appear in the generated runtime catalog.
	SurfacePrototype Surface = iota
	// SurfaceHost members are provided by the host bridge; the runtime fails
	// closed with a named error when the surface is not served. They do not
	// participate in dynamic builtin dispatch.
	SurfaceHost
	// SurfaceIntrinsic members are dispatched by dedicated runtime machinery
	// (e.g. Date object methods) rather than generic builtin dispatch.
	SurfaceIntrinsic
)

// Tier is the lowering tier of a surface. Phase 1 admits everything at
// TierRuntime; later phases re-tier entries as static lowerings land.
type Tier uint8

const (
	// TierRuntime lowers to a runtime/tsgo function call (the dynamic ABI).
	TierRuntime Tier = iota
	// TierKernel lowers to a runtime/prim kernel function.
	TierKernel
	// TierNative lowers to Go stdlib plus kernel shims.
	TierNative
	// TierUnsupported is fail-closed: the validator rejects the surface.
	TierUnsupported
)

// Fallback declares what a statically-shaped call site does when it cannot
// prove the entry's lowering preconditions (Phase C of the migration-enabler
// plan). It is table data, not an emitter switch: C4 makes static call sites
// consult it, and C2 carries it into the generated runtime dispatch table.
type Fallback uint8

const (
	// FallbackDynamic falls back to the entry's declared tier: dynamic
	// dispatch (tsgo.CallMethod through the table-generated dispatch). This
	// is the current production behavior and the declared tier for members
	// without a kernel lowering and for String/Array-shared members until
	// the D3 array lowering lands.
	FallbackDynamic Fallback = iota
	// FallbackFailClosed asserts the kernel invariant at static sites: the
	// receiver/argument shapes are proven by the shape pass, and any
	// unprovable case is a fail-closed invariant error — never a silent
	// CallMethod retry.
	FallbackFailClosed
	// FallbackNone means no fallback path exists: the entry's declared tier
	// is the only lowering (e.g. TierUnsupported surfaces are rejected by
	// the validator before lowering ever runs).
	FallbackNone
)

// String returns the fallback name (for diagnostics and generated docs).
func (f Fallback) String() string {
	switch f {
	case FallbackDynamic:
		return "dynamic"
	case FallbackFailClosed:
		return "fail-closed"
	case FallbackNone:
		return "none"
	default:
		return "unknown"
	}
}

// Entry is one admitted surface.
type Entry struct {
	Kind Kind
	// Global names the ambient namespace or global function; empty for
	// instance methods.
	Global string
	// Member is the method or member name.
	Member string
	// Receivers lists the intrinsic families owning a method (KindMethod).
	Receivers []Receiver
	// Surface describes runtime dispatch (KindMethod).
	Surface Surface
	// Closed marks helpers with no conformant object semantics: only direct
	// calls are allowed; reading them as values or taking members is rejected.
	Closed bool
	// Helper marks ambient namespaces whose receivers are routed through the
	// runtime-helper gate (TS2GO_* namespaces).
	Helper bool
	// Tier is the lowering tier.
	Tier Tier
	// Fallback declares what statically-shaped call sites do when the
	// lowering preconditions cannot be proven (see Fallback).
	Fallback Fallback
	// Lower is the exact runtime function name for surfaces with a
	// shape-independent lowering (e.g. Math.abs → "tsgo.MathAbs"). Empty
	// means the emitter applies shape-dependent logic.
	Lower string
	// OmitFromCatalog excludes the surface from the generated runtime
	// catalog (e.g. Object static methods are not dispatched as instance
	// methods by builtinMember).
	OmitFromCatalog bool
	// Notes documents the surface (spec pointers, divergence notes).
	Notes string
}

// objectPrototypeDefaults are the Object.prototype members every prototype
// family receives in the generated runtime catalog.
var objectPrototypeDefaults = []string{"toString", "valueOf", "hasOwnProperty", "propertyIsEnumerable"}

var entries []Entry

func method(member string, receivers ...Receiver) Entry {
	return Entry{Kind: KindMethod, Member: member, Receivers: receivers, Tier: TierRuntime, Fallback: FallbackDynamic}
}

// kernelMethod records an instance method whose static lowering emits a
// runtime/prim kernel call. Only string-only members qualify: members shared
// with Array (at/slice/indexOf/lastIndexOf/includes/concat) stay TierRuntime
// until the P4 array lowering lands, and members without a kernel lowering
// (match, toLocale*) stay TierRuntime.
//
// Kernel entries declare FallbackFailClosed: static call sites prove the
// kernel's receiver invariant via the shape pass, and the C3 audit converts
// the kernels' residual CallMethod fallback branches into fail-closed
// invariant errors rather than silent dynamic retries.
func kernelMethod(member string, receivers ...Receiver) Entry {
	e := method(member, receivers...)
	e.Tier = TierKernel
	e.Fallback = FallbackFailClosed
	return e
}

func hostMethod(member string) Entry {
	e := method(member, ReceiverObject)
	e.Surface = SurfaceHost
	e.Notes = "host-served surface; fails closed when the host bridge does not serve it"
	return e
}

func intrinsicMethod(member string) Entry {
	e := method(member, ReceiverObject)
	e.Surface = SurfaceIntrinsic
	e.Notes = "Date object member dispatched by dedicated runtime machinery"
	return e
}

func globalFunction(name string, closed bool) Entry {
	return Entry{Kind: KindGlobalFunction, Global: name, Member: name, Closed: closed, Tier: TierRuntime}
}

func namespaceMember(global, member string) Entry {
	return Entry{Kind: KindNamespaceMember, Global: global, Member: member, Tier: TierRuntime}
}

func namespace(global string, members ...string) []Entry {
	out := make([]Entry, 0, len(members))
	for _, m := range members {
		out = append(out, namespaceMember(global, m))
	}
	return out
}

func init() {
	// ---- Instance methods (String.prototype and friends) ----
	entries = append(entries,
		kernelMethod("charAt", ReceiverString),
		kernelMethod("charCodeAt", ReceiverString),
		kernelMethod("codePointAt", ReceiverString),
		method("at", ReceiverString, ReceiverArray),
		method("slice", ReceiverString, ReceiverArray),
		kernelMethod("substring", ReceiverString),
		kernelMethod("substr", ReceiverString),
		method("indexOf", ReceiverString, ReceiverArray),
		method("lastIndexOf", ReceiverString, ReceiverArray),
		method("includes", ReceiverString, ReceiverArray),
		kernelMethod("startsWith", ReceiverString),
		kernelMethod("endsWith", ReceiverString),
		kernelMethod("split", ReceiverString),
		kernelMethod("replace", ReceiverString),
		kernelMethod("toLowerCase", ReceiverString),
		method("toLocaleLowerCase", ReceiverString),
		kernelMethod("toUpperCase", ReceiverString),
		method("toLocaleUpperCase", ReceiverString),
		kernelMethod("trim", ReceiverString),
		kernelMethod("trimStart", ReceiverString),
		kernelMethod("trimEnd", ReceiverString),
		kernelMethod("repeat", ReceiverString),
		method("concat", ReceiverString, ReceiverArray),
		kernelMethod("padStart", ReceiverString),
		kernelMethod("padEnd", ReceiverString),
		method("match", ReceiverString),
		kernelMethod("localeCompare", ReceiverString),
		method("test", ReceiverRegExp),
		// ---- Array.prototype ----
		method("push", ReceiverArray),
		method("pop", ReceiverArray),
		method("shift", ReceiverArray),
		method("unshift", ReceiverArray),
		method("join", ReceiverArray),
		method("reverse", ReceiverArray),
		method("forEach", ReceiverArray, ReceiverMap, ReceiverSet),
		method("map", ReceiverArray),
		method("filter", ReceiverArray),
		method("some", ReceiverArray),
		method("every", ReceiverArray),
		method("find", ReceiverArray),
		method("findIndex", ReceiverArray),
		method("findLast", ReceiverArray),
		method("findLastIndex", ReceiverArray),
		method("reduce", ReceiverArray),
		method("reduceRight", ReceiverArray),
		method("sort", ReceiverArray),
		method("fill", ReceiverArray),
		method("copyWithin", ReceiverArray),
		method("splice", ReceiverArray),
		method("flat", ReceiverArray),
		method("flatMap", ReceiverArray),
		// ---- Number.prototype ----
		method("toFixed", ReceiverNumber),
		method("toLocaleString", ReceiverNumber),
		// ---- Object.prototype ----
		method("hasOwnProperty", ReceiverObject),
		method("propertyIsEnumerable", ReceiverObject),
		method("toString", ReceiverObject, ReceiverArray, ReceiverFunction, ReceiverMap, ReceiverSet),
		method("valueOf", ReceiverObject, ReceiverArray, ReceiverMap, ReceiverSet),
		// Object static methods are namespace members below; fromEntries is
		// also reachable as an Object member. It is not dispatched as an
		// instance method, so it stays out of the runtime catalog.
		func() Entry {
			e := method("fromEntries", ReceiverObject)
			e.OmitFromCatalog = true
			e.Notes = "Object static method; not dispatched via builtinMember"
			return e
		}(),
		// ---- Function.prototype ----
		method("call", ReceiverFunction),
		method("apply", ReceiverFunction),
		method("bind", ReceiverFunction),
		// ---- Promise.prototype ----
		method("then", ReceiverPromise),
		method("catch", ReceiverPromise),
		method("finally", ReceiverPromise),
		// ---- Map.prototype / Set.prototype / WeakMap.prototype ----
		method("get", ReceiverMap, ReceiverWeakMap),
		method("set", ReceiverMap, ReceiverWeakMap),
		method("has", ReceiverMap, ReceiverSet, ReceiverWeakMap),
		method("delete", ReceiverMap, ReceiverSet, ReceiverWeakMap),
		method("add", ReceiverSet),
		method("clear", ReceiverMap, ReceiverSet),
		method("keys", ReceiverMap, ReceiverSet),
		method("values", ReceiverMap, ReceiverSet),
		method("entries", ReceiverMap, ReceiverSet),
		// ---- Host-served style surface (Pi theme proxy) ----
		hostMethod("fg"),
		hostMethod("bg"),
		hostMethod("bold"),
		hostMethod("italic"),
		hostMethod("underline"),
		hostMethod("inverse"),
		hostMethod("strikethrough"),
		hostMethod("style"),
		hostMethod("getFgAnsi"),
		hostMethod("getBgAnsi"),
		// ---- Host-served TUI surface (Pi custom-overlay factory) ----
		hostMethod("requestRender"),
		// ---- Node event-target surface ----
		hostMethod("addEventListener"),
		hostMethod("removeEventListener"),
		// ---- node:child_process surface ----
		hostMethod("kill"),
		hostMethod("end"),
		// ---- Date.prototype members served by the runtime Date object ----
		intrinsicMethod("getTime"),
		intrinsicMethod("toISOString"),
		intrinsicMethod("toLocaleDateString"),
		intrinsicMethod("toLocaleTimeString"),
		intrinsicMethod("toTimeString"),
		intrinsicMethod("getFullYear"),
		intrinsicMethod("getMonth"),
		intrinsicMethod("getDate"),
		intrinsicMethod("getDay"),
		intrinsicMethod("getHours"),
		intrinsicMethod("getMinutes"),
		intrinsicMethod("getSeconds"),
		intrinsicMethod("getMilliseconds"),
		intrinsicMethod("setTime"),
		intrinsicMethod("setDate"),
		intrinsicMethod("setHours"),
	)

	// ---- Closed ambient global functions (runtime helpers) ----
	entries = append(entries,
		globalFunction("setTimeout", true),
		globalFunction("setInterval", true),
		globalFunction("clearTimeout", true),
		globalFunction("clearInterval", true),
		globalFunction("createCancellationToken", true),
		globalFunction("cancelToken", true),
		globalFunction("tokenCancelled", true),
		globalFunction("awaitCancellation", true),
		globalFunction("assertNotCancelled", true),
	)

	// ---- Ambient namespaces ----
	entries = append(entries,
		namespace("TS2GO_TIMERS",
			"setTimeout", "setInterval", "clearTimeout", "clearInterval",
			"drain", "pending", "reset", "run")...)
	entries = append(entries, namespaceMember("Date", "now"))
	entries = append(entries,
		namespace("TS2GO_CONFORMANCE",
			"match", "flags", "utc", "fromMillis", "keys",
			"utf16Length", "utf16At", "utf16CodeUnitAt",
			"utf16FromGo", "utf16ToGo", "utf16FromUnits", "utf16Ensemble")...)
	entries = append(entries,
		namespace("TS2GO_CANCELLATION",
			"new", "cancel", "cancelled", "await", "assert")...)
	entries = append(entries,
		namespace("process",
			"env", "platform", "cwd", "exit", "argv", "pid", "version", "execPath",
			// nextTick/setImmediate schedule via the runtime's microtask queue and
			// zero-delay timers; the members lower dynamically against tsgo.Process.
			"nextTick", "setImmediate")...)
	entries = append(entries,
		namespace("Math",
			// Constants defined by Math.
			"PI", "E", "LN10", "LN2",
			"LOG10E", "LOG2E", "SQRT1_2", "SQRT2",
			// Methods implemented in runtime/tsgo/globals.go.
			"abs", "ceil", "exp", "floor", "log", "max",
			"min", "pow", "random", "round", "sqrt", "trunc")...)
	entries = append(entries, namespace("JSON", "parse", "stringify")...)
	entries = append(entries, namespace("Array", "isArray", "from")...)
	entries = append(entries, namespace("String", "fromCharCode", "raw")...)
	entries = append(entries, namespace("console", "log", "error", "warn", "info")...)
	entries = append(entries,
		namespace("Promise", "resolve", "reject", "all", "race", "allSettled", "any")...)
	entries = append(entries,
		namespace("Object", "fromEntries", "entries", "keys", "values", "hasOwn")...)
	entries = append(entries,
		namespace("Number",
			"isNaN", "isInteger", "isFinite", "isSafeInteger",
			"parseInt", "parseFloat",
			"MAX_SAFE_INTEGER", "MIN_SAFE_INTEGER",
			"POSITIVE_INFINITY", "NEGATIVE_INFINITY", "NaN",
			"EPSILON", "MAX_VALUE", "MIN_VALUE")...)
	entries = append(entries, Entry{Kind: KindNamespaceMember, Global: "Boolean", Tier: TierRuntime,
		Notes: "Boolean exposes no static members"})

	// ---- Shape-independent lowerings for the emitter ----
	// TS2GO_* namespaces route through the runtime-helper gate.
	for i := range entries {
		switch entries[i].Global {
		case "TS2GO_TIMERS", "TS2GO_CONFORMANCE", "TS2GO_CANCELLATION":
			entries[i].Helper = true
		}
	}
	// Math methods and the simple statics lower 1:1 to runtime functions.
	mathLower := map[string]string{
		"abs": "tsgo.MathAbs", "ceil": "tsgo.MathCeil", "exp": "tsgo.MathExp",
		"floor": "tsgo.MathFloor", "log": "tsgo.MathLog", "max": "tsgo.MathMax",
		"min": "tsgo.MathMin", "pow": "tsgo.MathPow", "random": "tsgo.MathRandom",
		"round": "tsgo.MathRound", "sqrt": "tsgo.MathSqrt", "trunc": "tsgo.MathTrunc",
	}
	for i := range entries {
		e := &entries[i]
		if e.Kind != KindNamespaceMember {
			continue
		}
		if e.Global == "Math" {
			if lower, ok := mathLower[e.Member]; ok {
				e.Lower = lower
			}
			continue
		}
		switch {
		case e.Global == "console" && e.Member == "error":
			e.Lower = "tsgo.ConsoleError"
		case e.Global == "console" && e.Member == "warn":
			e.Lower = "tsgo.ConsoleWarn"
		case e.Global == "console" && e.Member == "info":
			e.Lower = "tsgo.ConsoleInfo"
		case e.Global == "console" && e.Member == "log":
			e.Lower = "tsgo.Print"
		case e.Global == "Object" && e.Member == "fromEntries":
			e.Lower = "tsgo.ObjectFromEntries"
		case e.Global == "Object" && e.Member == "entries":
			e.Lower = "tsgo.ObjectEntries"
		case e.Global == "Object" && e.Member == "keys":
			e.Lower = "tsgo.ObjectKeys"
		case e.Global == "Object" && e.Member == "values":
			e.Lower = "tsgo.ObjectValues"
		case e.Global == "Object" && e.Member == "hasOwn":
			e.Lower = "tsgo.ObjectHasOwn"
		case e.Global == "String" && e.Member == "fromCharCode":
			e.Lower = "tsgo.StringFromCharCode"
		case e.Global == "String" && e.Member == "raw":
			e.Lower = "tsgo.StringRaw"
		case e.Global == "Promise" && e.Member == "reject":
			// Shape-independent single-argument passthrough. (Promise.all is
			// deliberately shape-dependent: chain batches and array literals get
			// dedicated lowerings, so it keeps its emitter logic.)
			e.Lower = "tsgo.PromiseReject"
		case e.Global == "Promise" && e.Member == "race":
			e.Lower = "tsgo.PromiseRace"
		case e.Global == "Number":
			switch e.Member {
			case "isNaN":
				e.Lower = "tsgo.NumberIsNaN"
			case "isInteger":
				e.Lower = "tsgo.NumberIsInteger"
			case "isFinite":
				e.Lower = "tsgo.NumberIsFinite"
			case "isSafeInteger":
				e.Lower = "tsgo.NumberIsSafeInteger"
			case "parseInt":
				e.Lower = "tsgo.NumberParseInt"
			case "parseFloat":
				e.Lower = "tsgo.NumberParseFloat"
			}
		}
	}
}

// Lookup finds the table entry for a namespace member (e.g. Math.abs).
func Lookup(global, member string) (Entry, bool) {
	for _, e := range entries {
		if e.Kind == KindNamespaceMember && e.Global == global && e.Member == member {
			return e, true
		}
	}
	return Entry{}, false
}

// LookupMethod finds the prototype-method entry for an instance member owned by
// the given receiver family (e.g. LookupMethod("toUpperCase", ReceiverString)).
// It is the authority the emitter's static call sites consult for an entry's
// Fallback classification (criterion C4): a FallbackFailClosed member must be
// lowered to a fail-closed kernel at a shape-proven site and never silently
// retried through the dynamic CallMethod ABI.
func LookupMethod(member string, receiver Receiver) (Entry, bool) {
	for _, e := range entries {
		if e.Kind != KindMethod || e.Member != member {
			continue
		}
		for _, r := range e.Receivers {
			if r == receiver {
				return e, true
			}
		}
	}
	return Entry{}, false
}

// constructorLower maps the runtime constructor globals lowered by `new X(...)`
// to their runtime function. This is the single authority for the emitter's
// newExpr constructor dispatch (criterion 22): the emitter consults
// ConstructorLower instead of carrying a bespoke switch, so the emitter holds
// no global-name knowledge for these constructors. User-defined classes are NOT
// here — their constructors lower through the <class>__ctor convention.
var constructorLower = map[string]string{
	"Date":    "tsgo.NewDate",
	"Map":     "tsgo.NewMap",
	"Set":     "tsgo.NewSet",
	"WeakMap": "tsgo.NewWeakMap",
	"Promise": "tsgo.NewPromise",
	"URL":     "tsgo.NewURL",
	"RegExp":  "tsgo.NewRegExp",
	"Array":   "tsgo.NewArrayFromLength",
}

// ConstructorLower returns the runtime function for a `new X(...)` constructor
// global (e.g. "Map" -> "tsgo.NewMap"), and whether it is a runtime constructor
// (as opposed to a user-defined class, which is not in this map).
func ConstructorLower(name string) (string, bool) {
	lower, ok := constructorLower[name]
	return lower, ok
}

// memberLower maps a namespace member READ (object.member used as a value,
// not called) to the Go expression the emitter should produce. This is the
// single authority for the emitter's member()-read dispatch for the
// shape-independent namespace constants and function references (criterion 22):
// the emitter consults MemberLower instead of carrying a bespoke switch, so it
// holds no global-name knowledge for these reads. Method CALLS lower through the
// per-entry Lower field (see the shape-independent lowering loop); this map only
// covers reads. Shape-dependent reads (JSON.parse/Array.isArray/Promise.resolve
// as function values) keep dedicated emitter logic.
var memberLower = map[string]string{
	// Math constants.
	"Math.PI":      "tsgo.MathPI",
	"Math.E":       "tsgo.MathE",
	"Math.LN10":    "tsgo.MathLN10",
	"Math.LN2":     "tsgo.MathLN2",
	"Math.LOG10E":  "tsgo.MathLOG10E",
	"Math.LOG2E":   "tsgo.MathLOG2E",
	"Math.SQRT1_2": "tsgo.MathSQRT1_2",
	"Math.SQRT2":   "tsgo.MathSQRT2",
	// Math methods read as function values.
	"Math.abs":    "tsgo.Native(tsgo.MathAbs)",
	"Math.ceil":   "tsgo.Native(tsgo.MathCeil)",
	"Math.exp":    "tsgo.Native(tsgo.MathExp)",
	"Math.floor":  "tsgo.Native(tsgo.MathFloor)",
	"Math.log":    "tsgo.Native(tsgo.MathLog)",
	"Math.max":    "tsgo.Native(tsgo.MathMax)",
	"Math.min":    "tsgo.Native(tsgo.MathMin)",
	"Math.pow":    "tsgo.Native(tsgo.MathPow)",
	"Math.random": "tsgo.Native(tsgo.MathRandom)",
	"Math.round":  "tsgo.Native(tsgo.MathRound)",
	"Math.sqrt":   "tsgo.Native(tsgo.MathSqrt)",
	// JSON / Array / Promise function references.
	"JSON.parse":      "tsgo.Native(tsgo.JSONParseValueFunc)",
	"JSON.stringify":  "tsgo.Native(tsgo.JSONStringifyFunc)",
	"Array.isArray":   "tsgo.Native(tsgo.ArrayIsArrayFunc)",
	"Promise.resolve": "tsgo.Native(tsgo.PromiseResolveFunc)",
	"Promise.reject":  "tsgo.Native(tsgo.PromiseRejectFunc)",
	// console printers.
	"console.log":   "tsgo.Native(tsgo.Print)",
	"console.error": "tsgo.Native(tsgo.ConsoleError)",
	"console.warn":  "tsgo.Native(tsgo.ConsoleWarn)",
	"console.info":  "tsgo.Native(tsgo.ConsoleInfo)",
	// String statics.
	"String.fromCharCode": "tsgo.Native(tsgo.StringFromCharCode)",
	"String.raw":          "tsgo.Native(tsgo.StringRaw)",
	// Number constants.
	"Number.MAX_SAFE_INTEGER":  "tsgo.Number(9007199254740991)",
	"Number.MIN_SAFE_INTEGER":  "tsgo.Number(-9007199254740991)",
	"Number.POSITIVE_INFINITY": "tsgo.Infinity",
	"Number.NEGATIVE_INFINITY": "tsgo.NegativeInfinity",
	"Number.NaN":               "tsgo.NaN",
	"Number.EPSILON":           "tsgo.NumberEpsilon",
	"Number.MAX_VALUE":         "tsgo.NumberMaxValue",
	"Number.MIN_VALUE":         "tsgo.NumberMinValue",
	// Object statics.
	"Object.fromEntries": "tsgo.Native(tsgo.ObjectFromEntries)",
	"Object.entries":     "tsgo.Native(tsgo.ObjectEntries)",
	"Object.keys":        "tsgo.Native(tsgo.ObjectKeys)",
	"Object.values":      "tsgo.Native(tsgo.ObjectValues)",
}

// MemberLower returns the Go expression for a namespace member read (e.g.
// "Math.PI" -> "tsgo.MathPI", "Math.abs" -> "tsgo.Native(tsgo.MathAbs)"), and
// whether the read is shape-independent (present in the map).
func MemberLower(global, member string) (string, bool) {
	lower, ok := memberLower[global+"."+member]
	return lower, ok
}

// globalLower maps an ambient global identifier reference (a bare name used as a
// value) to the Go expression the emitter should produce. This is the single
// authority for the emitter's identifier() global-name dispatch (criterion 22):
// the emitter consults GlobalLower instead of carrying a bespoke switch, so it
// holds no global-name knowledge for these references. Constants (undefined,
// NaN, Infinity), ambient namespaces (Math, JSON, Date, process, the TS2GO_*
// helper namespaces, Boolean, Error), and the global function references
// (parseInt/parseFloat/isNaN/isFinite wrapped as tsgo.Native) are all here.
var globalLower = map[string]string{
	"undefined":          "tsgo.Undefined",
	"TS2GO_TIMERS":       "tsgo.Timers",
	"Date":               "tsgo.Date",
	"TS2GO_CONFORMANCE":  "tsgo.Conformance",
	"TS2GO_CANCELLATION": "tsgo.Cancellation",
	"NaN":                "tsgo.NaN",
	"Infinity":           "tsgo.Infinity",
	"Boolean":            "tsgo.Boolean",
	"Error":              "tsgo.ErrorCtor",
	"process":            "tsgo.Process",
	"parseInt":           "tsgo.Native(tsgo.GlobalParseInt)",
	"parseFloat":         "tsgo.Native(tsgo.GlobalParseFloat)",
	"isNaN":              "tsgo.Native(tsgo.GlobalIsNaN)",
	"isFinite":           "tsgo.Native(tsgo.GlobalIsFinite)",
	"Math":               "tsgo.Math",
	"JSON":               "tsgo.JSON",
}

// GlobalLower returns the Go expression for an ambient global identifier
// reference (e.g. "Math" -> "tsgo.Math", "parseInt" ->
// "tsgo.Native(tsgo.GlobalParseInt)"), and whether the name is an ambient global
// (present in the map). User-defined identifiers are not in this map.
func GlobalLower(name string) (string, bool) {
	lower, ok := globalLower[name]
	return lower, ok
}

// unsafeMembers is the fail-closed blocklist of property reads with no
// conformant lowering on any receiver.
var unsafeMembers = map[string]bool{
	"prototype": true, "constructor": true, "__proto__": true,
}

// IsUnsafeMember reports whether name is blocked on every receiver.
func IsUnsafeMember(name string) bool { return unsafeMembers[name] }

// Entries returns all admitted surfaces in deterministic order.
func Entries() []Entry {
	out := make([]Entry, len(entries))
	copy(out, entries)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		if a.Global != b.Global {
			return a.Global < b.Global
		}
		return a.Member < b.Member
	})
	return out
}

// Receivers returns the intrinsic families that implement name.
func Receivers(name string) []Receiver {
	for _, e := range entries {
		if e.Kind == KindMethod && e.Member == name {
			return append([]Receiver(nil), e.Receivers...)
		}
	}
	return nil
}

// Supported reports whether name has a conformant runtime implementation.
func Supported(name string) bool {
	for _, e := range entries {
		if e.Kind == KindMethod && e.Member == name {
			return true
		}
	}
	return false
}

// Classify infers an intrinsic family from a TypeScript type rendering.
func Classify(typeText string) Receiver {
	t := strings.ToLower(typeText)
	switch {
	case strings.Contains(t, "regexp"):
		return ReceiverRegExp
	case t == "weakmap" || strings.HasPrefix(t, "weakmap<"):
		return ReceiverWeakMap
	case t == "map" || strings.HasPrefix(t, "map<"):
		return ReceiverMap
	case t == "set" || strings.HasPrefix(t, "set<"):
		return ReceiverSet
	case strings.Contains(t, "number"):
		return ReceiverNumber
	case strings.Contains(t, "promise") || strings.Contains(t, "thenable"):
		return ReceiverPromise
	case strings.Contains(t, "string"):
		return ReceiverString
	case strings.Contains(t, "array<") || strings.Contains(t, "readonlyarray<") || strings.HasSuffix(t, "[]"):
		return ReceiverArray
	case strings.Contains(t, "=>") || strings.Contains(t, "function"):
		return ReceiverFunction
	case strings.Contains(t, "object") || strings.Contains(t, "record<"):
		return ReceiverObject
	default:
		return ReceiverUnknown
	}
}

// Allows reports whether name may be accessed on a value of the given type.
// Unknown (user-defined or untyped) receivers may use any catalogued method;
// unknown method names are always rejected.
func Allows(typeText, name string) bool {
	receivers := Receivers(name)
	if len(receivers) == 0 {
		return false
	}
	class := Classify(typeText)
	if class == ReceiverUnknown {
		return true
	}
	for _, r := range receivers {
		if r == class || r == ReceiverObject {
			return true
		}
	}
	return false
}

// GlobalSupported reports whether name names a compiler-visible helper
// (ambient global function or ambient namespace).
func GlobalSupported(name string) bool {
	for _, e := range entries {
		if e.Global == name && e.Kind != KindMethod {
			return true
		}
	}
	return false
}

// IsNamespace reports whether name is an ambient namespace global.
func IsNamespace(name string) bool {
	for _, e := range entries {
		if e.Kind == KindNamespaceMember && e.Global == name {
			return true
		}
	}
	return false
}

// IsHelperNamespace reports whether name is an ambient namespace whose
// receivers route through the runtime-helper gate (TS2GO_* namespaces).
func IsHelperNamespace(name string) bool {
	for _, e := range entries {
		if e.Kind == KindNamespaceMember && e.Global == name && e.Helper {
			return true
		}
	}
	return false
}

// IsClosedHelper reports whether name is a runtime helper with no conformant
// object semantics (direct calls only).
func IsClosedHelper(name string) bool {
	for _, e := range entries {
		if e.Kind == KindGlobalFunction && e.Global == name && e.Closed {
			return true
		}
	}
	return false
}

// GlobalNamespaceMember reports whether member is allowed on namespace ns.
func GlobalNamespaceMember(ns, member string) bool {
	for _, e := range entries {
		if e.Kind == KindNamespaceMember && e.Global == ns && e.Member == member {
			return true
		}
	}
	return false
}

// GlobalNames returns the catalogued global helper names in deterministic
// order.
func GlobalNames() []string {
	seen := map[string]bool{}
	var out []string
	for _, e := range entries {
		if e.Kind == KindMethod || seen[e.Global] || e.Global == "" {
			continue
		}
		seen[e.Global] = true
		out = append(out, e.Global)
	}
	sort.Strings(out)
	return out
}

// NamespaceMembers returns a copy of the member allowlist for ns.
func NamespaceMembers(ns string) []string {
	var out []string
	for _, e := range entries {
		if e.Kind == KindNamespaceMember && e.Global == ns && e.Member != "" {
			out = append(out, e.Member)
		}
	}
	sort.Strings(out)
	return out
}

// FunctionPrototypeMembers are Function.prototype methods. They are legal on
// real function values but must be rejected on ambient-namespace receivers.
func FunctionPrototypeMembers() []string {
	return []string{"call", "apply", "bind"}
}

// CatalogFamilies are the runtime dispatch families exposed by the generated
// runtime catalog, in deterministic order.
var CatalogFamilies = []string{"string", "array", "function", "object", "number", "promise"}

// Catalog returns the generated runtime method catalog: for each dispatch
// family, the prototype-surface methods owned by that family plus the
// Object.prototype defaults every family receives.
func Catalog() map[string][]string {
	catalog := map[string][]string{}
	for _, family := range CatalogFamilies {
		catalog[family] = append([]string(nil), objectPrototypeDefaults...)
	}
	for _, e := range entries {
		if e.Kind != KindMethod || e.Surface != SurfacePrototype || e.OmitFromCatalog {
			continue
		}
		for _, r := range e.Receivers {
			name, ok := r.RuntimeName()
			if !ok {
				continue
			}
			catalog[name] = append(catalog[name], e.Member)
		}
	}
	for family := range catalog {
		seen := make(map[string]bool, len(catalog[family]))
		deduped := catalog[family][:0]
		for _, m := range catalog[family] {
			if !seen[m] {
				seen[m] = true
				deduped = append(deduped, m)
			}
		}
		sort.Strings(deduped)
		catalog[family] = deduped
	}
	return catalog
}
