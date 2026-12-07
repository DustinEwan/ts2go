package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/DustinEwan/ts2go/internal/source"
)

var staticSpecifierPattern = regexp.MustCompile(`(?:\bfrom\s*|\bimport\s*\(?\s*|\bimport\s+)["']([^"']+)["']`)
var jsonAttributePattern = regexp.MustCompile(`(?:\bwith|\bassert)\s*\{\s*type\s*:\s*["']json["']\s*\}`)

// DependencyLock records the identity of one resolved package. Locks are
// deterministic and suitable for inclusion in library manifests and source
// hashes: the digest covers the package manifest and the bytes of every input
// contributed by the package.
type DependencyLock struct {
	Specifier    string   `json:"specifier"`
	Package      string   `json:"package"`
	Version      string   `json:"version,omitempty"`
	MaintainedBy string   `json:"maintainedBy,omitempty"`
	Resolved     string   `json:"resolved"`
	Digest       string   `json:"digest"`
	Inputs       []string `json:"inputs"`
}

// moduleFormat records the Node module system selected for a resolved file by
// the nearest package.json "type" field. It determines which interop shape a
// default import from the package observes, without evaluating package JS.
type moduleFormat string

const (
	moduleESM moduleFormat = "esm"
	moduleCJS moduleFormat = "commonjs"
)

// JSONSpecifier reports whether an import specifier names a JSON document.
// Node requires a `with { type: "json" }` attribute; jiti also accepts a bare
// `.json` specifier.
func JSONSpecifier(spec string) bool {
	return strings.HasSuffix(spec, ".json")
}

