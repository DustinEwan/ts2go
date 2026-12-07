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

func TestConfiguredDependencyLockRemoteRejected(t *testing.T) {
	for _, resolved := range []string{
		"https://registry.npmjs.org/is-odd/-/is-odd-3.0.1.tgz",
		"git+https://example.com/is-odd.git",
		"/opt/node_modules/is-odd/index.js",
		"node_modules/../../etc/passwd",
		"vendor/is-odd/index.js",
		"",
	} {
		cfg := Config{Root: t.TempDir(), AutoPackageAliases: true}
		cfg.DependencyLocks = map[string]DependencyLock{
			"is-odd": {Specifier: "is-odd", Resolved: resolved},
		}
		inputs := []source.Input{{Path: "main.ts", Text: "import isOdd from \"is-odd\";\nconsole.log(isOdd(1));\n"}}
		if err := ResolvePackageAliases(&cfg, &inputs); err == nil {
			t.Fatalf("resolved target %q accepted, want fail-closed error", resolved)
		}
	}
}

func TestConfiguredDependencyLockValidatedWithoutAutoAliases(t *testing.T) {
	cfg := Config{Root: t.TempDir(), AutoPackageAliases: false}
	cfg.DependencyLocks = map[string]DependencyLock{
		"is-odd": {Specifier: "is-odd", Resolved: "https://registry.npmjs.org/is-odd/-/is-odd-3.0.1.tgz"},
	}
	inputs := []source.Input{{Path: "main.ts", Text: "import isOdd from \"is-odd\";\nconsole.log(isOdd(1));\n"}}
	if err := ResolvePackageAliases(&cfg, &inputs); err == nil {
		t.Fatal("remote lock accepted with AutoPackageAliases disabled, want fail-closed error")
	}
}

