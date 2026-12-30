# designkit

**Cross-platform design governance, canonical W3C DTCG (`v2025.10`) tokens, archetype-scoped Design DNAs, and deterministic anti-slop auditing for web apps, analytical dashboards, and local native utilities.**

`designkit` exists so user-facing software feels modern, tech-forward, and intentionally crafted—independent of generic "Coding Agent Style" (slate-and-indigo gradients, fake glassmorphism, bulbous cards, and inconsistent spacing).

---

## Core Architecture

1. **Universal Craft Baseline**: Shared semantic tokens, first-class Light/Dark resolution (`User Toggle` → `prefers-color-scheme` → `Light` default), Precision (`6px`/`4px`) geometry with a hard `10px` radius ceiling, Whisper Lift surface separation, Balanced Studio density, Sans + Mono typography, and Crisp Functional (`120–150ms`) motion.
2. **Archetype-Scoped DNA Catalog**:
   - **Dashboard Core**: `braun-instrument` *(Swiss industrial benchmark)*, `nordic-paper` *(warmer calm utility)*
   - **Expressive / Non-Dashboard**: `terracotta-atelier` *(warm craft portals & media tools, Sans + Mono)*
   - **Scoped Motifs**: `blueprint-cad` *(embedded topology diagrams, schematics & slides — not a full-app theme)*
3. **Single W3C DTCG Source → 4 Platform Targets**:
   - **Web**: `@layer designkit.tokens` CSS custom properties, Tailwind CSS v4 `@theme` preset, TypeScript constants, and React primitive guides (`Base UI` + `TanStack Table`)
   - **Linux KDE Plasma 6**: Qt6 / Kirigami `DesignKitTokens.qml`
   - **macOS Native**: SwiftUI `DesignKitTokens.swift`
   - **Windows Native**: WinUI 3 `DesignKitTokens.xaml` `ThemeDictionaries`
4. **3-Tier Chart Token Contract**: Shared `resolveChartTokens()` bridge across **Observable Plot** (analytical SVG), **uPlot** (high-density telemetry Canvas), and **TradingView Lightweight Charts** (financial OHLC with compliant Apache-2.0 attribution adapter).
5. **Upstream Font Provenance (`tokens/fonts.json`)**: Zero lifted `.woff2`/`.ttf` binaries—only verified upstream references (`@fontsource/*` npm packages + native OS fonts).

---

## Quickstart

### Build & Install the CLI

```bash
./install.sh
```

Preview without modifying `$HOME/.local/bin`:

```bash
./install.sh --dry-run
```

### Common Commands

```bash
# List available DNAs, motifs, and platform targets (supports --json for agents)
designkit list
designkit list --json

# Compile canonical W3C DTCG tokens to Web, KDE QML, macOS SwiftUI, and WinUI XAML
designkit tokens build

# Scaffold a project with a chosen DNA and platform target
designkit init --dna braun-instrument --target web --dry-run
designkit init --dna braun-instrument --target qml ./applets/kde-plasma6

# Audit a codebase for raw colors, AI-slop gradients/blur, radius violations, and vendored font binaries
designkit audit ./src
designkit audit ./src --json
```

---

## Development & Verification

```bash
go vet ./cli/...
go test -v -race ./cli/...
bash -n install.sh
./install.sh --dry-run
```

Optional Style Dictionary v4 cross-check (requires Node 22+):

```bash
cd build && npm install && npm run build
```

## License

MIT — see [LICENSE](LICENSE).
