package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIListJSON(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"list", "--json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr=%s)", code, errBuf.String())
	}
	var parsed map[string]any
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid json output: %v", err)
	}
	if _, ok := parsed["packs"]; !ok {
		t.Fatalf("expected packs key in JSON output")
	}
}

func TestCLITokensBuildDryRunAndWrite(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "dist")
	var out, errBuf bytes.Buffer

	code := run([]string{"tokens", "build", "--out", outDir, "--dry-run"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("dry-run build failed (%d): %s", code, errBuf.String())
	}
	if _, err := os.Stat(outDir); !os.IsNotExist(err) {
		t.Fatalf("dry-run should not create outDir")
	}

	out.Reset()
	code = run([]string{"tokens", "build", "--out", outDir}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("real build failed (%d): %s", code, errBuf.String())
	}
	for _, rel := range []string{
		"web/braun-instrument.css",
		"web/braun-instrument.tailwind.css",
		"kde-plasma6/BraunInstrumentTokens.qml",
		"macos/BraunInstrumentTokens.swift",
		"windows/BraunInstrumentTokens.xaml",
	} {
		if _, err := os.Stat(filepath.Join(outDir, rel)); err != nil {
			t.Errorf("missing generated file %s: %v", rel, err)
		}
	}
}

func TestCLIAuditJSONExitCodes(t *testing.T) {
	cleanDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(cleanDir, "App.tsx"), []byte(`<div className="bg-surface text-ink rounded-container" />`), 0o644)

	var out, errBuf bytes.Buffer
	if code := run([]string{"audit", "--json", cleanDir}, &out, &errBuf); code != 0 {
		t.Fatalf("expected clean audit exit 0, got %d (%s)", code, out.String())
	}

	dirtyDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dirtyDir, "Bad.tsx"), []byte(`<div className="bg-indigo-500 rounded-3xl backdrop-blur-lg" />`), 0o644)
	out.Reset()
	if code := run([]string{"audit", "--json", dirtyDir}, &out, &errBuf); code != 1 {
		t.Fatalf("expected failing audit exit 1, got %d", code)
	}
	if !strings.Contains(out.String(), `"status": "fail"`) {
		t.Fatalf("expected fail status in JSON: %s", out.String())
	}
}

func TestCLIUnknownCommandReturnsUsageCode(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"nonexistent-cmd"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}
