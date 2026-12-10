package tsgo_test

import (
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func strProp(t *testing.T, obj tsgo.Value, name string) string {
	t.Helper()
	v := tsgo.Get(obj, tsgo.String(name))
	return v.ToStringValue().GoString()
}

func TestNewURLParses(t *testing.T) {
	u := tsgo.NewURL(tsgo.String("https://user:pass@example.com:8443/a/b?q=1&r=2#frag"))
	if got := strProp(t, u, "protocol"); got != "https:" {
		t.Fatalf("protocol = %q", got)
	}
	if got := strProp(t, u, "hostname"); got != "example.com" {
		t.Fatalf("hostname = %q", got)
	}
	if got := strProp(t, u, "port"); got != "8443" {
		t.Fatalf("port = %q", got)
	}
	if got := strProp(t, u, "pathname"); got != "/a/b" {
		t.Fatalf("pathname = %q", got)
	}
	if got := strProp(t, u, "search"); got != "?q=1&r=2" {
		t.Fatalf("search = %q", got)
	}
	if got := strProp(t, u, "hash"); got != "#frag" {
		t.Fatalf("hash = %q", got)
	}
	if got := strProp(t, u, "origin"); got != "https://example.com:8443" {
		t.Fatalf("origin = %q", got)
	}
	if got := strProp(t, u, "username"); got != "user" {
		t.Fatalf("username = %q", got)
	}
	if got := strProp(t, u, "href"); got != "https://user:pass@example.com:8443/a/b?q=1&r=2#frag" {
		t.Fatalf("href = %q", got)
	}
}

func TestNewURLSearchParams(t *testing.T) {
	u := tsgo.NewURL(tsgo.String("https://x.dev/p?a=1&b=2&a=3"))
	sp := tsgo.Get(u, tsgo.String("searchParams"))
	got := tsgo.CallMethod(sp, "get", tsgo.String("a")).ToStringValue().GoString()
	if got != "1" {
		t.Fatalf("searchParams.get(a) = %q", got)
	}
	all := tsgo.CallMethod(sp, "getAll", tsgo.String("a"))
	if tsgo.ArrayLength(all).ToNumber() != 2 {
		t.Fatalf("searchParams.getAll(a) len wrong")
	}
	if got := tsgo.CallMethod(sp, "toString").ToStringValue().GoString(); got != "a=1&b=2&a=3" {
		t.Fatalf("searchParams.toString = %q", got)
	}
}

func TestNewURLInvalidThrows(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected throw")
		}
		if _, ok := tsgo.RecoverThrown(r); !ok {
			t.Fatalf("unexpected panic payload %v", r)
		}
	}()
	tsgo.NewURL(tsgo.String("not a url"))
}

func TestNewRegExpConstructor(t *testing.T) {
	re := tsgo.NewRegExp(tsgo.String("^ab+c$"), tsgo.String(""))
	if got := tsgo.RegExpTest(re, tsgo.String("abbbc")); !got.ToBoolean() {
		t.Fatal("expected match")
	}
	if got := tsgo.RegExpTest(re, tsgo.String("axc")); got.ToBoolean() {
		t.Fatal("expected no match")
	}
	if got := strProp(t, re, "source"); got != "^ab+c$" {
		t.Fatalf("source = %q", got)
	}
}
