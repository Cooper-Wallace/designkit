package tokens_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Cooper-Wallace/designkit"
	"github.com/Cooper-Wallace/designkit/cli/internal/tokens"
)

func TestLoadEmbeddedCatalogAndCompileAllTargets(t *testing.T) {
	cat, err := tokens.LoadCatalog(designkit.EmbeddedAssets)
	if err != nil {
		t.Fatalf("LoadCatalog failed: %v", err)
	}
	if len(cat.Packs) < 4 {
		t.Fatalf("expected at least 4 packs (3 DNAs + 1 motif), got %d", len(cat.Packs))
	}
	if cat.Fonts.VendoredBinariesAllowed {
		t.Fatalf("expected vendoredBinariesAllowed=false")
	}

	files, err := tokens.CompileAll(cat)
	if err != nil {
		t.Fatalf("CompileAll failed: %v", err)
	}
	if len(files) == 0 {
		t.Fatalf("expected compiled output files, got 0")
	}

	var sawWeb, sawTailwind, sawQML, sawSwift, sawXAML bool
	for _, f := range files {
		switch {
		case strings.HasSuffix(f.RelPath, "braun-instrument.css"):
			sawWeb = true
			if !strings.Contains(f.Content, "@media (prefers-color-scheme: dark)") {
				t.Errorf("web CSS missing prefers-color-scheme dark block")
			}
			if !strings.Contains(f.Content, "--dk-accent: #D9480F;") {
				t.Errorf("web CSS missing braun-instrument light accent")
			}
		case strings.HasSuffix(f.RelPath, "braun-instrument.tailwind.css"):
			sawTailwind = true
			if !strings.Contains(f.Content, "@theme {") {
				t.Errorf("tailwind output missing @theme block")
			}
		case strings.HasSuffix(f.RelPath, "BraunInstrumentTokens.qml"):
			sawQML = true
			if !strings.Contains(f.Content, "pragma Singleton") {
				t.Errorf("QML output missing pragma Singleton")
			}
		case strings.HasSuffix(f.RelPath, "BraunInstrumentTokens.swift"):
			sawSwift = true
			if !strings.Contains(f.Content, "public enum DesignKitBraunInstrument") {
				t.Errorf("SwiftUI output missing enum declaration")
			}
		case strings.HasSuffix(f.RelPath, "BraunInstrumentTokens.xaml"):
			sawXAML = true
			if !strings.Contains(f.Content, "ResourceDictionary.ThemeDictionaries") {
				t.Errorf("XAML output missing ThemeDictionaries")
			}
		}
	}
	if !sawWeb || !sawTailwind || !sawQML || !sawSwift || !sawXAML {
		t.Fatalf("missing expected platform outputs: web=%v tw=%v qml=%v swift=%v xaml=%v",
			sawWeb, sawTailwind, sawQML, sawSwift, sawXAML)
	}
}

func TestLoadCatalogRejectsRadiusCeilingViolation(t *testing.T) {
	badFS := fstest.MapFS{
		"tokens/base/foundation.tokens.json": &fstest.MapFile{
			Data: []byte(`{
				"radius": {
					"control": { "$type": "dimension", "$value": "4px" },
					"container": { "$type": "dimension", "$value": "16px" },
					"max-ceiling": { "$type": "dimension", "$value": "10px" }
				},
				"typography": {
					"font-sans": { "$type": "fontFamily", "$value": "sans-serif" },
					"font-mono": { "$type": "fontFamily", "$value": "monospace" }
				}
			}`),
		},
		"tokens/fonts.json": &fstest.MapFile{
			Data: []byte(`{"policy":"upstream-reference-only","vendoredBinariesAllowed":false}`),
		},
	}

	_, err := tokens.LoadCatalog(badFS)
	if err == nil || !strings.Contains(err.Error(), "exceeds hard anti-slop ceiling") {
		t.Fatalf("expected radius ceiling rejection error, got: %v", err)
	}
}

func TestLoadCatalogRejectsMissingDarkModeParity(t *testing.T) {
	badFS := fstest.MapFS{
		"tokens/base/foundation.tokens.json": &fstest.MapFile{
			Data: []byte(`{
				"radius": {
					"control": { "$type": "dimension", "$value": "4px" },
					"container": { "$type": "dimension", "$value": "6px" },
					"max-ceiling": { "$type": "dimension", "$value": "10px" }
				},
				"typography": {
					"font-sans": { "$type": "fontFamily", "$value": "sans-serif" },
					"font-mono": { "$type": "fontFamily", "$value": "monospace" }
				}
			}`),
		},
		"tokens/fonts.json": &fstest.MapFile{
			Data: []byte(`{"policy":"upstream-reference-only","vendoredBinariesAllowed":false}`),
		},
		"tokens/dnas/broken.tokens.json": &fstest.MapFile{
			Data: []byte(`{
				"$extensions": { "com.designkit.meta": { "id": "broken", "name": "Broken", "tier": "dashboard-core" } },
				"color": {
					"canvas": { "$type": "color", "$value": "#FFFFFF", "$extensions": { "com.designkit.mode": { "light": "#FFFFFF" } } }
				},
				"elevation": { "surface": { "$type": "shadow", "$value": "none" } }
			}`),
		},
		"tokens/motifs/.keep": &fstest.MapFile{Data: []byte{}},
	}

	_, err := tokens.LoadCatalog(badFS)
	if err == nil || !strings.Contains(err.Error(), "must define both light and dark mode values") {
		t.Fatalf("expected missing dark mode rejection, got: %v", err)
	}
}

func TestCompilePackRejectsUnknownTarget(t *testing.T) {
	cat, err := tokens.LoadCatalog(designkit.EmbeddedAssets)
	if err != nil {
		t.Fatalf("LoadCatalog failed: %v", err)
	}
	_, err = tokens.CompilePack(cat.Foundation, cat.Packs[0], "electron")
	if err == nil || !strings.Contains(err.Error(), "unsupported target") {
		t.Fatalf("expected unsupported target error, got: %v", err)
	}
}