// ResolvePackageAliases maps bare package imports to source files under the
// project's node_modules and adds those files to the compiler inputs. Following
// Node's default probing order, a package entry resolves to its TypeScript
// file when one exists and to its JavaScript entry (.js/.cjs/.mjs) otherwise.
// Unresolved imports remain unaliased so validation reports TSG1004 with the
// exact specifier. JSON modules are materialized as TypeScript modules whose
// default export is a frozen-shaped object literal, giving them a runtime
// representation without evaluating arbitrary package JavaScript.
//
// After the top-level aliases are resolved, top-level literal require() calls
// inside CommonJS packages are rewritten into static import bindings (see
// rewriteCJSRequireGraph) so the module graph sees the require edges. The
// rewrite is fail closed: computed specifiers, require cycles, and require()
// of ES modules are hard errors.
func ResolvePackageAliases(cfg *Config, inputs *[]source.Input) error {
	if err := validateConfiguredDependencyLocks(cfg); err != nil {
		return err
	}
	if !cfg.AutoPackageAliases {
		return nil
	}
	aliases := make(map[string]string)
	virtualInputs := make(map[string]string)
	locks := make(map[string]*DependencyLock)
	jsEntry := false
	for _, spec := range collectStaticSpecifiers(*inputs) {
		if target, exists := cfg.ModuleAliases[spec]; exists {
			// A configured alias skips resolution, but a JavaScript alias
			// target is still an explicit import the program must compile,
			// so it participates in the allowJs opt-in like a resolved
			// JavaScript entry.
			if isJavaScriptEntry(target) {
				jsEntry = true
			}
			continue
		}
		rel, lock, _, ok := resolveNodeModuleSpecifier(cfg.Root, spec)
		if !ok {
			continue
		}
		if isJavaScriptEntry(rel) {
			jsEntry = true
		}
		aliases[spec] = rel
		if text, ok := virtualModuleText(cfg.Root, spec, rel); ok {
			virtualInputs[rel] = text
		}
		if lock != nil {
			if existing := locks[lock.Package]; existing != nil {
				existing.Specifier = existing.Specifier + " " + spec
			} else {
				locks[lock.Package] = lock
			}
		}
	}
	if jsEntry {
		// Node-default resolution (or a configured alias) may point an import
		// at a JavaScript file. Discovery gating (allowJs on walked inputs) is
		// a separate concern and already ran, so unrelated walked JavaScript
		// stays out of the program; but a resolved entry is an explicit import
		// target the resolver selected, so the synthesized program opts
		// JavaScript in deterministically instead of relying on the bridge's
		// implicit default. An explicit user allowJs:false is respected.
		ensureAllowJs(cfg)
	}
	if len(aliases) == 0 {
		return nil
	}
	if err := AddModuleAliases(cfg, aliases); err != nil {
		return err
	}
	present := make(map[string]bool, len(*inputs))
	for _, in := range *inputs {
		present[in.Path] = true
	}
	paths := make([]string, 0, len(aliases))
	seen := make(map[string]bool, len(aliases))
	for _, rel := range aliases {
		if !seen[rel] {
			seen[rel] = true
			paths = append(paths, rel)
		}
	}
	sort.Strings(paths)
	for _, rel := range paths {
		if present[rel] {
			continue
		}
		if data, ok := virtualInputs[rel]; ok {
			*inputs = append(*inputs, source.Input{Path: rel, Text: data})
			continue
		}
		data, err := os.ReadFile(filepath.Join(cfg.Root, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		*inputs = append(*inputs, source.Input{Path: rel, Text: string(data)})
	}
	// Rewrite top-level literal require() calls inside the CommonJS packages
	// into static import bindings so the module graph sees the edges. This
	// runs after the inputs exist and before the locks are finalized, so the
	// lock digests cover every file the require graph contributed.
	if err := rewriteCJSRequireGraph(cfg, inputs, locks); err != nil {
		return err
	}
	if len(locks) > 0 {
		if err := finalizeDependencyLocks(cfg.Root, *inputs, locks); err != nil {
			return err
		}
		// Locally resolved locks are accepted. A configured pin for a package
		// this build resolves is refreshed by the deterministic lock; pins for
		// packages the build does not resolve are preserved as-is.
		merged := make(map[string]DependencyLock, len(cfg.DependencyLocks)+len(locks))
		for name, lock := range cfg.DependencyLocks {
			merged[name] = lock
		}
		for name, lock := range locks {
			merged[name] = *lock
		}
		cfg.DependencyLocks = merged
	}
	return nil
}

// validateConfiguredDependencyLocks fails closed on dependency locks that do
// not describe a locally resolved package. Locks are generated by local
// node_modules resolution; a configured pin whose resolved target is a remote
// URL, an absolute path, or anything outside node_modules cannot be verified
// offline and is rejected.
func validateConfiguredDependencyLocks(cfg *Config) error {
	names := make([]string, 0, len(cfg.DependencyLocks))
	for name := range cfg.DependencyLocks {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		lock := cfg.DependencyLocks[name]
		target := filepath.ToSlash(filepath.Clean(lock.Resolved))
		if lock.Resolved == "" || strings.Contains(target, "://") || filepath.IsAbs(lock.Resolved) ||
			target == ".." || strings.HasPrefix(target, "../") || !strings.HasPrefix(target, "node_modules/") {
			return fmt.Errorf("dependencyLocks[%q]: resolved target %q is remote or outside node_modules; only locally resolved packages are accepted", name, lock.Resolved)
		}
	}
	return nil
}

func collectStaticSpecifiers(inputs []source.Input) []string {
	set := make(map[string]bool)
	for _, in := range inputs {
		for _, match := range staticSpecifierPattern.FindAllStringSubmatch(in.Text, -1) {
			spec := match[1]
			if spec == "" || strings.HasPrefix(spec, ".") || strings.HasPrefix(spec, "node:") || strings.HasPrefix(spec, "#") {
				continue
			}
			set[spec] = true
		}
	}
	out := make([]string, 0, len(set))
	for spec := range set {
		out = append(out, spec)
	}
	sort.Strings(out)
	return out
}

type resolvedModule struct {
	path   string
	text   string
	json   bool
	format moduleFormat
}

// packageFormat returns the module system applied to files in a package.
// Node uses the nearest package.json "type"; a missing field means CommonJS.
func packageFormat(pkg map[string]any) moduleFormat {
	if value, ok := pkg["type"].(string); ok && value == "module" {
		return moduleESM
	}
	return moduleCJS
}

// validExportName rejects reserved words and identifiers that cannot appear
// after `import { ... }`, keeping generated interop sources type-checkable.
func validExportName(name string) bool {
	if name == "" || strings.ContainsAny(name, " \t\n\r/\\.-") {
		return false
	}
	for i, r := range name {
		if i == 0 && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && r != '_' && r != '$' {
			return false
		}
		if i > 0 && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_' && r != '$' {
			return false
		}
	}
	switch name {
	case "default", "class", "const", "enum", "export", "extends", "function", "import", "in", "instanceof", "let", "new", "null", "super", "this", "throw", "true", "false", "try", "typeof", "var", "void", "while", "with", "yield", "await", "implements", "interface", "package", "private", "protected", "public", "static":
		return false
	}
	return true
}

// resolveNodeModuleSpecifier resolves one bare specifier inside node_modules.
// The returned lock, when non-nil, captures the package identity used for
// artifact verification. Entry probing follows Node's default order: the
// TypeScript family first, then JavaScript entries (.js/.cjs/.mjs), so
// JS-only packages resolve instead of failing closed at validation.
func resolveNodeModuleSpecifier(root, spec string) (string, *DependencyLock, moduleFormat, bool) {
	pkgName, subpath := splitPackageSpecifier(spec)
	if pkgName == "" {
		return "", nil, "", false
	}
	pkgDir := filepath.Join(root, "node_modules", filepath.FromSlash(pkgName))
	pkgData, err := os.ReadFile(filepath.Join(pkgDir, "package.json"))
	if err != nil {
		return "", nil, "", false
	}
	var pkg map[string]any
	if err := json.Unmarshal(pkgData, &pkg); err != nil {
		return "", nil, "", false
	}
	// #imports are private to the package that declares them, never to a
	// consumer importing the package by its public name.
	_ = pkg
	format := packageFormat(pkg)

	resolved := resolveModuleTarget(pkg, pkgDir, root, spec, subpath, false)
	if resolved == nil {
		resolved = resolveModuleTarget(pkg, pkgDir, root, spec, subpath, true)
	}
	if resolved == nil {
		return "", nil, "", false
	}
	resolved.format = format

	var rel string
	if filepath.IsAbs(resolved.path) {
		absolute, err := filepath.Rel(root, resolved.path)
		if err != nil || absolute == ".." || strings.HasPrefix(absolute, ".."+string(filepath.Separator)) {
			return "", nil, "", false
		}
		rel = filepath.ToSlash(absolute)
	} else {
		rel = filepath.ToSlash(filepath.Clean(resolved.path))
	}
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return "", nil, "", false
	}
	lock := &DependencyLock{
		Specifier: spec,
		Package:   pkgName,
		Resolved:  rel,
	}
	if version, ok := pkg["version"].(string); ok {
		lock.Version = version
	}
	if version, ok := lockFromPackageLock(root, pkgName); ok {
		if lock.Version == "" {
			lock.Version = version
		}
	}
	return rel, lock, format, true
}

