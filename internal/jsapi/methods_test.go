package jsapi_test

import (
	"sort"
	"testing"

	"github.com/DustinEwan/ts2go/internal/jsapi"
	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func TestMethodCatalogParity(t *testing.T) {
	receiverNames := map[string]jsapi.Receiver{
		"string":   jsapi.ReceiverString,
		"array":    jsapi.ReceiverArray,
		"object":   jsapi.ReceiverObject,
		"number":   jsapi.ReceiverNumber,
		"function": jsapi.ReceiverFunction,
		"promise":  jsapi.ReceiverPromise,
	}

	runtimeNames := map[string]bool{}
	for receiver, expected := range receiverNames {
		for _, name := range tsgo.SupportedMethods()[receiver] {
			if !jsapi.Supported(name) {
				t.Errorf("runtime %s.%s is missing from jsapi catalog", receiver, name)
				continue
			}
			found := false
			for _, r := range jsapi.Receivers(name) {
				if r == expected || r == jsapi.ReceiverObject {
					found = true
				}
			}
			if !found {
				t.Errorf("jsapi catalog does not allow runtime %s.%s", receiver, name)
			}
			runtimeNames[name] = true
		}
	}

	for _, name := range cataloguedMethods() {
		if !runtimeNames[name] {
			t.Errorf("jsapi method %s has no runtime implementation", name)
		}
	}
}

func cataloguedMethods() []string {
	all := []string{
		"charAt", "charCodeAt", "codePointAt", "at", "slice", "substring", "substr",
		"indexOf", "lastIndexOf", "includes", "startsWith", "endsWith", "split",
		"replace", "toLowerCase", "toLocaleLowerCase", "toUpperCase",
		"toLocaleUpperCase", "trim", "trimStart", "trimEnd", "repeat", "concat",
		"padStart", "padEnd", "push", "pop", "shift", "unshift", "join", "reverse",
		"forEach", "map", "filter", "some", "every", "find", "findIndex",
		"findLast", "findLastIndex", "reduce", "reduceRight", "sort", "fill",
		"copyWithin", "splice", "flat", "flatMap", "hasOwnProperty",
		"propertyIsEnumerable", "match", "toFixed", "toLocaleString",
		"toString", "valueOf", "call", "apply", "bind",
		"then", "catch", "finally",
	}
	sort.Strings(all)
	return all
}

func TestAllowsRejectsUnknownAndWrongReceiver(t *testing.T) {
	if jsapi.Allows("string", "push") {
		t.Fatal("string.push should be rejected")
	}
	if jsapi.Allows("string", "myCustomMethod") {
		t.Fatal("unknown method should be rejected")
	}
	if !jsapi.Allows("string", "charAt") || !jsapi.Allows("MyClass", "toString") {
		t.Fatal("supported methods should be allowed")
	}
}

func TestOrdinaryExtensionMethodsCatalogued(t *testing.T) {
	for _, name := range []string{"toFixed", "toLocaleString"} {
		if !jsapi.Supported(name) || !jsapi.Allows("number", name) {
			t.Errorf("number.%s is missing from jsapi catalog", name)
		}
	}
	if !jsapi.Supported("match") || !jsapi.Allows("string", "match") {
		t.Error("string.match is missing from jsapi catalog")
	}
	if jsapi.Allows("number", "match") || jsapi.Allows("string", "toFixed") {
		t.Error("jsapi catalog allows a method on the wrong receiver")
	}
}

func TestGlobalCatalogParity(t *testing.T) {
	for _, name := range jsapi.GlobalNames() {
		if !jsapi.GlobalSupported(name) {
			t.Errorf("catalogued global %q is not supported", name)
		}
	}
	for _, name := range []string{"eval", "require", "globalThis", "Proxy", "Reflect"} {
		if jsapi.GlobalSupported(name) {
			t.Errorf("unsafe global %q is catalogued", name)
		}
	}
	// process is intentionally supported as a limited global: it exposes only
	// the safe Node-compatible surface (env/platform/cwd/exit/argv/pid/version),
	// never require/binding/child_process. Verify the catalog matches that contract.
	if !jsapi.GlobalSupported("process") {
		t.Error("process should be a catalogued global")
	}
	for _, m := range []string{"env", "platform", "cwd", "exit", "argv", "pid", "version"} {
		if !jsapi.GlobalNamespaceMember("process", m) {
			t.Errorf("process.%s should be a supported member", m)
		}
	}
	for _, m := range []string{"binding", "_linkedBinding", "mainModule", "loaded_modules"} {
		if jsapi.GlobalNamespaceMember("process", m) {
			t.Errorf("process.%s must not be exposed", m)
		}
	}
	for _, ns := range []string{"TS2GO_TIMERS", "TS2GO_CONFORMANCE", "TS2GO_CANCELLATION"} {
		members := jsapi.NamespaceMembers(ns)
		if len(members) == 0 {
			t.Fatalf("namespace %q has no members", ns)
		}
		for _, member := range members {
			if !jsapi.GlobalNamespaceMember(ns, member) {
				t.Errorf("namespace member %s.%s is not allowed", ns, member)
			}
		}
		if jsapi.GlobalNamespaceMember(ns, "prototype") || jsapi.GlobalNamespaceMember(ns, "constructor") {
			t.Errorf("namespace %q exposes reflection members", ns)
		}
	}
}
