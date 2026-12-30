# designkit - Agent Directives & Architecture

Welcome to **`designkit`**, Cooper Wallace's standalone cross-platform design governance repository. `designkit` defines a coherent, modern, tech-forward visual grammar, canonical W3C DTCG (`v2025.10`) design tokens, archetype-scoped Design DNAs, multi-platform compiled outputs (Web, KDE Plasma 6 QML, macOS SwiftUI, Windows WinUI XAML), and a deterministic Go CLI (`designkit`) to eliminate generic "Coding Agent Style" across web apps, dashboards, and local native utilities.

> **Repository Scope Boundary**: `designkit` governs *what user-facing software looks and feels like*. AI harness permissions, quota governance, and runtime orchestration belong in `agentkit`; GitHub repository rulesets and trunk hygiene belong in `repokit`.

---

## 1. Repository Layout

```text
.
├── AGENTS.md                        # Primary canonical agent instructions (GEMINI.md symlink)
├── GEMINI.md                        # Symlink to AGENTS.md
├── README.md                        # Human quickstart & CLI reference
├── LICENSE                          # MIT License
├── install.sh                       # Builds & installs static binary to $HOME/.local/bin/designkit
│
├── tokens/                          # Canonical W3C DTCG (v2025.10) JSON token sources
│   ├── base/
│   │   └── foundation.tokens.json   # Shared Precision radii, Whisper Lift, Balanced density, motion
│   ├── dnas/                        # Archetype-scoped Design DNAs (Light + Dark parity)
│   │   ├── braun-instrument.tokens.json
│   │   ├── nordic-paper.tokens.json
│   │   └── terracotta-atelier.tokens.json
│   ├── motifs/                      # Scoped surface/diagram treatments (not full-app themes)
│   │   └── blueprint-cad.tokens.json
│   └── fonts.json                   # Upstream open-source font provenance manifest (zero vendored binaries)
│
├── build/                           # Style Dictionary v4 multi-platform build configuration
│   ├── package.json
│   └── sd.config.mjs
│
├── dist/                            # Deterministic multi-platform compiled token outputs
│   ├── web/                         # CSS custom properties (@layer designkit.tokens), Tailwind v4 @theme, TS
│   ├── kde-plasma6/                 # Qt6 / Kirigami QML token singletons
│   ├── macos/                       # SwiftUI Color/CGFloat structs
│   └── windows/                     # WinUI 3 XAML ThemeDictionaries
│
├── adapters/                        # Thin downstream integration helpers
│   ├── theme-init.js                # Zero-FOUC User Toggle -> prefers-color-scheme -> Light fallback
│   ├── charts/                      # 3-tier chart bridge (Observable Plot, uPlot, Lightweight Charts)
│   └── react/                       # v0.1 React primitive guidelines (Base UI + TanStack Table)
│
├── portal/                          # Astro Starlight living docs & interactive specimen portal + Playwright a11y
│   ├── astro.config.mjs
│   ├── playwright.config.ts
│   └── src/content/docs/            # Foundations, DNAs, Interactive Workbench, Multi-Platform Guides
│
├── cli/                             # Go 1.23+ standard-library CLI
│   ├── cmd/designkit/               # list, init, tokens build, audit [--json], preview, version
│   └── internal/                    # catalog, tokens (DTCG compiler), audit (anti-slop + font check), scaffold
│
├── skills/
│   └── designkit/
│       └── SKILL.md                 # Compact coding-agent UI contract discovered by agentkit
│
└── docs/
    ├── ethos.md                     # Locked visual & micro-grammar rules
    ├── anti-patterns.md             # Explicit "Never X -> Always Y" anti-slop bans
    ├── references.md                # Modern tech-forward external design system & OSS catalog
    └── decisions/
        └── 0001-two-tier-dtcg-architecture.md
```

---

## 2. Locked Design Grammar (Non-Negotiable Baseline)

1. **First-Class Light + Dark Resolution**:
   - Every DNA ships calibrated Light and Dark palettes.
   - Resolution order: explicit user toggle (`System` / `Light` / `Dark`) → visitor OS `prefers-color-scheme` → **Light** fallback.
2. **Corner Geometry**:
   - Default: **Precision (`6px` containers / `4px` controls)**.
   - Allowed contextual overrides: **Razor (`0px`)** for stacked/flush layouts; **Soft Utility (`10px` / `6px`)** sparingly for kinder user-facing breaks.
   - Hard ceiling: **`10px`** — never use bulbous `16px–24px` (`rounded-2xl`/`rounded-3xl`) cards.
3. **Surface Separation**:
   - Primary default: **Whisper Lift** (`1px` border + subtle physical edge shadow in Light; `1px` hairline in Dark).
   - Secondary: **Flat Hairline** (`1px` border, zero shadow).
   - Forbidden: `backdrop-blur` fake glass on solid surfaces, heavy `shadow-xl/2xl`, borderless tonal soup.
4. **Density & Typography**:
   - Default: **Balanced Studio** (`16px` padding / `38px` rows); secondary **Compact Instrument** (`12px` / `30px`) for long lists/small tables.
   - **Sans + Mono only** (no serif display headings). **Sentence-case quiet sans** for normal UI labels; **Uppercase tracked Mono** allowed for software-engineering/telemetry UIs. Mandatory `tabular-nums` on metrics, tables, and timestamps.
5. **Micro-Grammar**:
   - **Accent Primary CTA**; **archetype-matched navigation** (collapsible left rail for intensive multi-view apps, clean horizontal top bar for smaller focused tools).
   - **Focus Ring**: **Quiet Tinted Halo** (`3px` translucent accent ring) default; **Crisp `2px` Accent Offset** secondary.
   - **Icons**: Single cohesive library (**Phosphor** or **Iconoir**); muted KPI icon badges allowed when paired cleanly with inline tabular deltas. Zero emojis or mixed icon sets.
   - **Motion**: **Crisp Functional (`120–150ms ease`)**, honoring `prefers-reduced-motion`; no spring/overshoot bounce in functional tools.
6. **Zero Lifted Font Binaries**:
   - Never commit `.woff`, `.woff2`, `.ttf`, or `.otf` files into `designkit`. Reference upstream open-source sources via `tokens/fonts.json` (`@fontsource/*` npm packages or OS-native fonts).
7. **Web Primitive Focus (v0.1)**:
   - Standardize web component behavior strictly on **React (`Base UI` + `TanStack Table`)**, while keeping compiled CSS/DTCG tokens framework-agnostic and native outputs (`QML`, `SwiftUI`, `WinUI XAML`) first-class.

---

## 3. Engineering & Verification Standards

- **Zero External Go Dependencies**: Keep `cli/` pure Go 1.23+ standard library.
- **Deterministic & `--dry-run` Safe**: Every state-mutating CLI subcommand (`init`, `tokens build`) and `install.sh` must honor `--dry-run` and never hardcode `/home/cooper` (use `os.UserHomeDir()` / `$HOME`).
- **Verification**:
  ```bash
  gofmt -l cli
  go vet ./cli/...
  go test -v -race ./cli/...
  bash -n install.sh
  ./install.sh --dry-run
  ```
- **Guarded Failure Coverage**: Every CLI parser, token compiler, and audit rule must have unit tests covering both happy paths and invalid/violation rejection paths.
- **Conventional Commits 1.0.0**: All commits follow `<type>(<scope>): <short summary>`.