// resolveModuleTarget performs one resolution pass. The imports pass looks up
// subpath keys from the package's own "imports" map; the exports pass uses
// "exports", then legacy fields and path fallbacks.
func resolveModuleTarget(pkg map[string]any, pkgDir, root, spec, subpath string, importsPass bool) *resolvedModule {
	var candidates []string
	if importsPass {
		key := spec
		if imports, ok := pkg["imports"].(map[string]any); ok {
			candidates = exportTargets(imports[key])
		}
	} else {
		exports := pkg["exports"]
		if table, ok := exports.(map[string]any); ok {
			key := "."
			if subpath != "" {
				if strings.HasPrefix(subpath, "..") {
					return nil
				}
				key = "./" + subpath
			}
			if value, found := table[key]; found {
				exports = value
			} else if subpath != "" {
				exports = nil
			} else if value, found := table["default"]; found {
				exports = value
			} else {
				exports = nil
			}
		}
		candidates = exportTargets(exports)
		if len(candidates) == 0 && subpath != "" {
			candidates = []string{"./" + subpath, subpath}
		}
		if len(candidates) == 0 {
			for _, field := range []string{"types", "module", "main"} {
				if value, ok := pkg[field].(string); ok && value != "" {
					candidates = append(candidates, value)
				}
			}
			// Directory index probing follows Node's order: index.ts first,
			// then the JavaScript entries index.js, index.cjs, index.mjs.
			candidates = append(candidates, "index.ts", "index.js", "index.cjs", "index.mjs")
		}
	}
	for _, candidate := range candidates {
		if strings.HasSuffix(candidate, ".json") {
			abs, ok := firstJSONFile(pkgDir, candidate)
			if !ok {
				continue
			}
			module, err := materializeJSONModule(root, abs)
			if err != nil {
				continue
			}
			return module
		}
		// Node's default probing order: the TypeScript family first, then the
		// sibling JavaScript entries. A TypeScript entry always wins when both
		// exist; a JS-only package resolves through firstJavaScriptFile.
		if abs, ok := firstTypeScriptFile(pkgDir, candidate); ok {
			return &resolvedModule{path: abs, format: packageFormat(pkg)}
		}
		if abs, ok := firstJavaScriptFile(pkgDir, candidate); ok {
			return &resolvedModule{path: abs, format: packageFormat(pkg)}
		}
	}
	return nil
}

func exportTargets(value any) []string {
	return collectExportTargets(value, nil, 0)
}

func collectExportTargets(value any, out []string, depth int) []string {
	if depth > 8 {
		return out
	}
	switch typed := value.(type) {
	case string:
		if typed != "" {
			return append(out, typed)
		}
	case []any:
		for _, item := range typed {
			out = collectExportTargets(item, out, depth+1)
		}
	case map[string]any:
		for _, key := range []string{"import", "types", "default", "node"} {
			out = collectExportTargets(typed[key], out, depth+1)
		}
	}
	return out
}

