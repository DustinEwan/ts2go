package jsapi

import "sort"

// GlobalKind identifies how a declared global is reached in emitted code.
type GlobalKind uint8

const (
	// GlobalFunction is a callable ambient global such as setTimeout.
	GlobalFunction GlobalKind = iota
	// GlobalNamespace is an ambient object with a fixed member allowlist.
	GlobalNamespace
)

// Global describes one compiler-visible helper. Names correspond to runtime
// exports or declared namespace values; no dynamic lookup is permitted.
type Global struct {
	Kind    GlobalKind
	Members []string
}

var (
	conformanceMembers = []string{
		"match", "flags", "utc", "fromMillis", "keys",
		"utf16Length", "utf16At", "utf16CodeUnitAt",
		"utf16FromGo", "utf16ToGo", "utf16FromUnits", "utf16Ensemble",
	}
	dateMembers  = []string{"now"}
	timerMembers = []string{
		"setTimeout", "setInterval", "clearTimeout", "clearInterval",
		"drain", "pending", "reset", "run",
	}
	tokenMembers   = []string{"new", "cancel", "cancelled", "await", "assert"}
	processMembers = []string{"env", "platform", "cwd", "exit", "argv", "pid", "version", "execPath"}
)

// globals is the fail-closed catalog of compiler-visible helpers. A global
// absent from this map is rejected with TSG3001 even when a TypeScript lib
// declaration exists.
var globals = map[string]Global{
	"setTimeout":              {Kind: GlobalFunction},
	"setInterval":             {Kind: GlobalFunction},
	"clearTimeout":            {Kind: GlobalFunction},
	"clearInterval":           {Kind: GlobalFunction},
	"createCancellationToken": {Kind: GlobalFunction},
	"cancelToken":             {Kind: GlobalFunction},
	"tokenCancelled":          {Kind: GlobalFunction},
	"awaitCancellation":       {Kind: GlobalFunction},
	"assertNotCancelled":      {Kind: GlobalFunction},
	"TS2GO_TIMERS":            {Kind: GlobalNamespace, Members: timerMembers},
	"Date":                    {Kind: GlobalNamespace, Members: dateMembers},
	"TS2GO_CONFORMANCE":       {Kind: GlobalNamespace, Members: conformanceMembers},
	"TS2GO_CANCELLATION":      {Kind: GlobalNamespace, Members: tokenMembers},
	"process":                 {Kind: GlobalNamespace, Members: processMembers},
}

// GlobalSupported reports whether name names a compiler-visible helper.
func GlobalSupported(name string) bool {
	_, ok := globals[name]
	return ok
}

// GlobalNamespaceMember reports whether member is allowed on namespace ns.
func GlobalNamespaceMember(ns, member string) bool {
	g, ok := globals[ns]
	if !ok || g.Kind != GlobalNamespace {
		return false
	}
	for _, name := range g.Members {
		if name == member {
			return true
		}
	}
	return false
}

// GlobalNames returns the catalogued helper names in deterministic order.
func GlobalNames() []string {
	out := make([]string, 0, len(globals))
	for name := range globals {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// NamespaceMembers returns a copy of the member allowlist for ns.
func NamespaceMembers(ns string) []string {
	g, ok := globals[ns]
	if !ok {
		return nil
	}
	return append([]string(nil), g.Members...)
}
