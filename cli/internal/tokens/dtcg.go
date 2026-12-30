package tokens

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
)

// MaxRadiusPx is the locked Pass 2 anti-slop corner radius ceiling (10px).
const MaxRadiusPx = 10

// RequiredColorKeys defines the invariant semantic color contract shared across every DNA and motif.
var RequiredColorKeys = []string{
	"canvas",
	"surface",
	"surface-subtle",
	"border",
	"border-strong",
	"ink",
	"ink-muted",
	"accent",
	"accent-ink",
	"accent-soft",
	"accent-halo",
	"positive",
	"positive-soft",
	"negative",
	"negative-soft",
	"warning",
	"warning-soft",
	"chart-1",
	"chart-2",
	"chart-3",
	"chart-4",
}

// ModeValue holds calibrated Light and Dark values for a single semantic token.
type ModeValue struct {
	Light string `json:"light"`
	Dark  string `json:"dark"`
}

// DTCGToken represents a leaf W3C Design Tokens Community Group (v2025.10) token.
type DTCGToken struct {
	Type        string         `json:"$type"`
	Value       string         `json:"$value"`
	Description string         `json:"$description,omitempty"`
	Extensions  TokenExtension `json:"$extensions,omitempty"`
}

// TokenExtension captures designkit mode metadata inside $extensions.
type TokenExtension struct {
	Mode *ModeValue `json:"com.designkit.mode,omitempty"`
}

// DNAMeta describes catalog classification and structural defaults for a DNA or motif.
type DNAMeta struct {
	ID                         string `json:"id"`
	Name                       string `json:"name"`
	Tier                       string `json:"tier"`  // dashboard-core | expressive-app | scoped-motif
	Scope                      string `json:"scope"` // full-app | non-dashboard | section-or-slide
	Lineage                    string `json:"lineage"`
	BestFor                    string `json:"bestFor"`
	SurfaceSeparation          string `json:"surfaceSeparation"`
	SurfaceSeparationSecondary string `json:"surfaceSeparationSecondary"`
	LabelProfile               string `json:"labelProfile"`
	RadiusProfile              string `json:"radiusProfile"`
}

// Foundation holds parsed universal baseline tokens.
type Foundation struct {
	Radius     map[string]DTCGToken `json:"radius"`
	Spacing    map[string]DTCGToken `json:"spacing"`
	Border     map[string]DTCGToken `json:"border"`
	Focus      map[string]DTCGToken `json:"focus"`
	Motion     map[string]DTCGToken `json:"motion"`
	Typography map[string]DTCGToken `json:"typography"`
}

// DNAPack represents a validated Design DNA or Scoped Motif parsed from W3C DTCG JSON.
type DNAPack struct {
	Meta        DNAMeta
	Description string
	Colors      map[string]DTCGToken
	Elevation   map[string]DTCGToken
	SourcePath  string
}

// FontManifest models tokens/fonts.json (upstream provenance only, zero lifted binaries).
type FontManifest struct {
	Policy                  string                       `json:"policy"`
	VendoredBinariesAllowed bool                         `json:"vendoredBinariesAllowed"`
	WebFonts                []WebFontRef                 `json:"webFonts"`
	NativeOSFonts           map[string]NativeOSFontStack `json:"nativeOSFonts"`
}

// WebFontRef documents an upstream open-source web font package.
type WebFontRef struct {
	ID            string `json:"id"`
	Role          string `json:"role"`
	Family        string `json:"family"`
	License       string `json:"license"`
	UpstreamRepo  string `json:"upstreamRepo"`
	NPMPackage    string `json:"npmPackage"`
	FallbackStack string `json:"fallbackStack"`
}

// NativeOSFontStack documents machine-native system font names for desktop targets.
type NativeOSFontStack struct {
	Sans string `json:"sans"`
	Mono string `json:"mono"`
	Note string `json:"note"`
}

// Catalog aggregates the validated Universal Craft Baseline, DNAs, Motifs, and Font provenance.
type Catalog struct {
	Foundation Foundation
	Packs      []DNAPack
	Fonts      FontManifest
}

type rawDNAFile struct {
	Description string `json:"$description"`
	Extensions  struct {
		Meta *DNAMeta `json:"com.designkit.meta"`
	} `json:"$extensions"`
	Color     map[string]DTCGToken `json:"color"`
	Elevation map[string]DTCGToken `json:"elevation"`
}