func lockFromPackageLock(root, pkgName string) (string, bool) {
	data, err := os.ReadFile(filepath.Join(root, "package-lock.json"))
	if err != nil {
		return "", false
	}
	var lock struct {
		Packages map[string]struct {
			Version   string `json:"version"`
			Resolved  string `json:"resolved"`
			Integrity string `json:"integrity"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		return "", false
	}
	entry, ok := lock.Packages["node_modules/"+pkgName]
	if !ok || entry.Version == "" {
		return "", false
	}
	return entry.Version, true
}

func finalizeDependencyLocks(root string, inputs []source.Input, locks map[string]*DependencyLock) error {
	for _, lock := range locks {
		// The lock covers every input the package contributed, including files
		// reached through the require graph rather than a top-level specifier.
		prefix := "node_modules/" + lock.Package + "/"
		set := map[string]bool{}
		for _, input := range inputs {
			if strings.HasPrefix(input.Path, prefix) {
				set[input.Path] = true
			}
		}
		set[lock.Resolved] = true
		paths := make([]string, 0, len(set))
		for path := range set {
			paths = append(paths, path)
		}
		sort.Strings(paths)
		lock.Inputs = paths
		h := sha256.New()
		for _, path := range paths {
			fmt.Fprintf(h, "%s\x00", path)
			data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
			if err != nil {
				// Materialized JSON modules have no original file at this path.
				if text := inputText(inputs, path); text != "" {
					fmt.Fprintf(h, "%s\x00", text)
					continue
				}
				return err
			}
			h.Write(data)
			fmt.Fprint(h, "\x00")
		}
		lock.Digest = hex.EncodeToString(h.Sum(nil))
	}
	return nil
}

func inputText(inputs []source.Input, path string) string {
	for _, in := range inputs {
		if in.Path == path {
			return in.Text
		}
	}
	return ""
}

func splitPackageSpecifier(spec string) (string, string) {
	if strings.HasPrefix(spec, "@") {
		parts := strings.SplitN(spec, "/", 3)
		if len(parts) < 2 || parts[1] == "" {
			return "", ""
		}
		name := parts[0] + "/" + parts[1]
		if len(parts) == 2 {
			return name, ""
		}
		return name, parts[2]
	}
	parts := strings.SplitN(spec, "/", 2)
	if parts[0] == "" {
		return "", ""
	}
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], parts[1]
}

func packageExportTarget(pkg map[string]any, subpath string) string {
	key := "."
	if subpath != "" {
		if strings.HasPrefix(subpath, "..") {
			return ""
		}
		key = "./" + subpath
	}
	exports, ok := pkg["exports"]
	if ok {
		var value any
		switch typed := exports.(type) {
		case map[string]any:
			value = typed[key]
			if value == nil {
				if subpath == "" {
					value = typed["default"]
				} else {
					return ""
				}
			}
		default:
			value = typed
		}
		if target := selectExportTarget(value); target != "" {
			return target
		}
	}
	if subpath == "" {
		for _, field := range []string{"types", "module", "main"} {
			if value, ok := pkg[field].(string); ok && value != "" {
				return value
			}
		}
		return "index.ts"
	}
	return subpath
}

func selectExportTarget(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case []any:
		for _, item := range typed {
			if target := selectExportTarget(item); target != "" {
				return target
			}
		}
	case map[string]any:
		for _, key := range []string{"import", "types", "default", "node"} {
			if target := selectExportTarget(typed[key]); target != "" {
				return target
			}
		}
	}
	return ""
}

func firstTypeScriptFile(pkgDir, candidate string) (string, bool) {
	candidate = filepath.FromSlash(strings.TrimPrefix(candidate, "./"))
	if filepath.IsAbs(candidate) || candidate == ".." || strings.HasPrefix(candidate, ".."+string(filepath.Separator)) {
		return "", false
	}
	abs := filepath.Join(pkgDir, candidate)
	var attempts []string
	switch {
	case strings.HasSuffix(candidate, ".js"):
		attempts = append(attempts, strings.TrimSuffix(abs, ".js")+".ts")
	case strings.HasSuffix(candidate, ".cjs"):
		attempts = append(attempts, strings.TrimSuffix(abs, ".cjs")+".cts")
	case strings.HasSuffix(candidate, ".mjs"):
		attempts = append(attempts, strings.TrimSuffix(abs, ".mjs")+".mts")
	case strings.HasSuffix(candidate, ".ts"):
		attempts = append(attempts, abs)
	case strings.HasSuffix(candidate, ".json"):
		attempts = append(attempts, abs)
	default:
		attempts = append(attempts, abs+".ts", filepath.Join(abs, "index.ts"))
	}
	for _, path := range attempts {
		info, err := os.Stat(path)
		if err == nil && info.Mode().IsRegular() && !strings.HasSuffix(path, ".d.ts") {
			return path, true
		}
	}
	return "", false
}

// firstJavaScriptFile probes the JavaScript entries for one candidate after
// the TypeScript family has been exhausted, mirroring Node's default order:
// explicit .js/.cjs/.mjs candidates resolve to the exact file, while
// extensionless candidates probe the file with each JavaScript extension
// first and the directory index (index.js, index.cjs, index.mjs) second.
func firstJavaScriptFile(pkgDir, candidate string) (string, bool) {
	candidate = filepath.FromSlash(strings.TrimPrefix(candidate, "./"))
	if filepath.IsAbs(candidate) || candidate == ".." || strings.HasPrefix(candidate, ".."+string(filepath.Separator)) {
		return "", false
	}
	abs := filepath.Join(pkgDir, candidate)
	var attempts []string
	switch {
	case strings.HasSuffix(candidate, ".js"), strings.HasSuffix(candidate, ".cjs"), strings.HasSuffix(candidate, ".mjs"):
		attempts = append(attempts, abs)
	default:
		attempts = append(attempts,
			abs+".js", abs+".cjs", abs+".mjs",
			filepath.Join(abs, "index.js"), filepath.Join(abs, "index.cjs"), filepath.Join(abs, "index.mjs"),
		)
	}
	for _, path := range attempts {
		info, err := os.Stat(path)
		if err == nil && info.Mode().IsRegular() {
			return path, true
		}
	}
	return "", false
}

// isJavaScriptEntry reports whether a resolved package path is a JavaScript
// entry (.js/.cjs/.mjs) rather than a TypeScript or declaration file.
func isJavaScriptEntry(rel string) bool {
	return strings.HasSuffix(rel, ".js") || strings.HasSuffix(rel, ".cjs") || strings.HasSuffix(rel, ".mjs")
}

func firstJSONFile(pkgDir, candidate string) (string, bool) {
	candidate = filepath.FromSlash(strings.TrimPrefix(candidate, "./"))
	if filepath.IsAbs(candidate) || candidate == ".." || strings.HasPrefix(candidate, ".."+string(filepath.Separator)) {
		return "", false
	}
	abs := filepath.Join(pkgDir, candidate)
	info, err := os.Stat(abs)
	if err == nil && info.Mode().IsRegular() {
		return abs, true
	}
	return "", false
}

// virtualModuleText returns deterministic TypeScript for package modules that
// cannot be represented by their on-disk source alone. JSON documents become
// emitted const declarations so their evaluation order matches Node's module
// graph: every dependency body runs before its importer. CommonJS packages
// are represented by an object-shaped default export when their module.exports
// assignments are statically recognizable; ESM packages keep their real
// default and named exports.
func virtualModuleText(root, spec, rel string) (string, bool) {
	pkgName, subpath := splitPackageSpecifier(spec)
	if pkgName == "" {
		return "", false
	}
	pkgDir := filepath.Join(root, "node_modules", filepath.FromSlash(pkgName))
	pkgData, err := os.ReadFile(filepath.Join(pkgDir, "package.json"))
	if err != nil {
		return "", false
	}
	var pkg map[string]any
	if err := json.Unmarshal(pkgData, &pkg); err != nil {
		return "", false
	}
	format := packageFormat(pkg)
	if isCommonJSFile(root, rel, format) {
		if text, ok := cjsModuleSource(root, rel); ok {
			return text, true
		}
	}
	exports, _ := pkg["exports"].(map[string]any)
	target, _ := exports["./"+subpath].(string)
	if !strings.HasSuffix(target, ".json") {
		return "", false
	}
	module, err := materializeJSONModule(root, filepath.Join(pkgDir, filepath.FromSlash(strings.TrimPrefix(target, "./"))))
	if err != nil || module == nil || module.path != rel {
		return "", false
	}
	return module.text, true
}

// isCommonJSFile reports whether a resolved entry should receive the CommonJS
// module wrapper. A ".cjs" file is always a CommonJS candidate; a ".js" or
// ".ts" file is one only when its package does not opt into ESM with "type":
// "module". A candidate that uses ESM import/export syntax is really an ES
// module even inside a CommonJS package, so it is left untouched (wrapping it
// would place import/export inside a function body). ".mjs" is never wrapped.
func isCommonJSFile(root, rel string, format moduleFormat) bool {
	cjsCandidate := strings.HasSuffix(rel, ".cjs") ||
		(format == moduleCJS && (strings.HasSuffix(rel, ".js") || strings.HasSuffix(rel, ".ts")))
	if !cjsCandidate {
		return false
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return false
	}
	return !usesESModuleSyntax(string(data))
}

// esmSyntaxPattern matches an ES module import/export statement at the start of
// a line, used to tell whether a CommonJS-package ".ts" file is really written
// as an ES module (and therefore must not receive the CJS wrapper).
var esmSyntaxPattern = regexp.MustCompile(`(?m)^\s*(?:import|export)[\s(*{"']`)

func usesESModuleSyntax(src string) bool {
	return esmSyntaxPattern.MatchString(src)
}

// cjsModuleSource wraps a resolved CommonJS module in the fixed Node module
// wrapper shape. The original source runs verbatim inside a function whose
// parameters are (module, exports, require, __filename, __dirname), so those
// names are real bindings instead of unresolved globals. The module object's
// final module.exports becomes the default export, and named re-exports
// detected statically (cjs-module-lexer style) are re-exposed as ESM named
// exports so `import { x } from "pkg"` resolves. The wrapper is assigned to a
// variable, so the module body is evaluated during initialization, before any
// importer reads its exports.
func cjsModuleSource(root, rel string) (string, bool) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return "", false
	}
	return cjsModuleSourceText(rel, string(data)), true
}

// cjsModuleSourceText wraps one CommonJS module source in the fixed Node
// module wrapper shape. It is the synthesis core shared by the alias pass and
// the require-graph rewrite.
func cjsModuleSourceText(rel, src string) string {
	named := detectCJSNamedExports(src)
	filename := filepath.ToSlash(rel)
	dirname := filepath.ToSlash(filepath.Dir(filepath.FromSlash(rel)))
	var b strings.Builder
	b.WriteString("const __ts2goCJSModule = { exports: {} };\n")
	b.WriteString("const __ts2goCJSRequire = function () {\n")
	b.WriteString("\tthrow \"ts2go: require() requires a static string specifier\";\n")
	b.WriteString("};\n")
	b.WriteString("const __ts2goCJSExports = (function (module: any, exports: any, require: any, __filename: any, __dirname: any) {\n")
	b.WriteString(src)
	if !strings.HasSuffix(src, "\n") {
		b.WriteByte('\n')
	}
	b.WriteString("return module.exports;\n")
	fmt.Fprintf(&b, "})(__ts2goCJSModule, __ts2goCJSModule.exports, __ts2goCJSRequire, %s, %s);\n",
		strconv.Quote(filename), strconv.Quote(dirname))
	b.WriteString("export default __ts2goCJSExports;\n")
	for _, name := range named {
		fmt.Fprintf(&b, "export const %s = __ts2goCJSExports.%s;\n", name, name)
	}
	return b.String()
}

// ensureAllowJs opts the synthesized program into JavaScript inputs. It is
// idempotent and safe to call from any resolution pass. An explicit user
// allowJs:false is respected: the user opted JavaScript out, and the
// fail-closed diagnostics apply to resolved JavaScript entries instead.
func ensureAllowJs(cfg *Config) {
	if cfg.CompilerOptions == nil {
		cfg.CompilerOptions = map[string]any{}
	}
	if explicit, ok := cfg.CompilerOptions["allowJs"].(bool); ok && !explicit {
		return
	}
	cfg.CompilerOptions["allowJs"] = true
}

// cjsWrapperMarker is a token unique to the synthesized CommonJS module
// wrapper. It identifies inputs that received the wrapper so the require
// rewrite only touches wrapped CommonJS packages.
const cjsWrapperMarker = "__ts2goCJSModule"

// requireCallSite records one literal require("spec") call expression found at
// the top level of a CommonJS module source.
type requireCallSite struct {
	start int // byte offset of the "require" token
	end   int // byte offset just past the closing ")"
	spec  string
}

// findTopLevelRequireCalls returns the literal require("spec") call expressions
// that appear at the top level of src, in source order. A call counts as top
// level when it is not nested inside any brace-delimited block and not inside
// an expression-bodied arrow function. require() calls with computed or
// non-string specifiers, calls nested in functions, blocks, or template
// literals, and property accesses such as require.resolve are not reported:
// they stay fail closed (validation reports TSG1004, and the wrapper's require
// binding throws if one ever reaches runtime).
func findTopLevelRequireCalls(src string) []requireCallSite {
	var sites []requireCallSite
	depth := 0
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case c == '"' || c == '\'':
			i = skipJSQuoted(src, i)
		case c == '`':
			i = skipJSTemplate(src, i)
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			i += 2
			for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			if i+1 < len(src) {
				i += 2
			} else {
				i = len(src)
			}
		case c == '{':
			depth++
			i++
		case c == '}':
			depth--
			i++
		case c == '=' && i+1 < len(src) && src[i+1] == '>':
			j := skipJSSpace(src, i+2)
			if j < len(src) && src[j] == '{' {
				i += 2
				continue
			}
			i = skipJSArrowBody(src, i+2)
		case jsIdentStartAt(src, i) && (i == 0 || !jsIdentPartAt(src, i-1)):
			name, next := readJSIdent(src, i)
			if name == "require" && (i == 0 || src[i-1] != '.') {
				if site, ok := parseRequireCall(src, i, next); ok && depth == 0 {
					sites = append(sites, site)
				}
			}
			i = next
		default:
			i++
		}
	}
	return sites
}

// parseRequireCall reports whether src[next:] begins the argument list of a
// require call whose single argument is a string literal, and returns the call
// site. The identifier token starts at src[start].
func parseRequireCall(src string, start, next int) (requireCallSite, bool) {
	j := skipJSSpace(src, next)
	if j >= len(src) || src[j] != '(' {
		return requireCallSite{}, false
	}
	k := skipJSSpace(src, j+1)
	if k >= len(src) || (src[k] != '"' && src[k] != '\'') {
		return requireCallSite{}, false
	}
	spec, after := readJSStringLit(src, k)
	if after == k {
		return requireCallSite{}, false
	}
	m := skipJSSpace(src, after)
	if m >= len(src) || src[m] != ')' {
		return requireCallSite{}, false
	}
	return requireCallSite{start: start, end: m + 1, spec: spec}, true
}

// skipJSArrowBody returns the index just past an expression-bodied arrow
// function body beginning at src[i]. The body extends to the end of its
// statement (';' or newline) at nesting depth zero. Delimiters inside the body
// are balanced, so a depth-zero closing delimiter is treated as an ordinary
// character and scanning continues; this keeps constructs such as
// "() => (a) + require(\"x\")" inside the skipped body.
func skipJSArrowBody(src string, i int) int {
	i = skipJSSpace(src, i)
	depth := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == '"' || c == '\'':
			i = skipJSQuoted(src, i)
		case c == '`':
			i = skipJSTemplate(src, i)
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			i += 2
			for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			if i+1 < len(src) {
				i += 2
			} else {
				return len(src)
			}
		case c == '(' || c == '[' || c == '{':
			depth++
			i++
		case c == ')' || c == ']' || c == '}':
			if depth > 0 {
				depth--
			}
			i++
		case (c == ';' || c == '\n') && depth == 0:
			return i + 1
		default:
			i++
		}
	}
	return i
}

