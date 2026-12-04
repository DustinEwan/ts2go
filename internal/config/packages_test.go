package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dusti/ts2go/internal/source"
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
