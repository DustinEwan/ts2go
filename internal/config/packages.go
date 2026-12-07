package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/DustinEwan/ts2go/internal/source"
)

var staticSpecifierPattern = regexp.MustCompile(`(?:\bfrom\s*|\bimport\s*\(?\s*|\bimport\s+)["']([^"']+)["']`)
var jsonAttributePattern = regexp.MustCompile(`(?:\bwith|\bassert)\s*\{\s*type\s*:\s*["']json["']\s*\}`)

// commonJSExportPattern recognizes the static object-export assignments that
// can be represented without evaluating package JavaScript.
var commonJSExportPattern = regexp.MustCompile(`(?:exports|module\.exports)\.([A-Za-z_$][A-Za-z0-9_$]*)\s*=`)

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
func ResolvePackageAliases(cfg *Config, inputs *[]source.Input) error {
	if !cfg.AutoPackageAliases {
		return nil
	}
	aliases := make(map[string]string)
	virtualInputs := make(map[string]string)
	locks := make(map[string]*DependencyLock)
	jsEntry := false
	for _, spec := range collectStaticSpecifiers(*inputs) {
		if _, exists := cfg.ModuleAliases[spec]; exists {
			continue
		}
		rel, lock, ok := resolveNodeModuleSpecifier(cfg.Root, spec)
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
	if len(aliases) == 0 {
		return nil
	}
	if err := AddModuleAliases(cfg, aliases); err != nil {
		return err
	}
	if jsEntry {
		// Node-default resolution may resolve a package entry to a JavaScript
		// file. Discovery gating (allowJs on walked inputs) is a separate
		// concern and already ran, so unrelated walked JavaScript stays out of
		// the program; but a resolved entry is an explicit import target the
		// resolver selected, so the synthesized program opts JavaScript in
		// deterministically instead of relying on the bridge's implicit default.
		if cfg.CompilerOptions == nil {
			cfg.CompilerOptions = map[string]any{}
		}
		cfg.CompilerOptions["allowJs"] = true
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
	if len(locks) > 0 {
		if err := finalizeDependencyLocks(cfg.Root, *inputs, locks); err != nil {
			return err
		}
		cfg.DependencyLocks = make(map[string]DependencyLock, len(locks))
		for name, lock := range locks {
			cfg.DependencyLocks[name] = *lock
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

// exportShape records the object-shaped default binding jiti exposes for a
// CommonJS module and the statically known values of its exports.
type exportShape struct {
	named    []string
	values   map[string]string
	defaults bool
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
func resolveNodeModuleSpecifier(root, spec string) (string, *DependencyLock, bool) {
	pkgName, subpath := splitPackageSpecifier(spec)
	if pkgName == "" {
		return "", nil, false
	}
	pkgDir := filepath.Join(root, "node_modules", filepath.FromSlash(pkgName))
	pkgData, err := os.ReadFile(filepath.Join(pkgDir, "package.json"))
	if err != nil {
		return "", nil, false
	}
	var pkg map[string]any
	if err := json.Unmarshal(pkgData, &pkg); err != nil {
		return "", nil, false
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
		return "", nil, false
	}
	resolved.format = format

	var rel string
	if filepath.IsAbs(resolved.path) {
		absolute, err := filepath.Rel(root, resolved.path)
		if err != nil || absolute == ".." || strings.HasPrefix(absolute, ".."+string(filepath.Separator)) {
			return "", nil, false
		}
		rel = filepath.ToSlash(absolute)
	} else {
		rel = filepath.ToSlash(filepath.Clean(resolved.path))
	}
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return "", nil, false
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
	return rel, lock, true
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
		set := map[string]bool{}
		for _, input := range inputs {
			for _, spec := range collectStaticSpecifiers([]source.Input{input}) {
				if spec != lock.Specifier && !strings.HasPrefix(spec, lock.Package+"/") {
					continue
				}
				if rel, _, ok := resolveNodeModuleSpecifier(root, spec); ok {
					set[rel] = true
				}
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
	shape := packageExportShape(root, rel, format)
	if shape != nil {
		return interopModuleSource(root, rel, *shape)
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

// packageExportShape reads CommonJS export assignments directly from the
// resolved source. ESM files keep their real default and named exports; only
// CommonJS needs an object-shaped default binding matching jiti's interop.
func packageExportShape(root, rel string, format moduleFormat) *exportShape {
	if format != moduleCJS {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return nil
	}
	shape := &exportShape{}
	values := map[string]string{}
	for _, match := range commonJSExportPattern.FindAllStringSubmatch(string(data), -1) {
		name := match[1]
		if !validExportName(name) {
			continue
		}
		shape.named = append(shape.named, name)
		if value := staticExportValue(string(data), match[0]); value != "" {
			values[name] = value
		}
	}
	sort.Strings(shape.named)
	shape.named = uniqueNames(shape.named)
	shape.values = values
	if len(shape.named) == 0 {
		return nil
	}
	return shape
}

func uniqueNames(names []string) []string {
	out := names[:0]
	for i, name := range names {
		if i == 0 || name != out[len(out)-1] {
			out = append(out, name)
		}
	}
	return out
}

// interopModuleSource annotates a CommonJS module with jiti's object-shaped
// default binding. Every original statement is preserved verbatim: module
// evaluation side effects, including logging, stay in source order and run
// before the importer's statements.
func interopModuleSource(root, rel string, shape exportShape) (string, bool) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return "", false
	}
	src := string(data)
	var b strings.Builder
	b.WriteString(src)
	if !strings.HasSuffix(src, "\n") {
		b.WriteByte('\n')
	}
	if len(shape.named) == 0 {
		return b.String(), true
	}
	b.WriteString("export const __ts2goCJSExports = {\n")
	for _, name := range shape.named {
		value := name
		if literal, ok := shape.values[name]; ok {
			value = literal
		}
		fmt.Fprintf(&b, "  %s: %s,\n", name, value)
	}
	b.WriteString("};\nexport default __ts2goCJSExports;\n")
	return b.String(), true
}

// staticExportValue renders the literal right-hand side of a CommonJS export
// assignment. Non-literal assignments fall back to the local binding name.
func staticExportValue(src, match string) string {
	start := strings.Index(src, match)
	if start < 0 {
		return ""
	}
	rest := strings.TrimSpace(src[start+len(match):])
	if end := strings.IndexAny(rest, ";\n"); end >= 0 {
		rest = rest[:end]
	}
	rest = strings.TrimSpace(rest)
	if len(rest) >= 2 && (rest[0] == '"' || rest[0] == '\'') && rest[len(rest)-1] == rest[0] {
		return strconv.Quote(rest[1 : len(rest)-1])
	}
	if _, err := strconv.ParseFloat(rest, 64); err == nil {
		return rest
	}
	return ""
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