func TestConfiguredDependencyLockLocalAccepted(t *testing.T) {
	dir := t.TempDir()
	writePackageFile(t, dir, "node_modules/is-odd/package.json", `{"name":"is-odd","version":"3.0.1","main":"./index.js"}`)
	writePackageFile(t, dir, "node_modules/is-odd/index.js", "module.exports = function (value) { return value % 2 !== 0; };\n")
	cfg := Config{Root: dir, AutoPackageAliases: true}
	cfg.DependencyLocks = map[string]DependencyLock{
		// Locally resolved pins are accepted; the pin for a package the build
		// re-resolves is refreshed by the deterministic lock, and the pin for
		// a package the build does not resolve is preserved.
		"is-odd":  {Specifier: "is-odd", Resolved: "node_modules/is-odd/index.js"},
		"is-zero": {Specifier: "is-zero", Resolved: "node_modules/is-zero/index.js"},
	}
	inputs := []source.Input{{Path: "main.ts", Text: "import isOdd from \"is-odd\";\nconsole.log(isOdd(1));\n"}}
	if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
		t.Fatal(err)
	}
	if _, ok := cfg.DependencyLocks["is-zero"]; !ok {
		t.Fatalf("configured local lock for an unresolved package was dropped: %v", cfg.DependencyLocks)
	}
	lock, ok := cfg.DependencyLocks["is-odd"]
	if !ok {
		t.Fatal("missing is-odd lock")
	}
	if lock.Resolved != "node_modules/is-odd/index.js" {
		t.Errorf("is-odd resolved = %q, want the locally resolved target", lock.Resolved)
	}
	if len(lock.Digest) != 64 {
		t.Errorf("is-odd digest = %q, want the deterministic 64-hex digest", lock.Digest)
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
	if !strings.Contains(cjs, "exports.label = \"cjs\"") || !strings.Contains(cjs, "module.exports.answer = 42") {
		t.Fatalf("CJS export assignments lost: %q", cjs)
	}
	if !strings.Contains(cjs, "export default __ts2goCJSExports") {
		t.Fatalf("CJS default export missing: %q", cjs)
	}
	// The fixed wrapper shape binds module/exports/require/__filename/__dirname.
	if !strings.Contains(cjs, "(function (module: any, exports: any, require: any, __filename: any, __dirname: any)") {
		t.Fatalf("CJS wrapper shape missing: %q", cjs)
	}
	// Named re-exports are re-exposed as ESM named exports.
	if !strings.Contains(cjs, "export const label = __ts2goCJSExports.label") ||
		!strings.Contains(cjs, "export const answer = __ts2goCJSExports.answer") {
		t.Fatalf("CJS named re-exports missing: %q", cjs)
	}
	// The module body (side effects included) runs inside the wrapper, before the
	// default export binding is read.
	if strings.Index(cjs, "console.log(\"cjs-side-effect\")") > strings.Index(cjs, "return module.exports") {
		t.Fatalf("CJS side effect must run inside the wrapper: %q", cjs)
	}
	if strings.Index(cjs, "return module.exports") > strings.Index(cjs, "export default __ts2goCJSExports") {
		t.Fatalf("CJS wrapper must precede the default export: %q", cjs)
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
	if i, j := strings.Index(first[1].Text, "export const a ="), strings.Index(first[1].Text, "export const z ="); i < 0 || j < 0 || i > j {
		t.Fatalf("interop named exports are not sorted: %q", first[1].Text)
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

func TestResolveJavaScriptOnlyPackages(t *testing.T) {
	dir := t.TempDir()
	// main field pointing at a JavaScript-only entry.
	writePackageFile(t, dir, "node_modules/fixture-js-main/package.json", `{"name":"fixture-js-main","version":"1.0.0","main":"./index.js"}`)
	writePackageFile(t, dir, "node_modules/fixture-js-main/index.js", "exports.mainLabel = \"js-main\";\n")
	// exports map targeting a .js file with no TypeScript sibling.
	writePackageFile(t, dir, "node_modules/fixture-js-exports/package.json", `{"name":"fixture-js-exports","version":"1.0.0","type":"module","exports":{"./sub":"./src/sub.js"}}`)
	writePackageFile(t, dir, "node_modules/fixture-js-exports/src/sub.js", "export const subLabel = \"js-exports\";\n")
	// no fields: directory index probing picks index.js over index.cjs/index.mjs.
	writePackageFile(t, dir, "node_modules/fixture-js-index/package.json", `{"name":"fixture-js-index","version":"1.0.0"}`)
	writePackageFile(t, dir, "node_modules/fixture-js-index/index.js", "exports.indexLabel = \"js-index\";\n")
	writePackageFile(t, dir, "node_modules/fixture-js-index/index.cjs", "exports.indexLabel = \"cjs-loses\";\n")
	writePackageFile(t, dir, "node_modules/fixture-js-index/index.mjs", "export const indexLabel = \"mjs-loses\";\n")
	// index.cjs wins over index.mjs when index.js is absent.
	writePackageFile(t, dir, "node_modules/fixture-js-cjs/package.json", `{"name":"fixture-js-cjs","version":"1.0.0"}`)
	writePackageFile(t, dir, "node_modules/fixture-js-cjs/index.cjs", "exports.cjsLabel = \"js-cjs\";\n")
	writePackageFile(t, dir, "node_modules/fixture-js-cjs/index.mjs", "export const cjsLabel = \"mjs-loses\";\n")
	// explicit .mjs entry via exports string.
	writePackageFile(t, dir, "node_modules/fixture-js-mjs/package.json", `{"name":"fixture-js-mjs","version":"1.0.0","type":"module","exports":"./entry.mjs"}`)
	writePackageFile(t, dir, "node_modules/fixture-js-mjs/entry.mjs", "export const mjsLabel = \"js-mjs\";\n")
	// a TypeScript entry wins when both exist, even for a .js main field.
	writePackageFile(t, dir, "node_modules/fixture-ts-wins/package.json", `{"name":"fixture-ts-wins","version":"1.0.0","main":"./index.js"}`)
	writePackageFile(t, dir, "node_modules/fixture-ts-wins/index.ts", "export const bothLabel = \"ts-wins\";\n")
	writePackageFile(t, dir, "node_modules/fixture-ts-wins/index.js", "exports.bothLabel = \"js-loses\";\n")
	// extensionless subpath probes the directory index with JavaScript extensions.
	writePackageFile(t, dir, "node_modules/fixture-js-subdir/package.json", `{"name":"fixture-js-subdir","version":"1.0.0"}`)
	writePackageFile(t, dir, "node_modules/fixture-js-subdir/utils/index.js", "exports.dirLabel = \"js-dir-index\";\n")

	cfg := Config{Root: dir, AutoPackageAliases: true}
	inputs := []source.Input{{Path: "main.ts", Text: `import { mainLabel } from "fixture-js-main";
import { subLabel } from "fixture-js-exports/sub";
import { indexLabel } from "fixture-js-index";
import { cjsLabel } from "fixture-js-cjs";
import { mjsLabel } from "fixture-js-mjs";
import { bothLabel } from "fixture-ts-wins";
import { dirLabel } from "fixture-js-subdir/utils";
console.log(mainLabel + subLabel + indexLabel + cjsLabel + mjsLabel + bothLabel + dirLabel);
`}}
	if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"fixture-js-main":         "node_modules/fixture-js-main/index.js",
		"fixture-js-exports/sub":  "node_modules/fixture-js-exports/src/sub.js",
		"fixture-js-index":        "node_modules/fixture-js-index/index.js",
		"fixture-js-cjs":          "node_modules/fixture-js-cjs/index.cjs",
		"fixture-js-mjs":          "node_modules/fixture-js-mjs/entry.mjs",
		"fixture-ts-wins":         "node_modules/fixture-ts-wins/index.ts",
		"fixture-js-subdir/utils": "node_modules/fixture-js-subdir/utils/index.js",
	}
	if !reflect.DeepEqual(cfg.ModuleAliases, want) {
		t.Fatalf("aliases = %v, want %v", cfg.ModuleAliases, want)
	}
	// Every resolved entry must reach the compiler inputs.
	for spec, rel := range want {
		if text := inputText(inputs, rel); text == "" {
			t.Errorf("resolved entry %s for %q missing from compiler inputs", rel, spec)
		}
	}
	// A CommonJS JavaScript entry keeps the interop synthesis; an ESM
	// JavaScript entry passes through unchanged.
	cjsText := inputText(inputs, want["fixture-js-main"])
	if !strings.Contains(cjsText, "exports.mainLabel") || !strings.Contains(cjsText, "export default __ts2goCJSExports") {
		t.Errorf("CJS JavaScript interop missing: %q", cjsText)
	}
	esmText := inputText(inputs, want["fixture-js-exports/sub"])
	if !strings.Contains(esmText, "export const subLabel") || strings.Contains(esmText, "__ts2goCJSExports") {
		t.Errorf("ESM JavaScript source changed by interop: %q", esmText)
	}
	// Resolving a JavaScript entry opts the synthesized program into JS.
	if allowJs, _ := cfg.CompilerOptions["allowJs"].(bool); !allowJs {
		t.Fatalf("allowJs = %v, want true after resolving JavaScript entries", cfg.CompilerOptions["allowJs"])
	}
}

func TestResolvedJavaScriptEntryEnablesAllowJs(t *testing.T) {
	resolve := func(t *testing.T, entry string, compilerOptions map[string]any) Config {
		t.Helper()
		dir := t.TempDir()
		writePackageFile(t, dir, "node_modules/fixture/package.json", `{"name":"fixture","version":"1.0.0","main":"./`+entry+`"}`)
		writePackageFile(t, dir, "node_modules/fixture/"+entry, "exports.label = \"x\";\n")
		cfg := Config{Root: dir, AutoPackageAliases: true, CompilerOptions: compilerOptions}
		inputs := []source.Input{{Path: "main.ts", Text: `import { label } from "fixture"; console.log(label);`}}
		if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
			t.Fatal(err)
		}
		if text := inputText(inputs, "node_modules/fixture/"+entry); text == "" {
			t.Errorf("resolved JavaScript entry %s missing from inputs", entry)
		}
		return cfg
	}
	// Without an explicit opt-out, resolved JavaScript entries turn allowJs on.
	for _, entry := range []string{"index.js", "index.cjs", "index.mjs"} {
		cfg := resolve(t, entry, nil)
		if allowJs, _ := cfg.CompilerOptions["allowJs"].(bool); !allowJs {
			t.Fatalf("allowJs = %v, want true after resolving JavaScript entries", cfg.CompilerOptions["allowJs"])
		}
	}
	// An explicit user allowJs:false is respected, not overridden.
	for _, entry := range []string{"index.js", "index.cjs", "index.mjs"} {
		cfg := resolve(t, entry, map[string]any{"allowJs": false})
		if allowJs, _ := cfg.CompilerOptions["allowJs"].(bool); allowJs {
			t.Errorf("allowJs = %v for %s, want the explicit false preserved", cfg.CompilerOptions["allowJs"], entry)
		}
	}
}

func TestConfiguredJavaScriptAliasEnablesAllowJs(t *testing.T) {
	dir := t.TempDir()
	writePackageFile(t, dir, "node_modules/fixture/package.json", `{"name":"fixture","version":"1.0.0","main":"./index.js"}`)
	writePackageFile(t, dir, "node_modules/fixture/index.js", "exports.label = \"configured\";\n")
	cfg := Config{Root: dir, AutoPackageAliases: true}
	if err := AddModuleAliases(&cfg, map[string]string{"fixture": "node_modules/fixture/index.js"}); err != nil {
		t.Fatal(err)
	}
	inputs := []source.Input{{Path: "main.ts", Text: `import { label } from "fixture"; console.log(label);`}}
	if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
		t.Fatal(err)
	}
	if allowJs, _ := cfg.CompilerOptions["allowJs"].(bool); !allowJs {
		t.Fatalf("allowJs = %v, want true for a configured JavaScript alias", cfg.CompilerOptions["allowJs"])
	}
}

