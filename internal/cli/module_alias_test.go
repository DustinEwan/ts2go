package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfiguredModuleAliasCompiles(t *testing.T) {
	dir := t.TempDir()
	writeFixtureFile(t, dir, "ts2go.json", `{
  "entry": "main.ts",
  "strict": true,
  "moduleAliases": {"@fixture/api": "shims/api.ts"}
}`)
	writeFixtureFile(t, dir, "main.ts", `import { greet } from "@fixture/api";
export function run(): string { return greet("world"); }
`)
	writeFixtureFile(t, dir, "shims/api.ts", `export function greet(name: string): string { return "hi " + name; }
`)

	c, err := compile(dir, &options{})
	if err != nil {
		t.Fatal(err)
	}
	if c.result.Diagnostics.HasErrors() {
		t.Fatalf("aliased import failed: %s", c.result.Diagnostics.Render(c.set))
	}
}

func TestUnknownBareImportNamesTheSpecifier(t *testing.T) {
	dir := t.TempDir()
	writeFixtureFile(t, dir, "ts2go.json", `{"entry":"main.ts","strict":true}`)
	writeFixtureFile(t, dir, "main.ts", `import { value } from "bare/unknown";
print(value);
`)

	c, err := compile(dir, &options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range c.result.Diagnostics {
		if problem.Code == "TSG1004" && strings.Contains(problem.Message, `"bare/unknown"`) {
			return
		}
	}
	t.Fatalf("expected TSG1004 naming bare/unknown, got: %s", c.result.Diagnostics.Render(c.set))
}

func writeFixtureFile(t *testing.T, dir, name, text string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}
