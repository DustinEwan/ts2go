package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/internal/source"
)

func TestResolvePackageAliasesFromNodeModules(t *testing.T) {
	dir := t.TempDir()
	writePackageFile(t, dir, "node_modules/fixture/package.json", `{
  "name": "fixture",
  "exports": {
    ".": "./src/index.ts",
    "./sub": "./src/sub.js"
  }
}`)
	writePackageFile(t, dir, "node_modules/fixture/src/index.ts", `export function greet(name: string): string { return "hi " + name; }
`)
	writePackageFile(t, dir, "node_modules/fixture/src/sub.ts", `export const sub = 1;
`)

	cfg := Config{Root: dir, AutoPackageAliases: true}
	inputs := []source.Input{{Path: "main.ts", Text: `import { greet } from "fixture";
import { sub } from "fixture/sub";
`}}
	if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
		t.Fatal(err)
	}
	if got, want := cfg.ModuleAliases["fixture"], "node_modules/fixture/src/index.ts"; got != want {
		t.Fatalf("root alias = %q, want %q", got, want)
	}
	if got, want := cfg.ModuleAliases["fixture/sub"], "node_modules/fixture/src/sub.ts"; got != want {
		t.Fatalf("subpath alias = %q, want %q", got, want)
	}
	foundIndex, foundSub := false, false
	for _, in := range inputs {
		switch in.Path {
		case "node_modules/fixture/src/index.ts":
			foundIndex = true
		case "node_modules/fixture/src/sub.ts":
			foundSub = true
		}
	}
	if !foundIndex || !foundSub {
		t.Fatalf("package inputs missing: index=%v sub=%v", foundIndex, foundSub)
	}
}

func TestResolvePackageAliasesImportsExportsAndExtensionless(t *testing.T) {
	dir := t.TempDir()
	writePackageFile(t, dir, "node_modules/kit/package.json", `{
  "name": "kit",
  "version": "2.3.4",
  "type": "module",
  "main": "dist/main.js",
  "exports": {
    ".": { "types": "./types/main.d.ts", "import": "./src/index.js", "default": "./src/index.ts" },
    "./feature": ["./missing.ts", "./src/feature.js"],
    "./dir": "./src/dir"
  },
  "imports": { "#internal": "./src/internal.js" }
}`)
	writePackageFile(t, dir, "node_modules/kit/src/index.ts", "export const root = 1;\n")
	writePackageFile(t, dir, "node_modules/kit/src/feature.ts", "export const feature = 1;\n")
	writePackageFile(t, dir, "node_modules/kit/src/dir/index.ts", "export const dir = 1;\n")
	writePackageFile(t, dir, "node_modules/kit/src/internal.ts", "export const internal = 1;\n")
	writePackageFile(t, dir, "package-lock.json", `{"packages":{"node_modules/kit":{"version":"2.3.4","integrity":"sha256-test"}}}`)

	cfg := Config{Root: dir, AutoPackageAliases: true}
	inputs := []source.Input{{Path: "main.ts", Text: `import "kit";
import "kit/feature";
import "kit/dir";
import "#internal";
`}}
	if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"kit":         "node_modules/kit/src/index.ts",
		"kit/feature": "node_modules/kit/src/feature.ts",
		"kit/dir":     "node_modules/kit/src/dir/index.ts",
	}
	for spec, target := range want {
		if got := cfg.ModuleAliases[spec]; got != target {
			t.Errorf("alias %q = %q, want %q", spec, got, target)
		}
	}
	// #imports resolve from the importing package, not from the project root.
	if _, ok := cfg.ModuleAliases["#internal"]; ok {
		t.Error("private package import should not resolve from the project")
	}
	lock, ok := cfg.DependencyLocks["kit"]
	if !ok {
		t.Fatalf("missing dependency lock: %v", cfg.DependencyLocks)
	}
	if lock.Version != "2.3.4" || lock.Digest == "" {
		t.Errorf("lock identity = %+v", lock)
	}
	if !reflect.DeepEqual(lock.Inputs, []string{
		"node_modules/kit/src/dir/index.ts", "node_modules/kit/src/feature.ts", "node_modules/kit/src/index.ts",
	}) {
		t.Errorf("lock inputs = %v", lock.Inputs)
	}
	if len(lock.Digest) != 64 {
		t.Errorf("lock digest = %q", lock.Digest)
	}
}