func TestResolveCjsMjsMapToCtsMts(t *testing.T) {
	dir := t.TempDir()
	// A .cjs main field probes the sibling .cts TypeScript source first.
	writePackageFile(t, dir, "node_modules/fixture-cjs/package.json", `{"name":"fixture-cjs","version":"1.0.0","main":"./index.cjs"}`)
	writePackageFile(t, dir, "node_modules/fixture-cjs/index.cts", "export const cjsLabel = \"cts-wins\";\n")
	writePackageFile(t, dir, "node_modules/fixture-cjs/index.cjs", "exports.cjsLabel = \"cjs-loses\";\n")
	// An .mjs exports target probes the sibling .mts TypeScript source first.
	writePackageFile(t, dir, "node_modules/fixture-mjs/package.json", `{"name":"fixture-mjs","version":"1.0.0","type":"module","exports":"./entry.mjs"}`)
	writePackageFile(t, dir, "node_modules/fixture-mjs/entry.mts", "export const mjsLabel = \"mts-wins\";\n")
	writePackageFile(t, dir, "node_modules/fixture-mjs/entry.mjs", "export const mjsLabel = \"mjs-loses\";\n")
	cfg := Config{Root: dir, AutoPackageAliases: true}
	inputs := []source.Input{{Path: "main.ts", Text: `import { cjsLabel } from "fixture-cjs"; import { mjsLabel } from "fixture-mjs"; console.log(cjsLabel + mjsLabel);`}}
	if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"fixture-cjs": "node_modules/fixture-cjs/index.cts",
		"fixture-mjs": "node_modules/fixture-mjs/entry.mts",
	}
	if !reflect.DeepEqual(cfg.ModuleAliases, want) {
		t.Fatalf("aliases = %v, want %v", cfg.ModuleAliases, want)
	}
	// TypeScript-family sources are not JavaScript entries: allowJs stays off.
	if _, ok := cfg.CompilerOptions["allowJs"]; ok {
		t.Fatalf("allowJs set for TypeScript-family resolution: %v", cfg.CompilerOptions)
	}
}

