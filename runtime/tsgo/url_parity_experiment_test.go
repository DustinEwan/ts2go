package tsgo

// Throwaway D5 experiment harness (criterion c18). NOT a conformance test: it
// measures parity of two URL implementations against a recorded Node (WHATWG)
// corpus so the adopt-vs-document decision in docs/divergences.md is
// evidence-backed. Reads the corpus from TS2GO_URL_CORPUS (node_out.json);
// skips when absent.

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
)

type urlCorpusCase struct {
	Input    string `json:"input"`
	Base     string `json:"base"`
	OK       bool   `json:"ok"`
	Href     string `json:"href"`
	Protocol string `json:"protocol"`
	Username string `json:"username"`
	Password string `json:"password"`
	Host     string `json:"host"`
	Hostname string `json:"hostname"`
	Port     string `json:"port"`
	Pathname string `json:"pathname"`
	Search   string `json:"search"`
	Hash     string `json:"hash"`
	Origin   string `json:"origin"`
	Error    string `json:"error"`
}

type urlComponents struct {
	ok       bool
	href     string
	protocol string
	username string
	password string
	host     string
	hostname string
	port     string
	pathname string
	search   string
	hash     string
	origin   string
}

func (c urlComponents) matches(n urlCorpusCase) bool {
	if !c.ok {
		return !n.OK // both rejected
	}
	if !n.OK {
		return false // we accepted, Node rejected
	}
	return c.href == n.Href &&
		c.protocol == n.Protocol &&
		c.username == n.Username &&
		c.password == n.Password &&
		c.host == n.Host &&
		c.hostname == n.Hostname &&
		c.port == n.Port &&
		c.pathname == n.Pathname &&
		c.search == n.Search &&
		c.hash == n.Hash &&
		c.origin == n.Origin
}

// handParser runs the existing runtime/tsgo hand parser via parseURL.
func handParser(input, base string) urlComponents {
	u, ok := parseURL(input, base)
	if !ok {
		return urlComponents{}
	}
	return urlComponents{
		ok: true, href: u.href(), protocol: u.protocol, username: u.username,
		password: u.password, host: u.host, hostname: u.hostname, port: u.port,
		pathname: u.pathname, search: u.search, hash: u.hash, origin: u.origin(),
	}
}

// netURLAdapter is the candidate: Go stdlib net/url with best-effort WHATWG
// base resolution. No percent-encoding normalization, no IDN, no path
// normalization, no special-scheme default-port elision.
func netURLAdapter(input, base string) urlComponents {
	s := strings.TrimSpace(input)
	var ref string
	if base != "" {
		ref = s
		s = base
	}
	parsed, err := url.Parse(s)
	if err != nil || !parsed.IsAbs() {
		return urlComponents{}
	}
	if ref != "" {
		r, err := url.Parse(ref)
		if err != nil {
			return urlComponents{}
		}
		parsed = parsed.ResolveReference(r)
	}
	protocol := parsed.Scheme + ":"
	host := parsed.Host
	hostname := parsed.Hostname()
	port := parsed.Port()
	pathname := parsed.Path
	if pathname == "" {
		pathname = "/"
	}
	search := ""
	if parsed.RawQuery != "" {
		search = "?" + parsed.RawQuery
	}
	hash := ""
	if parsed.Fragment != "" {
		hash = "#" + parsed.Fragment
	}
	username := parsed.User.Username()
	password, _ := parsed.User.Password()
	var hrefB strings.Builder
	hrefB.WriteString(protocol)
	hrefB.WriteString("//")
	if username != "" || password != "" {
		hrefB.WriteString(username)
		if password != "" {
			hrefB.WriteString(":")
			hrefB.WriteString(password)
		}
		hrefB.WriteString("@")
	}
	hrefB.WriteString(host)
	hrefB.WriteString(pathname)
	hrefB.WriteString(search)
	hrefB.WriteString(hash)
	origin := "null"
	switch protocol {
	case "http:", "https:", "ws:", "wss:", "ftp:":
		origin = protocol + "//" + host
	}
	return urlComponents{
		ok: true, href: hrefB.String(), protocol: protocol, username: username,
		password: password, host: host, hostname: hostname, port: port,
		pathname: pathname, search: search, hash: hash, origin: origin,
	}
}

func TestURLParityExperiment(t *testing.T) {
	path := os.Getenv("TS2GO_URL_CORPUS")
	if path == "" {
		t.Skip("TS2GO_URL_CORPUS not set")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("corpus unreadable: %v", err)
	}
	var cases []urlCorpusCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("corpus parse: %v", err)
	}

	var handOK, netOK int
	type divergence struct {
		input, base, field, nodeVal, gotVal string
		which                               string
	}
	var divs []divergence
	compare := func(name string, fn func(string, string) urlComponents) {
		for _, c := range cases {
			got := fn(c.Input, c.Base)
			if got.matches(c) {
				if name == "hand" {
					handOK++
				} else {
					netOK++
				}
				continue
			}
			if !c.OK {
				divs = append(divs, divergence{c.Input, c.Base, "(accept)", "reject", "accept", name})
				continue
			}
			if !got.ok {
				divs = append(divs, divergence{c.Input, c.Base, "(reject)", "accept", "reject", name})
				continue
			}
			check := func(field, nodeVal, gotVal string) {
				if nodeVal != gotVal {
					divs = append(divs, divergence{c.Input, c.Base, field, nodeVal, gotVal, name})
				}
			}
			check("href", c.Href, got.href)
			check("protocol", c.Protocol, got.protocol)
			check("username", c.Username, got.username)
			check("password", c.Password, got.password)
			check("host", c.Host, got.host)
			check("hostname", c.Hostname, got.hostname)
			check("port", c.Port, got.port)
			check("pathname", c.Pathname, got.pathname)
			check("search", c.Search, got.search)
			check("hash", c.Hash, got.hash)
			check("origin", c.Origin, got.origin)
		}
	}

	compare("hand", handParser)
	compare("neturl", netURLAdapter)

	n := len(cases)
	fmt.Printf("=== D5 URL parity (Node corpus, %d cases) ===\n", n)
	fmt.Printf("hand parser : %d/%d exact-component parity (%.1f%%)\n", handOK, n, 100*float64(handOK)/float64(n))
	fmt.Printf("net/url     : %d/%d exact-component parity (%.1f%%)\n", netOK, n, 100*float64(netOK)/float64(n))
	fmt.Printf("=== divergences (%d total) ===\n", len(divs))
	for _, d := range divs {
		fmt.Printf("  [%s] %q base=%q: %s node=%q got=%q\n", d.which, d.input, d.base, d.field, d.nodeVal, d.gotVal)
	}
}