// rewriteCJSRequireGraph rewrites top-level literal require() calls inside the
// CommonJS packages that already received the Node module wrapper into static
// import bindings, so the existing module graph machinery sees the require
// edges. Each rewritten call becomes
//
//	import __ts2goRequireN from "<specifier>";
//
// at the top of the synthesized module, and the call expression inside the
// wrapper body is replaced by the binding. Dependencies are processed in
// post-order (a dependency's wrapper is finalized before its dependent's
// rewrite is emitted), and modules are visited in sorted path order, so the
// result is deterministic.
//
// The rewrite is fail closed:
//   - only literal string specifiers are rewritten; anything computed stays a
//     require() call and fails closed downstream (TSG1004 at validation);
//   - a require cycle is a hard error naming the cycle chain;
//   - require() of an ES module package is a hard error;
//   - specifiers that cannot be resolved inside node_modules are hard errors.
func rewriteCJSRequireGraph(cfg *Config, inputs *[]source.Input, locks map[string]*DependencyLock) error {
	r := &requireGraphRewriter{
		root:   cfg.Root,
		cfg:    cfg,
		inputs: inputs,
		locks:  locks,
		done:   map[string]bool{},
	}
	rels := make([]string, 0, len(*inputs))
	for _, in := range *inputs {
		if isCJSWrappedInput(in) {
			rels = append(rels, in.Path)
		}
	}
	sort.Strings(rels)
	for _, rel := range rels {
		if err := r.process(rel); err != nil {
			return err
		}
	}
	return nil
}

