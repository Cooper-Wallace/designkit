package scaffold

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Cooper-Wallace/designkit/cli/internal/tokens"
)

// Options configures `designkit init`.
type Options struct {
	DNA        string
	Target     string
	DestDir    string
	DryRun     bool
	AllowMotif bool
}

// Result reports planned or written files from `designkit init`.
type Result struct {
	DNA     string   `json:"dna"`
	Target  string   `json:"target"`
	DestDir string   `json:"dest_dir"`
	DryRun  bool     `json:"dry_run"`
	Files   []string `json:"files"`
}

type projectManifest struct {
	DNA        string `json:"dna"`
	Tier       string `json:"tier"`
	Target     string `json:"target"`
	AllowMotif bool   `json:"allowMotif,omitempty"`
}

// Init scaffolds a project directory with designkit.json and compiled platform tokens.
func Init(cat *tokens.Catalog, assets fs.FS, opts Options) (*Result, error) {
	pack, ok := cat.FindPack(opts.DNA)
	if !ok {
		return nil, fmt.Errorf("unknown DNA %q (run `designkit list` to inspect available packs)", opts.DNA)
	}
	if pack.Meta.Tier == "scoped-motif" && !opts.AllowMotif {
		return nil, fmt.Errorf("pack %q is a scoped-motif (%s) and should not be initialized as a full-app theme; pass --allow-motif to override",
			pack.Meta.ID, pack.Meta.Scope)
	}

	compiled, err := tokens.CompilePack(cat.Foundation, pack, opts.Target)
	if err != nil {
		return nil, err
	}

	if opts.DestDir == "" {
		opts.DestDir = "."
	}

	manifest := projectManifest{
		DNA:        pack.Meta.ID,
		Tier:       pack.Meta.Tier,
		Target:     opts.Target,
		AllowMotif: opts.AllowMotif,
	}
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, err
	}
	manifestBytes = append(manifestBytes, '\n')

	planned := []tokens.GeneratedFile{
		{RelPath: "designkit.json", Content: string(manifestBytes)},
	}
	for _, f := range compiled {
		planned = append(planned, tokens.GeneratedFile{
			RelPath: filepath.Join("designkit", f.RelPath),
			Content: f.Content,
		})
	}
	if opts.Target == "web" && assets != nil {
		themeInit, err := fs.ReadFile(assets, "adapters/theme-init.js")
		if err != nil {
			return nil, fmt.Errorf("read embedded theme-init.js: %w", err)
		}
		planned = append(planned, tokens.GeneratedFile{
			RelPath: filepath.Join("designkit", "web", "theme-init.js"),
			Content: string(themeInit),
		})
	}

	res := &Result{
		DNA:     pack.Meta.ID,
		Target:  opts.Target,
		DestDir: opts.DestDir,
		DryRun:  opts.DryRun,
	}
	for _, f := range planned {
		res.Files = append(res.Files, filepath.ToSlash(f.RelPath))
	}

	if !opts.DryRun {
		if err := os.MkdirAll(opts.DestDir, 0o755); err != nil {
			return nil, fmt.Errorf("create destination directory: %w", err)
		}
		if err := tokens.WriteOutputs(opts.DestDir, planned, false); err != nil {
			return nil, err
		}
	}
	return res, nil
}
