package scaffold_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Cooper-Wallace/designkit"
	"github.com/Cooper-Wallace/designkit/cli/internal/scaffold"
	"github.com/Cooper-Wallace/designkit/cli/internal/tokens"
)

func TestInitWebAndDryRun(t *testing.T) {
	cat, err := tokens.LoadCatalog(designkit.EmbeddedAssets)
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}

	dryDir := filepath.Join(t.TempDir(), "dry")
	res, err := scaffold.Init(cat, designkit.EmbeddedAssets, scaffold.Options{
		DNA:     "braun-instrument",
		Target:  "web",
		DestDir: dryDir,
		DryRun:  true,
	})
	if err != nil {
		t.Fatalf("Init dry-run failed: %v", err)
	}
	if len(res.Files) < 4 {
		t.Fatalf("expected >=4 planned web files, got %v", res.Files)
	}
	if _, statErr := os.Stat(dryDir); !os.IsNotExist(statErr) {
		t.Fatalf("dry-run must not create destination directory")
	}

	realDir := filepath.Join(t.TempDir(), "real")
	_, err = scaffold.Init(cat, designkit.EmbeddedAssets, scaffold.Options{
		DNA:     "braun-instrument",
		Target:  "web",
		DestDir: realDir,
		DryRun:  false,
	})
	if err != nil {
		t.Fatalf("Init real failed: %v", err)
	}
	for _, rel := range []string{
		"designkit.json",
		"designkit/web/braun-instrument.css",
		"designkit/web/braun-instrument.tailwind.css",
		"designkit/web/theme-init.js",
	} {
		if _, err := os.Stat(filepath.Join(realDir, rel)); err != nil {
			t.Errorf("expected scaffolded file %s: %v", rel, err)
		}
	}
}

func TestInitRejectsMotifWithoutExplicitFlag(t *testing.T) {
	cat, err := tokens.LoadCatalog(designkit.EmbeddedAssets)
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	_, err = scaffold.Init(cat, designkit.EmbeddedAssets, scaffold.Options{
		DNA:     "blueprint-cad",
		Target:  "web",
		DestDir: t.TempDir(),
	})
	if err == nil || !strings.Contains(err.Error(), "scoped-motif") {
		t.Fatalf("expected scoped-motif rejection, got: %v", err)
	}
}