func TestResolvePackageAliasesJSONModuleRepresentation(t *testing.T) {
	dir := t.TempDir()
	writePackageFile(t, dir, "node_modules/settings/package.json", `{
  "name": "settings",
  "exports": { "./config": "./config.json" }
}`)
	writePackageFile(t, dir, "node_modules/settings/config.json", `{"z":1,"a":[true,null],"unicode":"caf\u00e9","big":1e21}`)
	cfg := Config{Root: dir, AutoPackageAliases: true}
	inputs := []source.Input{{Path: "main.ts", Text: `import config from "settings/config" with { type: "json" };`}}
	if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
		t.Fatal(err)
	}
	path := cfg.ModuleAliases["settings/config"]
	if path != "node_modules/settings/config.ts" {
		t.Fatalf("JSON alias = %q", path)
	}
	text := inputText(inputs, path)
	if text == "" {
		t.Fatal("generated JSON module missing from compiler inputs")
	}
	if !strings.Contains(text, `"z": 1`) || !strings.Contains(text, `"a": [true, null]`) ||
		!strings.Contains(text, `"unicode": "café"`) || !strings.Contains(text, `"big": 1e+21`) {
		t.Fatalf("JSON module text = %q", text)
	}
	if !strings.Contains(text, "export default value;") {
		t.Fatalf("JSON module has no default export: %q", text)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(path))); !os.IsNotExist(err) {
		t.Fatalf("expected no on-disk generated file, got err %v", err)
	}
}

func TestDependencyLocksAreDeterministic(t *testing.T) {
	resolve := func() DependencyLock {
		dir := t.TempDir()
		writePackageFile(t, dir, "node_modules/pkg/package.json", `{"name":"pkg","version":"1.0.0","exports":{".":"./index.js"}}`)
		writePackageFile(t, dir, "node_modules/pkg/index.ts", "export const x = 1;\n")
		cfg := Config{Root: dir, AutoPackageAliases: true}
		inputs := []source.Input{{Path: "main.ts", Text: `import "pkg";`}}
		if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
			t.Fatal(err)
		}
		return cfg.DependencyLocks["pkg"]
	}
	first, second := resolve(), resolve()
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("locks differ:\n%+v\n%+v", first, second)
	}
}

func contains(text, prefix string) bool {
	return len(text) >= len(prefix) && (text == prefix || len(text) > len(prefix) && stringContains(text, prefix))
}

func stringContains(text, part string) bool {
	for i := 0; i+len(part) <= len(text); i++ {
		if text[i:i+len(part)] == part {
			return true
		}
	}
	return false
}

func writePackageFile(t *testing.T, dir, name, text string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestModuleFormatAndCommonJSInterop(t *testing.T) {
	dir := t.TempDir()
	writePackageFile(t, dir, "node_modules/fixture-esm/package.json", `{
  "name": "fixture-esm", "version": "1.0.0", "type": "module",
  "exports": { ".": "./src/index.js" }
}`)
	writePackageFile(t, dir, "node_modules/fixture-esm/src/index.ts", "export const label = \"esm\";\nexport default { label };\n")
	writePackageFile(t, dir, "node_modules/fixture-cjs/package.json", `{
  "name": "fixture-cjs", "version": "1.0.0", "exports": { ".": "./src/index.js" }
}`)
	writePackageFile(t, dir, "node_modules/fixture-cjs/src/index.ts",
		"console.log(\"cjs-side-effect\");\nexports.label = \"cjs\";\nmodule.exports.answer = 42;\n")

	if got := packageFormat(map[string]any{"type": "module"}); got != moduleESM {
		t.Fatalf("type:module format = %q, want %q", got, moduleESM)
	}
	if got := packageFormat(map[string]any{}); got != moduleCJS {
		t.Fatalf("default format = %q, want %q", got, moduleCJS)
	}

	cfg := Config{Root: dir, AutoPackageAliases: true}
	inputs := []source.Input{{Path: "main.ts", Text: `import esmDefault, { label } from "fixture-esm";
import cjsDefault from "fixture-cjs";
console.log(label + ":" + esmDefault.label + ":" + cjsDefault.label);
`}}
	if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
		t.Fatal(err)
	}
	if got, want := cfg.ModuleAliases["fixture-esm"], "node_modules/fixture-esm/src/index.ts"; got != want {
		t.Fatalf("ESM alias = %q, want %q", got, want)
	}
	if got, want := cfg.ModuleAliases["fixture-cjs"], "node_modules/fixture-cjs/src/index.ts"; got != want {
		t.Fatalf("CJS alias = %q, want %q", got, want)
	}
	esm := inputText(inputs, cfg.ModuleAliases["fixture-esm"])
	if !strings.Contains(esm, "export default { label }") || strings.Contains(esm, "__ts2goCJSExports") {
		t.Fatalf("ESM source changed by interop: %q", esm)
	}
	cjs := inputText(inputs, cfg.ModuleAliases["fixture-cjs"])
	if !strings.Contains(cjs, "console.log(\"cjs-side-effect\")") {
		t.Fatalf("CJS side effect lost: %q", cjs)
	}
	if !strings.Contains(cjs, "label: \"cjs\"") || !strings.Contains(cjs, "answer: 42") ||
		!strings.Contains(cjs, "export default __ts2goCJSExports") {
		t.Fatalf("CJS interop object shape missing: %q", cjs)
	}
	if strings.Index(cjs, "console.log(\"cjs-side-effect\")") > strings.Index(cjs, "export const __ts2goCJSExports") {
		t.Fatalf("CJS side effect must precede default export: %q", cjs)
	}
	if got := cfg.DependencyLocks["fixture-cjs"].Digest; len(got) != 64 {
		t.Fatalf("CJS lock digest = %q", got)
	}
}