func TestResolvedTypeScriptOnlyDoesNotEnableAllowJs(t *testing.T) {
	dir := t.TempDir()
	writePackageFile(t, dir, "node_modules/fixture/package.json", `{"name":"fixture","version":"1.0.0","main":"./index.ts"}`)
	writePackageFile(t, dir, "node_modules/fixture/index.ts", "export const label = \"ts\";\n")
	cfg := Config{Root: dir, AutoPackageAliases: true}
	inputs := []source.Input{{Path: "main.ts", Text: `import { label } from "fixture"; console.log(label);`}}
	if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
		t.Fatal(err)
	}
	if got := cfg.ModuleAliases["fixture"]; got != "node_modules/fixture/index.ts" {
		t.Fatalf("alias = %q", got)
	}
	if _, ok := cfg.CompilerOptions["allowJs"]; ok {
		t.Fatalf("allowJs set for TypeScript-only resolution: %v", cfg.CompilerOptions)
	}
}

func TestDetectCJSNamedExports(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []string
	}{
		{"exports dot assignments", "exports.z = 1;\nexports.a = 2;\n", []string{"a", "z"}},
		{"module exports dot assignments", "module.exports.answer = 42;\nexports.label = \"cjs\";\n", []string{"answer", "label"}},
		{"module exports object literal", "module.exports = { alpha: 1, beta: \"two\", \"gamma\": 3 };\n", []string{"alpha", "beta", "gamma"}},
		{"object literal with nested values", "module.exports = { list: [1, 2], obj: { deep: 1 } };\n", []string{"list", "obj"}},
		{"string decoys ignored", "const s = \"exports.fake = 1\"; // module.exports.trick = 2\nexports.real = 3;\n", []string{"real"}},
		{"comment decoys ignored", "// exports.comment = 1\n/* module.exports.block = 2 */\nexports.real = 3;\n", []string{"real"}},
		{"template decoys ignored", "const t = `exports.tpl = 1`;\nexports.real = 3;\n", []string{"real"}},
		{"comparisons are not assignments", "if (exports.x == 1) {} if (module.exports.y === 2) {}\n", nil},
		{"reassignment of module.exports object", "module.exports = {}\nmodule.exports = { final: true }\n", []string{"final"}},
		{"no exports", "console.log(\"nothing\");\n", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := detectCJSNamedExports(tc.src)
			if len(got) != len(tc.want) {
				t.Fatalf("detectCJSNamedExports(%q) = %v, want %v", tc.src, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("detectCJSNamedExports(%q) = %v, want %v", tc.src, got, tc.want)
				}
			}
		})
	}
}

