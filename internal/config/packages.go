package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/dusti/ts2go/internal/source"
)

var staticSpecifierPattern = regexp.MustCompile(`(?:from|import)\s*\(?\s*["']([^"']+)["']`)

// ResolvePackageAliases maps bare package imports to TypeScript files under
// the project's node_modules and adds those files to the compiler inputs.
// Unresolved imports remain unaliased so validation reports TSG1004 with the
// exact specifier.
func ResolvePackageAliases(cfg *Config, inputs *[]source.Input) error {
	if !cfg.AutoPackageAliases {
		return nil
	}
	aliases := make(map[string]string)
	for _, spec := range collectStaticSpecifiers(*inputs) {
		if _, exists := cfg.ModuleAliases[spec]; exists {
			continue
		}
		rel, ok := resolveNodeModuleSpecifier(cfg.Root, spec)
		if ok {
			aliases[spec] = rel
		}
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
		data, err := os.ReadFile(filepath.Join(cfg.Root, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		*inputs = append(*inputs, source.Input{Path: rel, Text: string(data)})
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

func resolveNodeModuleSpecifier(root, spec string) (string, bool) {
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
	candidate := packageExportTarget(pkg, subpath)
	if candidate == "" {
		return "", false
	}
	abs, ok := firstTypeScriptFile(pkgDir, candidate)
	if !ok {
		return "", false
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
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
	if candidates, ok := pkg["imports"].(map[string]any); ok {
		if target := selectExportTarget(candidates[key]); target != "" {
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
