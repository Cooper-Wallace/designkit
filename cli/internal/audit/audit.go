package audit

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/Cooper-Wallace/designkit/cli/internal/tokens"
)

// Severity classifies audit findings.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Violation represents a single deterministic designkit audit finding.
type Violation struct {
	Rule       string   `json:"rule"`
	Severity   Severity `json:"severity"`
	File       string   `json:"file"`
	Line       int      `json:"line,omitempty"`
	Found      string   `json:"found"`
	Suggestion string   `json:"suggestion"`
}

// Report captures the complete audit outcome for machine-readable (--json) or terminal output.
type Report struct {
	Target        string      `json:"target"`
	DNA           string      `json:"dna,omitempty"`
	Status        string      `json:"status"` // pass | fail
	FilesScanned  int         `json:"files_scanned"`
	ErrorCount    int         `json:"error_count"`
	WarningCount  int         `json:"warning_count"`
	VendoredFonts int         `json:"vendored_fonts"`
	Violations    []Violation `json:"violations"`
}

var (
	skipDirs = map[string]bool{
		".git":         true,
		"node_modules": true,
		"dist":         true,
		"build":        true,
		".astro":       true,
		"vendor":       true,
		"tokens":       true,
		"test-results": true,
	}

	uiSourceExts = map[string]bool{
		".tsx":    true,
		".jsx":    true,
		".ts":     true,
		".js":     true,
		".css":    true,
		".scss":   true,
		".html":   true,
		".astro":  true,
		".svelte": true,
		".vue":    true,
		".qml":    true,
	}

	fontBinaryExts = map[string]bool{
		".woff":  true,
		".woff2": true,
		".ttf":   true,
		".otf":   true,
		".eot":   true,
	}

	reGradient     = regexp.MustCompile(`\b(?:bg-gradient-to-[trbl]{1,2}|bg-linear-to-[trbl]{1,2})\b|linear-gradient\s*\(`)
	reFakeGlass    = regexp.MustCompile(`\bbackdrop-blur(?:-[a-z0-9]+)?\b|backdrop-filter\s*:\s*blur\(`)
	reHeavyShadow  = regexp.MustCompile(`\bshadow-(?:xl|2xl)\b`)
	reBulbousRad   = regexp.MustCompile(`\brounded-(?:2xl|3xl)\b|border-radius\s*:\s*(?:1[1-9]|[2-9][0-9])px\b`)
	reRawTailwind  = regexp.MustCompile(`\b(?:bg|text|border|from|via|to)-(?:slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose)-(?:50|100|200|300|400|500|600|700|800|900|950)\b`)
	reRawHex       = regexp.MustCompile(`#[0-9a-fA-F]{6}\b`)
	reBounceMotion = regexp.MustCompile(`\banimate-(?:bounce|pulse)\b`)
)

type manifestFile struct {
	DNA        string `json:"dna"`
	AllowMotif bool   `json:"allowMotif,omitempty"`
}