// LoadCatalog parses and strictly validates all W3C DTCG token files from fsys.
func LoadCatalog(fsys fs.FS) (*Catalog, error) {
	foundationBytes, err := fs.ReadFile(fsys, "tokens/base/foundation.tokens.json")
	if err != nil {
		return nil, fmt.Errorf("read foundation tokens: %w", err)
	}
	var foundation Foundation
	if err := json.Unmarshal(foundationBytes, &foundation); err != nil {
		return nil, fmt.Errorf("parse foundation tokens: %w", err)
	}
	if err := validateFoundation(&foundation); err != nil {
		return nil, err
	}

	fontsBytes, err := fs.ReadFile(fsys, "tokens/fonts.json")
	if err != nil {
		return nil, fmt.Errorf("read font manifest: %w", err)
	}
	var fonts FontManifest
	if err := json.Unmarshal(fontsBytes, &fonts); err != nil {
		return nil, fmt.Errorf("parse font manifest: %w", err)
	}
	if fonts.VendoredBinariesAllowed {
		return nil, fmt.Errorf("font provenance policy violation: vendoredBinariesAllowed must be false")
	}

	var packs []DNAPack
	for _, dir := range []string{"tokens/dnas", "tokens/motifs"} {
		entries, err := fs.ReadDir(fsys, dir)
		if err != nil {
			return nil, fmt.Errorf("read token directory %s: %w", dir, err)
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".tokens.json") {
				continue
			}
			fullPath := path.Join(dir, e.Name())
			pack, err := parseDNAPack(fsys, fullPath)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", fullPath, err)
			}
			packs = append(packs, pack)
		}
	}

	sort.Slice(packs, func(i, j int) bool {
		if packs[i].Meta.Tier != packs[j].Meta.Tier {
			return tierOrder(packs[i].Meta.Tier) < tierOrder(packs[j].Meta.Tier)
		}
		return packs[i].Meta.ID < packs[j].Meta.ID
	})

	if len(packs) == 0 {
		return nil, fmt.Errorf("no DNA or motif token files found")
	}

	return &Catalog{
		Foundation: foundation,
		Packs:      packs,
		Fonts:      fonts,
	}, nil
}

// FindPack locates a DNA or motif by its canonical ID.
func (c *Catalog) FindPack(id string) (DNAPack, bool) {
	for _, p := range c.Packs {
		if p.Meta.ID == id {
			return p, true
		}
	}
	return DNAPack{}, false
}

func tierOrder(tier string) int {
	switch tier {
	case "dashboard-core":
		return 0
	case "expressive-app":
		return 1
	case "scoped-motif":
		return 2
	default:
		return 3
	}
}

func validateFoundation(f *Foundation) error {
	if len(f.Radius) == 0 {
		return fmt.Errorf("foundation tokens missing radius group")
	}
	for name, tok := range f.Radius {
		px, err := parsePx(tok.Value)
		if err != nil {
			return fmt.Errorf("radius.%s (%q): %w", name, tok.Value, err)
		}
		if px > MaxRadiusPx {
			return fmt.Errorf("radius.%s (%dpx) exceeds hard anti-slop ceiling of %dpx", name, px, MaxRadiusPx)
		}
	}
	for _, req := range []string{"control", "container", "max-ceiling"} {
		if _, ok := f.Radius[req]; !ok {
			return fmt.Errorf("foundation tokens missing required radius.%s", req)
		}
	}
	if _, ok := f.Typography["font-sans"]; !ok {
		return fmt.Errorf("foundation tokens missing typography.font-sans")
	}
	if _, ok := f.Typography["font-mono"]; !ok {
		return fmt.Errorf("foundation tokens missing typography.font-mono")
	}
	return nil
}

func parseDNAPack(fsys fs.FS, filePath string) (DNAPack, error) {
	rawBytes, err := fs.ReadFile(fsys, filePath)
	if err != nil {
		return DNAPack{}, err
	}
	var raw rawDNAFile
	if err := json.Unmarshal(rawBytes, &raw); err != nil {
		return DNAPack{}, fmt.Errorf("invalid JSON: %w", err)
	}
	if raw.Extensions.Meta == nil || raw.Extensions.Meta.ID == "" {
		return DNAPack{}, fmt.Errorf("missing $extensions[\"com.designkit.meta\"].id")
	}
	for _, key := range RequiredColorKeys {
		tok, ok := raw.Color[key]
		if !ok {
			return DNAPack{}, fmt.Errorf("missing required semantic color.%s", key)
		}
		if tok.Extensions.Mode == nil || strings.TrimSpace(tok.Extensions.Mode.Light) == "" || strings.TrimSpace(tok.Extensions.Mode.Dark) == "" {
			return DNAPack{}, fmt.Errorf("color.%s must define both light and dark mode values", key)
		}
	}
	if _, ok := raw.Elevation["surface"]; !ok {
		return DNAPack{}, fmt.Errorf("missing required elevation.surface token")
	}

	return DNAPack{
		Meta:        *raw.Extensions.Meta,
		Description: raw.Description,
		Colors:      raw.Color,
		Elevation:   raw.Elevation,
		SourcePath:  filePath,
	}, nil
}

func parsePx(val string) (int, error) {
	s := strings.TrimSpace(val)
	if !strings.HasSuffix(s, "px") {
		return 0, fmt.Errorf("expected pixel dimension ending in px")
	}
	n, err := strconv.Atoi(strings.TrimSuffix(s, "px"))
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid non-negative pixel integer")
	}
	return n, nil
}