func TestCJSWrapperAppliesByFormatAndExtension(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, text string) {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("node_modules/cjs-pkg/plain.js", "exports.a = 1;\n")
	write("node_modules/cjs-pkg/explicit.cjs", "exports.b = 2;\n")
	write("node_modules/cjs-pkg/ts-cjs.ts", "exports.c = 3;\n")
	write("node_modules/cjs-pkg/ts-esm.ts", "export const d = 4;\n")
	write("node_modules/esm-pkg/mod.js", "export const e = 5;\n")
	write("node_modules/esm-pkg/mod.mjs", "export const f = 6;\n")
	cases := []struct {
		rel    string
		format moduleFormat
		want   bool
	}{
		{"node_modules/cjs-pkg/plain.js", moduleCJS, true},
		{"node_modules/cjs-pkg/explicit.cjs", moduleESM, true},
		{"node_modules/cjs-pkg/ts-cjs.ts", moduleCJS, true},
		{"node_modules/cjs-pkg/ts-esm.ts", moduleCJS, false},
		{"node_modules/esm-pkg/mod.js", moduleESM, false},
		{"node_modules/esm-pkg/mod.mjs", moduleCJS, false},
	}
	for _, tc := range cases {
		if got := isCommonJSFile(dir, tc.rel, tc.format); got != tc.want {
			t.Errorf("isCommonJSFile(%q, %v) = %t, want %t", tc.rel, tc.format, got, tc.want)
		}
	}
}

