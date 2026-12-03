package jsapi_test

import (
	"sort"
	"testing"

	"github.com/dusti/ts2go/internal/jsapi"
	"github.com/dusti/ts2go/runtime/tsgo"
)

func TestMethodCatalogParity(t *testing.T) {
	receiverNames := map[string]jsapi.Receiver{
		"string":   jsapi.ReceiverString,
		"array":    jsapi.ReceiverArray,
		"object":   jsapi.ReceiverObject,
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
		"propertyIsEnumerable", "toString", "valueOf", "call", "apply", "bind",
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