// isCJSWrappedInput reports whether an input is a node_modules file that
// received the CommonJS module wrapper.
func isCJSWrappedInput(in source.Input) bool {
	return strings.HasPrefix(in.Path, "node_modules/") && strings.Contains(in.Text, cjsWrapperMarker)
}

type requireGraphRewriter struct {
	root   string
	cfg    *Config
	inputs *[]source.Input
	locks  map[string]*DependencyLock
	done   map[string]bool
	stack  []string
}

// process finalizes the input for rel: it resolves and rewrites rel's
// top-level literal require() calls (recursing into each dependency first),
// then stores the wrapped module text. rel is expected to exist on disk under
// root.
func (r *requireGraphRewriter) process(rel string) error {
	// The cycle check runs before the done check: a module currently on the
	// stack is a cycle even though its rewrite has not completed.
	for i, s := range r.stack {
		if s == rel {
			chain := append(append([]string{}, r.stack[i:]...), rel)
			return fmt.Errorf("require cycle detected: %s", strings.Join(chain, " -> "))
		}
	}
	if r.done[rel] {
		return nil
	}
	r.stack = append(r.stack, rel)
	defer func() { r.stack = r.stack[:len(r.stack)-1] }()

	data, err := os.ReadFile(filepath.Join(r.root, filepath.FromSlash(rel)))
	if err != nil {
		return err
	}
	src := string(data)
	sites := findTopLevelRequireCalls(src)
	var imports []string
	if len(sites) > 0 {
		for idx, site := range sites {
			depRel, format, err := r.resolveTarget(rel, site.spec)
			if err != nil {
				return fmt.Errorf("%s: require(%q): %w", rel, site.spec, err)
			}
			if !isCommonJSFile(r.root, depRel, format) {
				return fmt.Errorf("%s: require(%q) resolves to the ES module %s; require() of ES modules is unsupported",
					rel, site.spec, depRel)
			}
			// Post-order: the dependency's wrapper is finalized before this
			// module's rewrite is emitted.
			if err := r.process(depRel); err != nil {
				return err
			}
			binding := fmt.Sprintf("__ts2goRequire%d", idx+1)
			imports = append(imports, "import "+binding+" from "+strconv.Quote(site.spec)+";")
		}
		// Apply replacements back-to-front so earlier offsets stay valid.
		for i := len(sites) - 1; i >= 0; i-- {
			binding := fmt.Sprintf("__ts2goRequire%d", i+1)
			src = src[:sites[i].start] + binding + src[sites[i].end:]
		}
	}
	wrapped := cjsModuleSourceText(rel, src)
	if len(imports) > 0 {
		wrapped = strings.Join(imports, "\n") + "\n" + wrapped
	}
	r.setInput(rel, wrapped)
	r.done[rel] = true
	return nil
}

// resolveTarget resolves one require specifier from the package file fromRel.
// Relative specifiers resolve against fromRel's directory; bare specifiers go
// through the same Node-default probing as top-level imports and register a
// module alias so the emitted import resolves. JSON targets are rejected:
// require() of JSON has no synthesized representation yet.
func (r *requireGraphRewriter) resolveTarget(fromRel, spec string) (string, moduleFormat, error) {
	if spec == "" {
		return "", "", fmt.Errorf("has an empty specifier")
	}
	if strings.HasPrefix(spec, ".") {
		return resolveRelativeRequire(r.root, fromRel, spec)
	}
	if strings.HasPrefix(spec, "node:") || strings.HasPrefix(spec, "#") {
		return "", "", fmt.Errorf("specifier %q is unsupported", spec)
	}
	if strings.HasSuffix(spec, ".json") {
		return "", "", fmt.Errorf("require() of the JSON module %q is unsupported", spec)
	}
	rel, lock, format, ok := resolveNodeModuleSpecifier(r.root, spec)
	if !ok {
		return "", "", fmt.Errorf("specifier %q could not be resolved inside node_modules", spec)
	}
	if _, exists := r.cfg.ModuleAliases[spec]; !exists {
		if err := AddModuleAliases(r.cfg, map[string]string{spec: rel}); err != nil {
			return "", "", err
		}
	}
	if lock != nil {
		if existing := r.locks[lock.Package]; existing != nil {
			if !strings.Contains(" "+existing.Specifier+" ", " "+spec+" ") {
				existing.Specifier = strings.TrimSpace(existing.Specifier + " " + spec)
			}
		} else {
			r.locks[lock.Package] = lock
		}
	}
	return rel, format, nil
}