// writeTestPackageJSON creates node_modules/<name> with the given package.json.
func writeTestPackageJSON(t *testing.T, root, name, pkgJSON string) {
	t.Helper()
	dir := filepath.Join(root, "node_modules", name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(pkgJSON), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestResolvePackageAliasesRewritesTopLevelRequires(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTestPackageJSON(t, root, "kit", `{"name":"kit","version":"1.0.0","exports":{".":"./index.js","./feature":"./feature.js"}}`)
	if err := os.MkdirAll(filepath.Join(root, "node_modules", "kit"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "node_modules", "kit", "index.js"), []byte(`const dep = require("./dep");
const lib = require("helper-lib");
exports.label = "kit";
exports.depLabel = dep.depLabel;
exports.libLabel = lib.libLabel;
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "node_modules", "kit", "dep.js"), []byte(`exports.depLabel = "dep";`), 0o644); err != nil {
		t.Fatal(err)
	}
	writeTestPackageJSON(t, root, "helper-lib", `{"name":"helper-lib","version":"1.0.0","main":"./index.js"}`)
	if err := os.WriteFile(filepath.Join(root, "node_modules", "helper-lib", "index.js"), []byte(`exports.libLabel = "lib";`), 0o644); err != nil {
		t.Fatal(err)
	}
	inputs := []source.Input{{Path: "main.ts", Text: "import kit from \"kit\";\n"}}
	cfg := Config{Root: root, AutoPackageAliases: true}
	if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
		t.Fatal(err)
	}
	if cfg.ModuleAliases["kit"] != "node_modules/kit/index.js" ||
		cfg.ModuleAliases["helper-lib"] != "node_modules/helper-lib/index.js" {
		t.Fatalf("aliases = %v", cfg.ModuleAliases)
	}
	if cfg.CompilerOptions["allowJs"] != true {
		t.Fatalf("allowJs = %v, want true", cfg.CompilerOptions["allowJs"])
	}
	kit := inputText(inputs, "node_modules/kit/index.js")
	if !strings.Contains(kit, "import __ts2goRequire1 from \"./dep\";") ||
		!strings.Contains(kit, "import __ts2goRequire2 from \"helper-lib\";") {
		t.Fatalf("kit synthesis missing import bindings:\n%s", kit)
	}
	if !strings.Contains(kit, "const dep = __ts2goRequire1;") ||
		!strings.Contains(kit, "const lib = __ts2goRequire2;") {
		t.Fatalf("kit synthesis did not replace require calls:\n%s", kit)
	}
	if strings.Contains(kit, "require(\"./dep\")") || strings.Contains(kit, "require(\"helper-lib\")") {
		t.Fatalf("kit synthesis still contains require calls:\n%s", kit)
	}
	// The import bindings must precede the wrapper so the module graph sees
	// the edges at module scope.
	if !strings.HasPrefix(kit, "import ") {
		t.Fatalf("kit synthesis does not start with imports:\n%s", kit)
	}
	if inputText(inputs, "node_modules/kit/dep.js") == "" ||
		inputText(inputs, "node_modules/helper-lib/index.js") == "" {
		t.Fatalf("require dependencies missing from inputs: %+v", inputs)
	}
	// Dependencies keep the wrapper and their own exports.
	dep := inputText(inputs, "node_modules/kit/dep.js")
	if !strings.Contains(dep, "__ts2goCJSModule") || !strings.Contains(dep, "exports.depLabel = \"dep\";") {
		t.Fatalf("dep synthesis = %q", dep)
	}
	// The require-graph file is covered by the package lock.
	lock, ok := cfg.DependencyLocks["kit"]
	if !ok {
		t.Fatal("kit lock missing")
	}
	if !containsString(lock.Inputs, "node_modules/kit/dep.js") {
		t.Fatalf("kit lock inputs = %v, want dep.js covered", lock.Inputs)
	}
	if _, ok := cfg.DependencyLocks["helper-lib"]; !ok {
		t.Fatal("helper-lib lock missing")
	}
}

func TestResolvePackageAliasesRequireCycle(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTestPackageJSON(t, root, "cycle-a", `{"name":"cycle-a","version":"1.0.0","exports":{".":"./index.js"}}`)
	writeTestPackageJSON(t, root, "cycle-b", `{"name":"cycle-b","version":"1.0.0","exports":{".":"./index.js"}}`)
	if err := os.MkdirAll(filepath.Join(root, "node_modules", "cycle-a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "node_modules", "cycle-b"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "node_modules", "cycle-a", "index.js"),
		[]byte("const b = require(\"cycle-b\");\nexports.a = b;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "node_modules", "cycle-b", "index.js"),
		[]byte("const a = require(\"cycle-a\");\nexports.b = a;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	inputs := []source.Input{{Path: "main.ts", Text: "import a from \"cycle-a\";\n"}}
	cfg := Config{Root: root, AutoPackageAliases: true}
	err := ResolvePackageAliases(&cfg, &inputs)
	if err == nil || !strings.Contains(err.Error(), "require cycle detected") {
		t.Fatalf("cycle error = %v, want require cycle detected", err)
	}
	if !strings.Contains(err.Error(), "node_modules/cycle-a/index.js -> node_modules/cycle-b/index.js -> node_modules/cycle-a/index.js") {
		t.Fatalf("cycle error lacks the chain: %v", err)
	}
}

func TestResolvePackageAliasesRequireOfESMRejected(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTestPackageJSON(t, root, "req-esm", `{"name":"req-esm","version":"1.0.0","exports":{".":"./index.js"}}`)
	writeTestPackageJSON(t, root, "esm-target", `{"name":"esm-target","version":"1.0.0","type":"module","exports":{".":"./index.js"}}`)
	if err := os.MkdirAll(filepath.Join(root, "node_modules", "req-esm"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "node_modules", "esm-target"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "node_modules", "req-esm", "index.js"),
		[]byte("const esm = require(\"esm-target\");\nexports.value = esm;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "node_modules", "esm-target", "index.js"),
		[]byte("export const esmLabel = \"esm\";\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	inputs := []source.Input{{Path: "main.ts", Text: "import req from \"req-esm\";\n"}}
	cfg := Config{Root: root, AutoPackageAliases: true}
	err := ResolvePackageAliases(&cfg, &inputs)
	if err == nil || !strings.Contains(err.Error(), "require() of ES modules is unsupported") {
		t.Fatalf("ESM require error = %v, want fail-closed ES module diagnostic", err)
	}
}

func TestResolvePackageAliasesRequireDynamicStaysFailClosed(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTestPackageJSON(t, root, "dyn", `{"name":"dyn","version":"1.0.0","exports":{".":"./index.js"}}`)
	if err := os.MkdirAll(filepath.Join(root, "node_modules", "dyn"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "node_modules", "dyn", "index.js"), []byte(`const name = "./hidden";
const computed = require(name);
function lazy() {
  return require("./late");
}
if (name) {
  const blocked = require("./block");
}
exports.value = computed;
exports.lazy = lazy;
`), 0o644); err != nil {
		t.Fatal(err)
	}
	inputs := []source.Input{{Path: "main.ts", Text: "import dyn from \"dyn\";\n"}}
	cfg := Config{Root: root, AutoPackageAliases: true}
	if err := ResolvePackageAliases(&cfg, &inputs); err != nil {
		t.Fatal(err)
	}
	text := inputText(inputs, "node_modules/dyn/index.js")
	// Computed, nested, and blocked requires are not rewritten; validation
	// reports TSG1004 for them and the wrapper binding throws at runtime.
	if !strings.Contains(text, "require(name)") ||
		!strings.Contains(text, "require(\"./late\")") ||
		!strings.Contains(text, "require(\"./block\")") {
		t.Fatalf("dynamic/nested require calls were rewritten:\n%s", text)
	}
	if strings.Contains(text, "__ts2goRequire") {
		t.Fatalf("unexpected import bindings for non-literal requires:\n%s", text)
	}
}

func TestFindTopLevelRequireCalls(t *testing.T) {
	t.Parallel()
	src := "// require(\"./comment\") is not a call.\n" +
		"const a = require(\"./a\");\n" +
		"const b = require( \"./b\" );\n" +
		"const c = require(\"node:fs\");\n" +
		"const d = require(computed);\n" +
		"const e = require();\n" +
		"const f = require.resolve(\"./f\");\n" +
		"const g = obj.require(\"./g\");\n" +
		"function h() { return require(\"./h\"); }\n" +
		"const arrow = () => require(\"./arrow\");\n" +
		"const blockArrow = () => { return require(\"./blockArrow\"); };\n" +
		"const mixed = () => (0) + require(\"./mixed\");\n" +
		"if (a) { const i = require(\"./i\"); }\n" +
		"const j = require(`./template`);\n" +
		"const k = \"require(\"./string\")\";\n" +
		"const l = require(\"./l\");\n"
	want := []string{"./a", "./b", "node:fs", "./l"}
	var got []string
	for _, site := range findTopLevelRequireCalls(src) {
		got = append(got, site.spec)
		text := src[site.start:site.end]
		if !strings.HasPrefix(text, "require") || !strings.HasSuffix(text, ")") {
			t.Fatalf("call site %q does not delimit the call expression", text)
		}
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("sites = %v, want %v", got, want)
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
