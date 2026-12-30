---
name: designkit
description: Apply Cooper Wallace's DesignKit visual language, semantic tokens, archetype-scoped Design DNAs, and deterministic anti-slop audit rules whenever designing, scaffolding, or modifying web apps, dashboards, charts, or local native UIs (React, CSS/Tailwind v4, KDE QML, macOS SwiftUI, WinUI XAML).
---

# DesignKit — Agent UI Craft Contract

Load and follow this skill before authoring or refactoring any user-facing interface.

## 1. Pre-Flight Checklist (Mandatory Before Writing UI Code)

1. **Inspect Available DNAs**: Run `designkit list --json` (or inspect `$HOME/Projects/designkit/tokens/dnas/`).
2. **Match Archetype to DNA**:
   - **Dashboards / Analytical Workbenches / Telemetry**: Choose `braun-instrument` (default benchmark) or `nordic-paper` (warmer calm utility).
   - **Media Utilities / Personal Portals / Non-Dashboard Apps**: Choose `terracotta-atelier` or `nordic-paper`.
   - **Embedded Diagrams / Topology Canvases / Slides**: Scope `blueprint-cad` strictly to that container — NEVER apply `blueprint-cad` as a full-app theme.
3. **Scaffold Tokens**: Run `designkit init --dna <id> --target <web|qml|swiftui|xaml>` (preview with `--dry-run` first) so the project imports canonical semantic tokens instead of hand-coding colors.

## 2. Locked Visual & Micro-Grammar Rules

- **Dual-Mode Light + Dark Parity**: Always support `User Toggle` → `prefers-color-scheme` → **Light** fallback (use `adapters/theme-init.js` on web to prevent FOUC).
- **Corner Geometry**: Default **Precision (`6px` containers / `4px` controls)**. Allow `0px` Razor for stacked/flush layouts and up to `10px` Soft Utility sparingly for user-facing breaks. **Hard ceiling: `10px`** (ban `rounded-2xl`/`rounded-3xl`).
- **Surface Separation**: Default **Whisper Lift** (`1px` border + `--dk-elevation-surface` in Light, hairline-only in Dark); secondary **Flat Hairline** (`1px`, zero shadow). Never use `backdrop-blur` glassmorphism on solid surfaces or `shadow-xl`/`shadow-2xl`.
- **Density**: Default **Balanced Studio** (`16px` padding / `38px` rows); use **Compact Instrument** (`12px` / `30px`) for long lists or smaller dense tables.
- **Typography**: **Sans + Mono only** (no serif display headings). Use **sentence-case quiet sans** for normal UI labels (optional uppercase tracked mono for engineering/telemetry views). Always apply `tabular-nums` + `--dk-font-mono` to metrics, tables, deltas, and timestamps.
- **Primary CTA & Navigation**: Primary CTA uses `--dk-accent`. Use a **collapsible left rail** for intensive multi-view apps and a **clean horizontal top bar** for focused smaller utilities.
- **Focus, Icons & Motion**: Default **Quiet Tinted Halo** focus ring (`3px` `--dk-accent-halo`; secondary `2px` accent offset). Use **Phosphor** or **Iconoir** (`1.5px`) exclusively—muted KPI icon tiles are great when paired cleanly with an inline tabular delta. Keep motion strictly **Crisp Functional (`120–150ms`)** with zero spring bounce.
- **Web Stack (v0.1)**: Standardize React interactive primitives strictly on **Base UI** + **TanStack Table**.
- **3-Tier Charts**: Use `adapters/charts/resolve-chart-tokens.ts` across **Observable Plot** (analytical SVG), **uPlot** (high-density Canvas telemetry), and **TradingView Lightweight Charts** (financial OHLC with compliant Apache-2.0 attribution).
- **Zero Lifted Font Files**: Never commit `.woff2`/`.ttf`/`.otf` font binaries. Reference upstream `@fontsource/*` packages or native OS fonts per `tokens/fonts.json`.

## 3. Mandatory Verification Gate

Before finishing any UI change, run:

```bash
designkit audit <target-path> --json
```

Resolve all reported `error` violations (raw colors, banned gradients/glassmorphism, radius ceiling violations, vendored font binaries) before committing.