// Run audits targetDir against DesignKit anti-slop rules, font provenance policy, and DNA scope rules.
func Run(targetDir string, cat *tokens.Catalog) (*Report, error) {
	info, err := os.Stat(targetDir)
	if err != nil {
		return nil, fmt.Errorf("stat target %q: %w", targetDir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("audit target %q must be a directory", targetDir)
	}

	rep := &Report{
		Target:     targetDir,
		Status:     "pass",
		Violations: []Violation{},
	}

	// Optional designkit.json manifest check
	if err := checkManifest(targetDir, cat, rep); err != nil {
		return nil, err
	}

	err = filepath.WalkDir(targetDir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if p != targetDir && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}

		rel, relErr := filepath.Rel(targetDir, p)
		if relErr != nil {
			rel = p
		}
		rel = filepath.ToSlash(rel)
		ext := strings.ToLower(filepath.Ext(d.Name()))

		if fontBinaryExts[ext] {
			rep.VendoredFonts++
			rep.addViolation(Violation{
				Rule:       "no-vendored-fonts",
				Severity:   SeverityError,
				File:       rel,
				Found:      d.Name(),
				Suggestion: "Remove lifted font binary; reference upstream @fontsource/* package or OS system font in tokens/fonts.json",
			})
			return nil
		}

		if !uiSourceExts[ext] {
			return nil
		}
		// Skip generated token files & test fixtures explicitly named *_tokens.* or *.tokens.*
		lowerBase := strings.ToLower(d.Name())
		if strings.Contains(lowerBase, ".tokens.") || strings.HasSuffix(lowerBase, "tokens.qml") ||
			strings.HasSuffix(lowerBase, "tokens.swift") || strings.HasSuffix(lowerBase, "tokens.xaml") ||
			lowerBase == "theme-init.js" || strings.HasSuffix(lowerBase, "tailwind.css") ||
			strings.HasPrefix(lowerBase, "braun-instrument.") || strings.HasPrefix(lowerBase, "nordic-paper.") ||
			strings.HasPrefix(lowerBase, "terracotta-atelier.") || strings.HasPrefix(lowerBase, "blueprint-cad.") {
			return nil
		}

		rep.FilesScanned++
		return scanSourceFile(p, rel, ext, rep)
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(rep.Violations, func(i, j int) bool {
		if rep.Violations[i].File != rep.Violations[j].File {
			return rep.Violations[i].File < rep.Violations[j].File
		}
		if rep.Violations[i].Line != rep.Violations[j].Line {
			return rep.Violations[i].Line < rep.Violations[j].Line
		}
		return rep.Violations[i].Rule < rep.Violations[j].Rule
	})

	if rep.ErrorCount > 0 {
		rep.Status = "fail"
	}
	return rep, nil
}

func checkManifest(targetDir string, cat *tokens.Catalog, rep *Report) error {
	manifestPath := filepath.Join(targetDir, "designkit.json")
	raw, err := os.ReadFile(manifestPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read designkit.json: %w", err)
	}
	var m manifestFile
	if err := json.Unmarshal(raw, &m); err != nil {
		rep.addViolation(Violation{
			Rule:       "invalid-manifest",
			Severity:   SeverityError,
			File:       "designkit.json",
			Found:      err.Error(),
			Suggestion: "Fix malformed JSON in designkit.json",
		})
		return nil
	}
	rep.DNA = m.DNA
	if cat != nil && m.DNA != "" {
		pack, ok := cat.FindPack(m.DNA)
		if !ok {
			rep.addViolation(Violation{
				Rule:       "unknown-dna",
				Severity:   SeverityError,
				File:       "designkit.json",
				Found:      m.DNA,
				Suggestion: "Run `designkit list` and select a valid DNA ID",
			})
			return nil
		}
		if pack.Meta.Tier == "scoped-motif" && !m.AllowMotif {
			rep.addViolation(Violation{
				Rule:       "motif-full-app-misuse",
				Severity:   SeverityError,
				File:       "designkit.json",
				Found:      m.DNA,
				Suggestion: "Scoped motifs (e.g. blueprint-cad) are for diagrams/slides, not full-app themes; pick a dashboard-core or expressive-app DNA",
			})
		}
	}
	return nil
}

func scanSourceFile(absPath, relPath, ext string, rep *Report) error {
	f, err := os.Open(absPath)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	// Support long minified/SVG lines up to 1MB
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if strings.Contains(line, "designkit-ignore") {
			continue
		}

		if m := reGradient.FindString(line); m != "" {
			rep.addViolation(Violation{
				Rule:       "no-ai-slop-gradient",
				Severity:   SeverityError,
				File:       relPath,
				Line:       lineNum,
				Found:      m,
				Suggestion: "Remove decorative gradient; use flat --dk-surface + 1px --dk-border",
			})
		}
		if m := reFakeGlass.FindString(line); m != "" {
			rep.addViolation(Violation{
				Rule:       "no-fake-glass",
				Severity:   SeverityError,
				File:       relPath,
				Line:       lineNum,
				Found:      m,
				Suggestion: "Avoid backdrop-blur glassmorphism on solid surfaces; use Whisper Lift or Flat Hairline",
			})
		}
		if m := reHeavyShadow.FindString(line); m != "" {
			rep.addViolation(Violation{
				Rule:       "no-heavy-shadow",
				Severity:   SeverityError,
				File:       relPath,
				Line:       lineNum,
				Found:      m,
				Suggestion: "Replace heavy shadow with --dk-elevation-surface (Whisper Lift) or zero shadow",
			})
		}
		if m := reBulbousRad.FindString(line); m != "" {
			rep.addViolation(Violation{
				Rule:       "radius-ceiling",
				Severity:   SeverityError,
				File:       relPath,
				Line:       lineNum,
				Found:      m,
				Suggestion: "Exceeds 10px hard ceiling; use Precision --dk-radius-container (6px) or --dk-radius-control (4px)",
			})
		}
		if m := reRawTailwind.FindString(line); m != "" {
			rep.addViolation(Violation{
				Rule:       "no-raw-color",
				Severity:   SeverityError,
				File:       relPath,
				Line:       lineNum,
				Found:      m,
				Suggestion: "Use semantic designkit classes (bg-canvas, bg-surface, text-ink, border-border, bg-accent)",
			})
		}
		if (ext == ".css" || ext == ".scss" || ext == ".tsx" || ext == ".jsx") && !strings.Contains(line, "--dk-") {
			if m := reRawHex.FindString(line); m != "" {
				rep.addViolation(Violation{
					Rule:       "no-raw-color",
					Severity:   SeverityError,
					File:       relPath,
					Line:       lineNum,
					Found:      m,
					Suggestion: "Replace hardcoded hex with a semantic var(--dk-*) token",
				})
			}
		}
		if m := reBounceMotion.FindString(line); m != "" {
			rep.addViolation(Violation{
				Rule:       "no-bounce-motion",
				Severity:   SeverityWarning,
				File:       relPath,
				Line:       lineNum,
				Found:      m,
				Suggestion: "Use crisp functional transitions (120-150ms) instead of decorative bounce/pulse animations",
			})
		}
	}
	return scanner.Err()
}

func (r *Report) addViolation(v Violation) {
	r.Violations = append(r.Violations, v)
	if v.Severity == SeverityError {
		r.ErrorCount++
	} else {
		r.WarningCount++
	}
}
