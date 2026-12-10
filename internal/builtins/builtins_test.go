package builtins

import (
	"slices"
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func TestAllows(t *testing.T) {
	if !Allows("string", "slice") {
		t.Fatal("string.slice should be allowed")
	}
	if !Allows("string[]", "slice") {
		t.Fatal("array slice should be allowed")
	}
	if !Allows("function", "call") {
		t.Fatal("function.call should be allowed")
	}
	if !Allows("Promise<string>", "then") {
		t.Fatal("promise then should be allowed")
	}
	if !Allows("Map<string, number>", "forEach") {
		t.Fatal("map forEach should be allowed")
	}
	if !Allows("Set<string>", "forEach") {
		t.Fatal("set forEach should be allowed")
	}
	if !Allows("MyClass", "slice") {
		t.Fatal("unknown receiver should use the catalogued method surface")
	}
	if Allows("number", "slice") {
		t.Fatal("number should not receive array methods")
	}
	if Allows("RegExp", "forEach") {
		t.Fatal("regexp should not receive iteration methods")
	}
	if Allows("object", "toStringXYZ") {
		t.Fatal("uncatalogued method should fail closed")
	}
}

func TestClassify(t *testing.T) {
	for _, tc := range []struct {
		text string
		want Receiver
	}{
		{"string", ReceiverString},
		// NOTE: array type text whose element type contains another family's
		// name ("Array<string>", "string[]", "ReadonlyArray<number>")
		// classifies by the element type because the string/number checks
		// precede the array check. This ordering is preserved verbatim from
		// the original jsapi.Classify; it is unreachable for method-call
		// receivers in practice (expression receivers carry empty TypeText →
		// ReceiverUnknown → catalogued methods allowed).
		{"Array<string>", ReceiverString},
		{"Array<number>", ReceiverNumber},
		{"number", ReceiverNumber},
		{"boolean", ReceiverUnknown},
		{"object", ReceiverObject},
		{"Record<string, number>", ReceiverNumber}, // number check precedes string/object (inherited ordering)
		{"RegExp", ReceiverRegExp},
		{"Map<string, number>", ReceiverMap},
		{"Set<string>", ReceiverSet},
		{"WeakMap<object, string>", ReceiverWeakMap},
		{"Promise<string>", ReceiverPromise},
		{"MyClass", ReceiverUnknown},
		{"MyFunction", ReceiverFunction},
	} {
		if got := Classify(tc.text); got != tc.want {
			t.Fatalf("Classify(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}

func TestGlobals(t *testing.T) {
	for _, name := range []string{
		"setTimeout", "setInterval", "clearTimeout", "clearInterval",
		"createCancellationToken", "cancelToken", "tokenCancelled",
		"awaitCancellation", "assertNotCancelled",
	} {
		if !GlobalSupported(name) {
			t.Fatalf("%s should be supported", name)
		}
		if !IsClosedHelper(name) {
			t.Fatalf("%s should be a closed helper", name)
		}
	}
	for _, name := range []string{"eval", "globalThis", "Reflect", "Proxy", "WeakRef", "FinalizationRegistry"} {
		if GlobalSupported(name) {
			t.Fatalf("%s should fail closed", name)
		}
	}
	// Ambient namespaces.
	for _, ns := range []string{"TS2GO_TIMERS", "Date", "TS2GO_CONFORMANCE", "TS2GO_CANCELLATION", "process", "Math", "JSON", "Array", "String", "console", "Promise", "Number", "Boolean", "Object"} {
		if !IsNamespace(ns) {
			t.Fatalf("namespace %s should be recognized", ns)
		}
	}
	for _, ns := range []string{"TS2GO_TIMERS", "TS2GO_CONFORMANCE", "TS2GO_CANCELLATION"} {
		if !IsHelperNamespace(ns) {
			t.Fatalf("helper namespace %s should be marked", ns)
		}
		if IsHelperNamespace("Math") {
			t.Fatal("Math is not a helper namespace")
		}
	}
	if !GlobalNamespaceMember("TS2GO_TIMERS", "pending") {
		t.Fatal("TS2GO_TIMERS.pending should be supported")
	}
	if !GlobalNamespaceMember("process", "execPath") {
		t.Fatal("process.execPath should be supported")
	}
	if !GlobalNamespaceMember("Date", "now") {
		t.Fatal("Date.now should be supported")
	}
	if GlobalNamespaceMember("Math", "sin") {
		t.Fatal("Math.sin should fail closed")
	}
	if GlobalNamespaceMember("process", "execSync") {
		t.Fatal("process.execSync should fail closed")
	}
	if GlobalNamespaceMember("Date", "parse") {
		t.Fatal("Date.parse should fail closed")
	}
	if got := NamespaceMembers("TS2GO_CONFORMANCE"); !slices.Contains(got, "utf16Ensemble") {
		t.Fatalf("conformance members = %v", got)
	}
	if !GlobalSupported("Date") || !GlobalSupported("process") {
		t.Fatal("ambient namespace globals should be supported")
	}
}

func TestFunctionPrototypeMembers(t *testing.T) {
	if !slices.Contains(FunctionPrototypeMembers(), "call") {
		t.Fatal("call should be a function prototype member")
	}
	if !slices.Contains(FunctionPrototypeMembers(), "apply") {
		t.Fatal("apply should be a function prototype member")
	}
	if !slices.Contains(FunctionPrototypeMembers(), "bind") {
		t.Fatal("bind should be a function prototype member")
	}
}

func TestUnsafeMembers(t *testing.T) {
	for _, name := range []string{"prototype", "constructor", "__proto__"} {
		if !IsUnsafeMember(name) {
			t.Fatalf("%s should be unsafe", name)
		}
	}
	if IsUnsafeMember("toString") {
		t.Fatal("toString is catalogued")
	}
}

// TestConstructorLower checks the runtime-constructor lowering authority used by
// the emitter's newExpr dispatch (criterion 22): every runtime constructor maps
// to its runtime function, and user-defined / unknown names are not in the map.
func TestConstructorLower(t *testing.T) {
	for name, want := range map[string]string{
		"Date":    "tsgo.NewDate",
		"Map":     "tsgo.NewMap",
		"Set":     "tsgo.NewSet",
		"WeakMap": "tsgo.NewWeakMap",
		"Promise": "tsgo.NewPromise",
		"URL":     "tsgo.NewURL",
		"RegExp":  "tsgo.NewRegExp",
		"Array":   "tsgo.NewArrayFromLength",
	} {
		got, ok := ConstructorLower(name)
		if !ok || got != want {
			t.Fatalf("ConstructorLower(%q) = %q, %v; want %q, true", name, got, ok, want)
		}
	}
	for _, name := range []string{"MyClass", "Object", "Function", ""} {
		if _, ok := ConstructorLower(name); ok {
			t.Fatalf("ConstructorLower(%q) should not be a runtime constructor", name)
		}
	}
}

// TestMemberLower checks the namespace member-read lowering authority used by
// the emitter's member() dispatch (criterion 22): the shape-independent Math
// constants and method function values map to their Go expressions, and unknown
// or shape-dependent reads are not in the map.
func TestMemberLower(t *testing.T) {
	for key, want := range map[[2]string]string{
		{"Math", "PI"}:         "tsgo.MathPI",
		{"Math", "E"}:          "tsgo.MathE",
		{"Math", "SQRT2"}:      "tsgo.MathSQRT2",
		{"Math", "abs"}:        "tsgo.Native(tsgo.MathAbs)",
		{"Math", "floor"}:      "tsgo.Native(tsgo.MathFloor)",
		{"Math", "sqrt"}:       "tsgo.Native(tsgo.MathSqrt)",
		{"Math", "random"}:     "tsgo.Native(tsgo.MathRandom)",
		{"JSON", "parse"}:      "tsgo.Native(tsgo.JSONParseValueFunc)",
		{"JSON", "stringify"}:  "tsgo.Native(tsgo.JSONStringifyFunc)",
		{"Array", "isArray"}:   "tsgo.Native(tsgo.ArrayIsArrayFunc)",
		{"Promise", "resolve"}: "tsgo.Native(tsgo.PromiseResolveFunc)",
		{"console", "log"}:     "tsgo.Native(tsgo.Print)",
		{"String", "raw"}:      "tsgo.Native(tsgo.StringRaw)",
		{"Number", "NaN"}:      "tsgo.NaN",
		{"Object", "keys"}:     "tsgo.Native(tsgo.ObjectKeys)",
	} {
		got, ok := MemberLower(key[0], key[1])
		if !ok || got != want {
			t.Fatalf("MemberLower(%q, %q) = %q, %v; want %q, true", key[0], key[1], got, ok, want)
		}
	}
	// Unknown / non-namespace reads are not in the map.
	for _, key := range [][2]string{
		{"Math", "nosuch"}, {"console", "nosuch"}, {"Object", "nosuch"},
	} {
		if _, ok := MemberLower(key[0], key[1]); ok {
			t.Fatalf("MemberLower(%q, %q) should not be shape-independent", key[0], key[1])
		}
	}
}

// TestGlobalLower checks that ambient global identifier references lower to the
// expected Go expressions via the table (criterion 22) and that user-defined
// names are not in the map.
func TestGlobalLower(t *testing.T) {
	for name, want := range map[string]string{
		"undefined":          "tsgo.Undefined",
		"TS2GO_TIMERS":       "tsgo.Timers",
		"Date":               "tsgo.Date",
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
		"TS2GO_CONFORMANCE":  "tsgo.Conformance",
		"TS2GO_CANCELLATION": "tsgo.Cancellation",
	} {
		got, ok := GlobalLower(name)
		if !ok || got != want {
			t.Fatalf("GlobalLower(%q) = %q, %v; want %q, true", name, got, ok, want)
		}
	}
	// User-defined identifiers are not ambient globals.
	for _, name := range []string{"foo", "Bar", "myVar"} {
		if _, ok := GlobalLower(name); ok {
			t.Fatalf("GlobalLower(%q) should not be an ambient global", name)
		}
	}
}

// TestGeneratedCatalogInSyncWithTable checks that the generated runtime
// catalog (runtime/tsgo/catalog.go) is in sync with the table: it fails if
// the table changed without regenerating the catalog file.
func TestGeneratedCatalogInSyncWithTable(t *testing.T) {
	catalog := tsgo.SupportedMethods()
	if len(catalog) == 0 {
		t.Fatal("runtime catalog is empty")
	}
	got := Catalog()
	if len(got) != len(catalog) {
		t.Fatalf("catalog families: runtime has %d, table has %d", len(catalog), len(got))
	}
	for family, want := range catalog {
		have := got[family]
		if len(have) != len(want) {
			t.Fatalf("catalog[%s]: runtime has %d methods, table has %d", family, len(want), len(have))
		}
		for i := range want {
			if have[i] != want[i] {
				t.Fatalf("catalog[%s][%d]: runtime has %q, table has %q", family, i, want[i], have[i])
			}
		}
	}
}

// TestCataloguedMethodsHaveRuntimeImplementations checks every prototype-surface
// table method is present in the runtime catalog under each of its dispatch
// families.
func TestCataloguedMethodsHaveRuntimeImplementations(t *testing.T) {
	catalog := tsgo.SupportedMethods()
	for _, e := range Entries() {
		if e.Kind != KindMethod || e.Surface != SurfacePrototype || e.OmitFromCatalog {
			continue
		}
		for _, r := range e.Receivers {
			family, ok := r.RuntimeName()
			if !ok {
				continue
			}
			members := catalog[family]
			found := false
			for _, m := range members {
				if m == e.Member {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("%s.%s missing from runtime catalog family %q", family, e.Member, family)
			}
		}
	}
}

// TestStringFamilyTierRemap verifies the P3 tier re-map (criterion 12):
// string-only members that lower to a runtime/prim kernel are recorded at
// TierKernel, while members shared with Array (which stay on the dynamic
// tsgo.Array/stringMethod path until the P4 array lowering fully lands) and
// members without a kernel lowering stay TierRuntime. The Tier field is the
// table's declaration of where each surface lowers; this test pins the split so
// a future re-tiering that regresses a kernel-backed member back to TierRuntime
// (or promotes a shared member prematurely) is caught.
func TestStringFamilyTierRemap(t *testing.T) {
	// String-only members with a kernel lowering must be TierKernel.
	kernelBacked := []string{
		"charAt", "charCodeAt", "codePointAt", "substring", "substr",
		"startsWith", "endsWith", "split", "replace", "toLowerCase",
		"toUpperCase", "trim", "trimStart", "trimEnd", "repeat",
		"padStart", "padEnd", "localeCompare",
	}
	for _, member := range kernelBacked {
		e := findMethod(t, member)
		if e.Tier != TierKernel {
			t.Fatalf("string.%s should be TierKernel, got %v", member, e.Tier)
		}
		if !slices.Contains(e.Receivers, ReceiverString) || slices.Contains(e.Receivers, ReceiverArray) {
			t.Fatalf("string.%s should be string-only, got receivers %v", member, e.Receivers)
		}
	}

	// Members shared with Array stay TierRuntime until the P4 array lowering lands.
	shared := []string{"at", "slice", "indexOf", "lastIndexOf", "includes", "concat"}
	for _, member := range shared {
		e := findMethod(t, member)
		if e.Tier != TierRuntime {
			t.Fatalf("string.%s (shared with Array) should be TierRuntime, got %v", member, e.Tier)
		}
		if !slices.Contains(e.Receivers, ReceiverString) || !slices.Contains(e.Receivers, ReceiverArray) {
			t.Fatalf("string.%s should be shared String+Array, got receivers %v", member, e.Receivers)
		}
	}

	// Members without a kernel lowering stay TierRuntime.
	noKernel := []string{"toLocaleLowerCase", "toLocaleUpperCase", "match"}
	for _, member := range noKernel {
		e := findMethod(t, member)
		if e.Tier != TierRuntime {
			t.Fatalf("string.%s (no kernel lowering) should be TierRuntime, got %v", member, e.Tier)
		}
	}
}

// findMethod locates a KindMethod table entry by member name.
func findMethod(t *testing.T, member string) Entry {
	t.Helper()
	for _, e := range Entries() {
		if e.Kind == KindMethod && e.Member == member {
			return e
		}
	}
	t.Fatalf("method %q not found in table", member)
	return Entry{}
}

// TestFallbackClassification pins the Phase-C declared fallback for every
// string/array method entry (C1): kernel-backed string members are
// fail-closed at static sites; everything whose declared tier is dynamic
// dispatch (String/Array-shared members, members without a kernel lowering,
// and all Array methods until D3) stays FallbackDynamic. No string/array
// entry may declare FallbackNone.
func TestFallbackClassification(t *testing.T) {
	for _, e := range Entries() {
		if e.Kind != KindMethod {
			continue
		}
		isStringOrArray := false
		for _, r := range e.Receivers {
			if r == ReceiverString || r == ReceiverArray {
				isStringOrArray = true
			}
		}
		if !isStringOrArray {
			continue
		}
		switch e.Fallback {
		case FallbackDynamic, FallbackFailClosed:
			// valid declared fallbacks for string/array surfaces
		case FallbackNone:
			t.Fatalf("string/array member %q must not declare FallbackNone", e.Member)
		default:
			t.Fatalf("string/array member %q has undeclared fallback %d", e.Member, e.Fallback)
		}
		// Tier/fallback consistency: kernel-backed entries are fail-closed;
		// entries whose only lowering is dynamic dispatch stay dynamic.
		if e.Tier == TierKernel && e.Fallback != FallbackFailClosed {
			t.Fatalf("kernel-backed member %q should be FallbackFailClosed, got %v", e.Member, e.Fallback)
		}
		if e.Tier == TierRuntime && e.Fallback != FallbackDynamic {
			t.Fatalf("runtime-tier member %q should be FallbackDynamic, got %v", e.Member, e.Fallback)
		}
	}

	// Explicit per-member pins: the exact C1 classification.
	failClosed := []string{
		"charAt", "charCodeAt", "codePointAt", "substring", "substr",
		"startsWith", "endsWith", "split", "replace", "toLowerCase",
		"toUpperCase", "trim", "trimStart", "trimEnd", "repeat",
		"padStart", "padEnd", "localeCompare",
	}
	for _, member := range failClosed {
		e := findMethod(t, member)
		if e.Fallback != FallbackFailClosed {
			t.Errorf("string.%s should be FallbackFailClosed, got %v", member, e.Fallback)
		}
	}
	dynamic := []string{
		// String/Array-shared members: array receivers need dynamic dispatch
		// until the D3 array lowering lands.
		"at", "slice", "indexOf", "lastIndexOf", "includes", "concat",
		// String members without a kernel lowering.
		"toLocaleLowerCase", "toLocaleUpperCase", "match",
		// Array methods: declared tier is dynamic dispatch until D3.
		"push", "pop", "shift", "unshift", "join", "reverse", "map", "filter",
		"some", "every", "find", "findIndex", "findLast", "findLastIndex",
		"reduce", "reduceRight", "sort", "fill", "copyWithin", "splice",
		"flat", "flatMap",
	}
	for _, member := range dynamic {
		e := findMethod(t, member)
		if e.Fallback != FallbackDynamic {
			t.Errorf("%s should be FallbackDynamic, got %v", member, e.Fallback)
		}
	}
}