// setInput stores the synthesized module text for rel, appending it as a new
// compiler input when the file was not already contributed by the alias pass.
func (r *requireGraphRewriter) setInput(rel, text string) {
	for i := range *r.inputs {
		if (*r.inputs)[i].Path == rel {
			(*r.inputs)[i].Text = text
			return
		}
	}
	*r.inputs = append(*r.inputs, source.Input{Path: rel, Text: text})
	if isJavaScriptEntry(rel) {
		ensureAllowJs(r.cfg)
	}
}

// resolveRelativeRequire resolves a relative require specifier from the
// package file fromRel. The target must stay inside node_modules; probing
// mirrors the package resolver (TypeScript family first, then the JavaScript
// entries, then directory indexes). JSON targets are rejected.
func resolveRelativeRequire(root, fromRel, spec string) (string, moduleFormat, error) {
	target := path.Join(path.Dir(fromRel), spec)
	if target == ".." || strings.HasPrefix(target, "../") || !strings.HasPrefix(target, "node_modules/") {
		return "", "", fmt.Errorf("resolves outside node_modules")
	}
	if strings.HasSuffix(target, ".json") {
		return "", "", fmt.Errorf("require() of the JSON module %s is unsupported", target)
	}
	format := packageFormatAt(root, target)
	dir, base := path.Split(target)
	pkgDir := filepath.Join(root, filepath.FromSlash(dir))
	for _, probe := range []func(string, string) (string, bool){firstTypeScriptFile, firstJavaScriptFile} {
		if abs, ok := probe(pkgDir, base); ok {
			rel, err := filepath.Rel(root, abs)
			if err != nil {
				return "", "", err
			}
			return filepath.ToSlash(filepath.Clean(rel)), format, nil
		}
	}
	return "", "", fmt.Errorf("specifier %q could not be resolved relative to %s", spec, fromRel)
}

// packageFormatAt returns the module format of the nearest package.json above
// rel, mirroring Node's "type" lookup. Without a package.json the CommonJS
// default applies.
func packageFormatAt(root, rel string) moduleFormat {
	dir := path.Dir(rel)
	for dir != "" && dir != "." && dir != "/" {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(dir), "package.json"))
		if err == nil {
			var pkg map[string]any
			if err := json.Unmarshal(data, &pkg); err == nil {
				return packageFormat(pkg)
			}
		}
		parent := path.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return moduleCJS
}

// detectCJSNamedExports statically detects the named exports a CommonJS module
// exposes, using the shapes cjs-module-lexer recognizes: `exports.x =`,
// `module.exports.x =`, and the object-literal keys of `module.exports = {...}`.
// Detection is conservative and skips strings, template literals, and comments;
// anything ambiguous is ignored, so a missed name fails closed at validation
// (the importer's `import { x }` finds no matching export) instead of emitting
// a wrong binding.
func detectCJSNamedExports(src string) []string {
	set := make(map[string]bool)
	for i := 0; i < len(src); {
		switch src[i] {
		case '"', '\'':
			i = skipJSQuoted(src, i)
			continue
		case '`':
			i = skipJSTemplate(src, i)
			continue
		case '/':
			if i+1 < len(src) && src[i+1] == '/' {
				for i < len(src) && src[i] != '\n' {
					i++
				}
				continue
			}
			if i+1 < len(src) && src[i+1] == '*' {
				i += 2
				for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
					i++
				}
				if i+1 < len(src) {
					i += 2
				} else {
					i = len(src)
				}
				continue
			}
			i++
			continue
		}
		if strings.HasPrefix(src[i:], "module.exports") && !jsIdentPartAt(src, i+len("module.exports")) {
			i = scanModuleExports(src, i, set)
			continue
		}
		if (i == 0 || !jsIdentPartAt(src, i-1)) && strings.HasPrefix(src[i:], "exports") && !jsIdentPartAt(src, i+len("exports")) {
			i = scanExportsDot(src, i, set)
			continue
		}
		i++
	}
	named := make([]string, 0, len(set))
	for name := range set {
		named = append(named, name)
	}
	sort.Strings(named)
	return named
}

// scanModuleExports handles `module.exports.NAME =` and `module.exports = {...}`
// beginning at the "module" of a "module.exports" token. It returns the index
// just past the consumed token.
func scanModuleExports(src string, i int, set map[string]bool) int {
	after := i + len("module.exports")
	j := skipJSSpace(src, after)
	if j < len(src) && src[j] == '.' {
		name, next := readJSIdent(src, skipJSSpace(src, j+1))
		if name != "" && validExportName(name) && jsAssignAt(src, skipJSSpace(src, next)) {
			set[name] = true
		}
		return after
	}
	if jsAssignAt(src, j) {
		if k := skipJSSpace(src, j+1); k < len(src) && src[k] == '{' {
			for _, name := range cjsObjectLiteralKeys(src, k) {
				if validExportName(name) {
					set[name] = true
				}
			}
		}
	}
	return after
}

// scanExportsDot handles a standalone `exports.NAME =` assignment beginning at
// the "exports" token. It returns the index just past the consumed token.
func scanExportsDot(src string, i int, set map[string]bool) int {
	after := i + len("exports")
	if j := skipJSSpace(src, after); j < len(src) && src[j] == '.' {
		name, next := readJSIdent(src, skipJSSpace(src, j+1))
		if name != "" && validExportName(name) && jsAssignAt(src, skipJSSpace(src, next)) {
			set[name] = true
		}
	}
	return after
}

