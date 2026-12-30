package audit_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Cooper-Wallace/designkit"
	"github.com/Cooper-Wallace/designkit/cli/internal/audit"
	"github.com/Cooper-Wallace/designkit/cli/internal/tokens"
)

func TestAuditPassesCleanTokenCode(t *testing.T) {
	cat, err := tokens.LoadCatalog(designkit.EmbeddedAssets)
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	dir := t.TempDir()
	writeTestFile(t, dir, "designkit.json", `{"dna":"braun-instrument","target":"web"}`)
	writeTestFile(t, dir, "src/Panel.tsx", `
export function Panel() {
  return (
    <div className="bg-surface border border-border rounded-container p-4 shadow-surface">
      <span className="font-mono tabular-nums text-ink">0.284</span>
      <button className="bg-accent text-accent-ink rounded-control">Deploy</button>
    </div>
  );
}
`)
	// Intentional exception with designkit-ignore
	writeTestFile(t, dir, "src/BrandSvg.tsx", `const stroke = "#D9480F"; // designkit-ignore`)

	rep, err := audit.Run(dir, cat)
	if err != nil {
		t.Fatalf("audit.Run: %v", err)
	}
	if rep.Status != "pass" || rep.ErrorCount != 0 {
		t.Fatalf("expected clean pass, got status=%s errors=%d violations=%+v", rep.Status, rep.ErrorCount, rep.Violations)
	}
}

func TestAuditCatchesAISlopAndVendoredFontsAndMotifMisuse(t *testing.T) {
	cat, err := tokens.LoadCatalog(designkit.EmbeddedAssets)
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	dir := t.TempDir()
	writeTestFile(t, dir, "designkit.json", `{"dna":"blueprint-cad","target":"web"}`)
	writeTestFile(t, dir, "public/fonts/Inter.woff2", "fake-binary")
	writeTestFile(t, dir, "src/SlopCard.tsx", `
export function SlopCard() {
  return (
    <div className="bg-slate-900 bg-gradient-to-r backdrop-blur-md shadow-2xl rounded-2xl animate-bounce">
      <span style={{ color: "#6366f1" }}>Slop</span>
    </div>
  );
}
`)

	rep, err := audit.Run(dir, cat)
	if err != nil {
		t.Fatalf("audit.Run: %v", err)
	}
	if rep.Status != "fail" {
		t.Fatalf("expected fail status, got %s", rep.Status)
	}
	if rep.VendoredFonts != 1 {
		t.Fatalf("expected vendored_fonts=1, got %d", rep.VendoredFonts)
	}

	rules := map[string]bool{}
	for _, v := range rep.Violations {
		rules[v.Rule] = true
	}
	for _, expected := range []string{
		"motif-full-app-misuse",
		"no-vendored-fonts",
		"no-raw-color",
		"no-ai-slop-gradient",
		"no-fake-glass",
		"no-heavy-shadow",
		"radius-ceiling",
		"no-bounce-motion",
	} {
		if !rules[expected] {
			t.Errorf("expected violation rule %q to trigger; got rules=%v", expected, rules)
		}
	}
}

func TestAuditRejectsNonExistentDir(t *testing.T) {
	_, err := audit.Run(filepath.Join(t.TempDir(), "does-not-exist"), nil)
	if err == nil {
		t.Fatal("expected error for nonexistent target directory")
	}
}

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", full, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
}