func TestCommonJSInteropIsDeterministic(t *testing.T) {
	resolve := func() []source.Input {
		dir := t.TempDir()
		writePackageFile(t, dir, "node_modules/exports/package.json", `{"name":"exports","exports":{".":"./index.js"}}`)
		writePackageFile(t, dir, "node_modules/exports/index.ts", "exports.z = 1;\nexports.a = 2;\n")
		cfg := Config{Root: dir, AutoPackageAliases: true}
		inputs := []source.Input{{Path: "main.ts", Text: `import def from "exports"; console.log(def.a);`}}
		if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
			t.Fatal(err)
		}
		return inputs
	}
	first, second := resolve(), resolve()
	if len(first) != 2 || len(second) != 2 || first[1].Text != second[1].Text {
		t.Fatalf("interop source is not deterministic:\n%q\n%q", first, second)
	}
	if i, j := strings.Index(first[1].Text, "a: 2"), strings.Index(first[1].Text, "z: 1"); i < 0 || j < 0 || i > j {
		t.Fatalf("interop object keys are not sorted: %q", first[1].Text)
	}
}

func TestJSONImportEvaluationOrder(t *testing.T) {
	dir := t.TempDir()
	writePackageFile(t, dir, "node_modules/order/package.json", `{
  "name": "order",
  "exports": { "./first.json": "./first.json", "./second.json": "./second.json" }
}`)
	writePackageFile(t, dir, "node_modules/order/first.json", `{"name":"first","count":1}`)
	writePackageFile(t, dir, "node_modules/order/second.json", `{"name":"second","count":2}`)
	cfg := Config{Root: dir, AutoPackageAliases: true}
	inputs := []source.Input{{Path: "main.ts", Text: `import first from "order/first.json" with { type: "json" };
import second from "order/second.json" with { type: "json" };
console.log(first.name + ":" + second.name);
`}}
	if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
		t.Fatal(err)
	}
	paths := make([]string, 0, len(inputs))
	for _, in := range inputs {
		paths = append(paths, in.Path)
	}
	want := []string{
		"main.ts", "node_modules/order/first.ts", "node_modules/order/second.ts",
	}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("input order = %v, want %v", paths, want)
	}
	if !JSONSpecifier("order/first.json") || JSONSpecifier("order/first") {
		t.Fatal("JSONSpecifier does not distinguish JSON modules")
	}
	for _, in := range inputs[1:] {
		text := inputText(inputs, in.Path)
		if !strings.HasPrefix(text, "export const value = {") || !strings.Contains(text, "export default value") {
			t.Fatalf("JSON evaluation module %s = %q", in.Path, text)
		}
	}
}

func TestDynamicModuleFormsRemainUnresolved(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{Root: dir, AutoPackageAliases: true}
	inputs := []source.Input{{Path: "main.ts", Text: `const p = import("dynamic-only");
const q = require("dynamic-only");
const dirname = __dirname;
const filename = __filename;
const url = import.meta.url;
`}}
	before := append([]source.Input(nil), inputs...)
	if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(inputs, before) || len(cfg.ModuleAliases) != 0 {
		t.Fatalf("dynamic forms changed resolution: inputs=%v aliases=%v", inputs, cfg.ModuleAliases)
	}
}