// cjsObjectLiteralKeys returns the top-level property names of the object
// literal beginning at src[open] == '{'. It tracks nesting and string state so
// only direct keys are reported; ambiguous content yields no key (fail closed).
func cjsObjectLiteralKeys(src string, open int) []string {
	if open >= len(src) || src[open] != '{' {
		return nil
	}
	var keys []string
	depth := 0
	expectKey := true
	for i := open; i < len(src); {
		c := src[i]
		switch {
		case c == '"' || c == '\'':
			str, next := readJSStringLit(src, i)
			if depth == 1 && expectKey && str != "" {
				keys = append(keys, str)
			}
			expectKey = false
			i = next
		case c == '`':
			i = skipJSTemplate(src, i)
			expectKey = false
		case c == '{' || c == '(' || c == '[':
			depth++
			i++
		case c == '}' || c == ')' || c == ']':
			depth--
			if depth == 0 {
				return keys
			}
			i++
		case c == ',':
			if depth == 1 {
				expectKey = true
			}
			i++
		case c == ':':
			expectKey = false
			i++
		case c == '.' && depth == 1 && expectKey && i+2 < len(src) && src[i+1] == '.' && src[i+2] == '.':
			// Spread element: not a key; skip the ellipsis and keep scanning.
			expectKey = false
			i += 3
		case isJSSpaceChar(c):
			i++
		case jsIdentStartAt(src, i):
			name, next := readJSIdent(src, i)
			if depth == 1 && expectKey && validExportName(name) {
				keys = append(keys, name)
			}
			expectKey = false
			i = next
		default:
			expectKey = false
			i++
		}
	}
	return keys
}

// jsAssignAt reports whether src[i] begins a single '=' assignment (not '==' or
// '==='), which is how a CommonJS export assignment is distinguished from a
// comparison.
func jsAssignAt(src string, i int) bool {
	return i < len(src) && src[i] == '=' && (i+1 >= len(src) || src[i+1] != '=')
}

func isJSSpaceChar(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}

func skipJSSpace(src string, i int) int {
	for i < len(src) && isJSSpaceChar(src[i]) {
		i++
	}
	return i
}

func jsIdentStartAt(src string, i int) bool {
	if i < 0 || i >= len(src) {
		return false
	}
	c := src[i]
	return c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func jsIdentPartAt(src string, i int) bool {
	if i < 0 || i >= len(src) {
		return false
	}
	c := src[i]
	return c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func readJSIdent(src string, i int) (string, int) {
	if !jsIdentStartAt(src, i) {
		return "", i
	}
	start := i
	i++
	for i < len(src) && jsIdentPartAt(src, i) {
		i++
	}
	return src[start:i], i
}

// readJSStringLit returns the raw contents of the string literal at src[i] and
// the index just past its closing quote. It returns ("", i) for an unterminated
// literal. Escape sequences are not decoded; callers only use simple keys.
func readJSStringLit(src string, i int) (string, int) {
	quote := src[i]
	start := i + 1
	for j := start; j < len(src); j++ {
		if src[j] == '\\' {
			j++
			continue
		}
		if src[j] == quote {
			return src[start:j], j + 1
		}
		if src[j] == '\n' {
			return "", i
		}
	}
	return "", i
}

// skipJSQuoted returns the index just past the single- or double-quoted string
// literal at src[i].
func skipJSQuoted(src string, i int) int {
	_, next := readJSStringLit(src, i)
	if next == i {
		return i + 1
	}
	return next
}

// skipJSTemplate returns the index just past the template literal at src[i],
// correctly skipping ${...} substitutions that contain nested braces or strings.
func skipJSTemplate(src string, i int) int {
	i++
	for i < len(src) {
		switch src[i] {
		case '\\':
			i += 2
		case '`':
			return i + 1
		case '$':
			if i+1 < len(src) && src[i+1] == '{' {
				i = skipJSBraced(src, i+1)
				continue
			}
			i++
		default:
			i++
		}
	}
	return i
}

// skipJSBraced returns the index just past the balanced {...} block at src[i].
func skipJSBraced(src string, i int) int {
	depth := 0
	for i < len(src) {
		switch src[i] {
		case '{':
			depth++
			i++
		case '}':
			depth--
			i++
			if depth == 0 {
				return i
			}
		case '"', '\'':
			i = skipJSQuoted(src, i)
		case '`':
			i = skipJSTemplate(src, i)
		default:
			i++
		}
	}
	return i
}

// materializeJSONModule converts a JSON document into a TypeScript source
// module with a typed default export. It never evaluates JavaScript and never
// creates files on disk; the generated source is an ordinary compiler input.
func materializeJSONModule(root, abs string) (*resolvedModule, error) {
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return nil, err
	}
	rel = filepath.ToSlash(rel)
	path := strings.TrimSuffix(rel, ".json") + ".ts"
	src := "export const value = " + jsonSource(value) + " as const;\nexport default value;\n"
	return &resolvedModule{path: path, text: src, json: true}, nil
}

// jsonSource renders a JSON value as a TypeScript literal. Numbers are
// rendered verbatim from JSON so precision and exponent formatting survive.
func jsonSource(value any) string {
	switch typed := value.(type) {
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(typed)
	case float64:
		return strconv.FormatFloat(typed, 'g', -1, 64)
	case string:
		return strconv.Quote(typed)
	case []any:
		parts := make([]string, 0, len(typed))
		for _, item := range typed {
			parts = append(parts, jsonSource(item))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case map[string]any:
		keys := make([]string, 0, len(typed))
		for key := range typed {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, key := range keys {
			parts = append(parts, strconv.Quote(key)+": "+jsonSource(typed[key]))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	default:
		return "null"
	}
}

// JSONImportModule reports whether source uses an import with a JSON type
// attribute or assertion. It is used by validation to distinguish a JSON
// import from an ordinary bare specifier.
func JSONImportModule(text string) bool {
	return jsonAttributePattern.MatchString(text)
}
