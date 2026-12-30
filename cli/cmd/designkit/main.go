package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Cooper-Wallace/designkit"
	"github.com/Cooper-Wallace/designkit/cli/internal/audit"
	"github.com/Cooper-Wallace/designkit/cli/internal/scaffold"
	"github.com/Cooper-Wallace/designkit/cli/internal/tokens"
)

const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}

	switch args[0] {
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	case "version", "--version":
		fmt.Fprintf(stdout, "designkit %s\n", version)
		return 0
	case "list":
		return cmdList(args[1:], stdout, stderr)
	case "tokens":
		return cmdTokens(args[1:], stdout, stderr)
	case "init":
		return cmdInit(args[1:], stdout, stderr)
	case "audit":
		return cmdAudit(args[1:], stdout, stderr)
	case "preview":
		return cmdPreview(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "Error: unknown command %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, `designkit — Cross-platform design governance, W3C DTCG token compiler & anti-slop auditor

Usage:
  designkit <command> [flags]

Commands:
  list          List available Design DNAs, scoped motifs, and native/web targets
  tokens build  Compile canonical W3C DTCG tokens to Web, KDE QML, macOS SwiftUI & WinUI XAML
  init          Scaffold designkit.json and compiled tokens into a project directory
  audit         Scan a directory for raw colors, AI-slop patterns, radius ceiling & vendored fonts
  preview       Start the local Astro Starlight specimen portal (when configured)
  version       Print CLI version

Run 'designkit <command> --help' for command-specific options.`)
}

func cmdList(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "Emit machine-readable JSON output")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	cat, err := tokens.LoadCatalog(designkit.EmbeddedAssets)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return 1
	}

	if *asJSON {
		payload := struct {
			Targets []string            `json:"targets"`
			Packs   []tokens.DNAMeta    `json:"packs"`
			Fonts   []tokens.WebFontRef `json:"web_fonts"`
		}{
			Targets: tokens.SortedTargetNames(),
			Fonts:   cat.Fonts.WebFonts,
		}
		for _, p := range cat.Packs {
			payload.Packs = append(payload.Packs, p.Meta)
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(payload)
		return 0
	}

	fmt.Fprintln(stdout, "DesignKit Catalog (v"+version+")")
	fmt.Fprintf(stdout, "Targets: %s\n\n", strings.Join(tokens.SupportedTargets, ", "))
	for _, p := range cat.Packs {
		fmt.Fprintf(stdout, "  %-20s [%-14s]  %s\n", p.Meta.ID, p.Meta.Tier, p.Meta.BestFor)
	}
	return 0
}

func cmdTokens(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "build" {
		fmt.Fprintln(stderr, "Usage: designkit tokens build [--repo-root <dir>] [--out <dir>] [--dry-run]")
		return 2
	}
	fs := flag.NewFlagSet("tokens build", flag.ContinueOnError)
	fs.SetOutput(stderr)
	repoRoot := fs.String("repo-root", ".", "Path to designkit repository containing tokens/")
	outDir := fs.String("out", "", "Output directory (defaults to <repo-root>/dist)")
	dryRun := fs.Bool("dry-run", false, "Preview generated files without writing to disk")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}

	var cat *tokens.Catalog
	var err error
	if _, statErr := os.Stat(filepath.Join(*repoRoot, "tokens", "base", "foundation.tokens.json")); statErr == nil {
		cat, err = tokens.LoadCatalog(os.DirFS(*repoRoot))
	} else {
		cat, err = tokens.LoadCatalog(designkit.EmbeddedAssets)
	}
	if err != nil {
		fmt.Fprintf(stderr, "Error loading tokens: %v\n", err)
		return 1
	}

	files, err := tokens.CompileAll(cat)
	if err != nil {
		fmt.Fprintf(stderr, "Error compiling tokens: %v\n", err)
		return 1
	}

	targetOut := *outDir
	if targetOut == "" {
		targetOut = filepath.Join(*repoRoot, "dist")
	}

	if err := tokens.WriteOutputs(targetOut, files, *dryRun); err != nil {
		fmt.Fprintf(stderr, "Error writing outputs: %v\n", err)
		return 1
	}

	prefix := "Built"
	if *dryRun {
		prefix = "[dry-run] Would build"
	}
	fmt.Fprintf(stdout, "%s %d multi-platform token files under %s\n", prefix, len(files), targetOut)
	for _, f := range files {
		fmt.Fprintf(stdout, "  - %s\n", filepath.ToSlash(f.RelPath))
	}
	return 0
}

func cmdInit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dna := fs.String("dna", "braun-instrument", "Design DNA ID (run 'designkit list')")
	target := fs.String("target", "web", "Output platform target (web, qml, swiftui, xaml)")
	dryRun := fs.Bool("dry-run", false, "Preview scaffolded files without writing to disk")
	allowMotif := fs.Bool("allow-motif", false, "Explicitly permit scaffolding a scoped motif (e.g. blueprint-cad)")
	asJSON := fs.Bool("json", false, "Emit machine-readable JSON output")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	dest := "."
	if fs.NArg() > 0 {
		dest = fs.Arg(0)
	}

	cat, err := tokens.LoadCatalog(designkit.EmbeddedAssets)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return 1
	}

	res, err := scaffold.Init(cat, designkit.EmbeddedAssets, scaffold.Options{
		DNA:        *dna,
		Target:     *target,
		DestDir:    dest,
		DryRun:     *dryRun,
		AllowMotif: *allowMotif,
	})
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return 1
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
		return 0
	}

	verb := "Scaffolded"
	if res.DryRun {
		verb = "[dry-run] Would scaffold"
	}
	fmt.Fprintf(stdout, "%s %s (%s) in %s:\n", verb, res.DNA, res.Target, res.DestDir)
	for _, f := range res.Files {
		fmt.Fprintf(stdout, "  - %s\n", f)
	}
	return 0
}

func cmdAudit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "Emit machine-readable JSON output")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	targetDir := "."
	if fs.NArg() > 0 {
		targetDir = fs.Arg(0)
	}

	cat, err := tokens.LoadCatalog(designkit.EmbeddedAssets)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return 1
	}

	rep, err := audit.Run(targetDir, cat)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return 1
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
		if rep.Status != "pass" {
			return 1
		}
		return 0
	}

	fmt.Fprintf(stdout, "designkit %s · audited %d files in %s\n", version, rep.FilesScanned, rep.Target)
	for _, v := range rep.Violations {
		loc := v.File
		if v.Line > 0 {
			loc = fmt.Sprintf("%s:%d", v.File, v.Line)
		}
		fmt.Fprintf(stdout, "  %-5s %s [%s] found %q\n        fix -> %s\n",
			strings.ToUpper(string(v.Severity)), loc, v.Rule, v.Found, v.Suggestion)
	}
	fmt.Fprintf(stdout, "Summary: %d errors, %d warnings, %d vendored font binaries (%s)\n",
		rep.ErrorCount, rep.WarningCount, rep.VendoredFonts, strings.ToUpper(rep.Status))

	if rep.Status != "pass" {
		return 1
	}
	return 0
}

func cmdPreview(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("preview", flag.ContinueOnError)
	fs.SetOutput(stderr)
	repoRoot := fs.String("repo-root", "", "Path to designkit repository containing portal/")
	dryRun := fs.Bool("dry-run", false, "Print preview command without starting server")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	root := *repoRoot
	if root == "" {
		home, err := os.UserHomeDir()
		if err == nil {
			root = filepath.Join(home, "Projects", "designkit")
		} else {
			root = "."
		}
	}
	portalDir := filepath.Join(root, "portal")
	if _, err := os.Stat(filepath.Join(portalDir, "package.json")); err != nil {
		fmt.Fprintf(stderr, "Astro Starlight portal not yet scaffolded at %s (planned in Phase 3).\n", portalDir)
		return 1
	}
	if *dryRun {
		fmt.Fprintf(stdout, "[dry-run] (cd %s && npm run dev)\n", portalDir)
		return 0
	}
	cmd := exec.Command("npm", "run", "dev")
	cmd.Dir = portalDir
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(stderr, "Error starting portal: %v\n", err)
		return 1
	}
	return 0
}
