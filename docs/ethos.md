# `designkit` Ethos & Visual Grammar

`designkit` exists to give web applications, analytical dashboards, and machine-native local utilities a **modern, tech-forward, durable visual craft** that stands apart from generic "Coding Agent Style."

---

## 1. Two-Tier Philosophy

1. **Universal Craft Baseline (Invariant)**: Every product shares the same semantic token API, Light/Dark parity, corner-radius ceiling, surface-elevation discipline, typography hygiene, and motion restraint.
2. **Archetype-Scoped Design DNAs (Varied Identity)**: Individual products select a DNA matched to their purpose rather than forcing one rigid skin across every domain:
   - **Dashboard Core**: `braun-instrument` *(benchmark #1)*, `nordic-paper` *(warmer calm #2)*.
   - **Expressive / Non-Dashboard**: `terracotta-atelier` *(media utilities, portals, creative tools — Sans + Mono)*.
   - **Scoped Motifs**: `blueprint-cad` *(embedded topology diagrams, schematics, presentation slides — never a full-app dashboard theme)*.

---

## 2. Locked Structural Rules

### Theme Resolution (Industry-Standard Light Fallback + Visitor Machine Preference)
Every DNA ships calibrated Light and Dark palettes. Web apps MUST resolve themes in this exact order:
1. Explicit user override (`System` / `Light` / `Dark`, persisted in `localStorage`)
2. Visitor OS/browser `prefers-color-scheme`
3. **Light** default fallback if no preference is advertised

### Corner Geometry
- **Default — Precision**: `6px` containers (`--dk-radius-container`), `4px` controls (`--dk-radius-control`).
- **Contextual Overrides**:
  - **Razor (`0px`)** for stacked/flush grids, split panes, or scoped technical motifs.
  - **Soft Utility (`10px` / `6px`)** sparingly for kinder user-facing showcase breaks.
- **Hard Global Ceiling**: **`10px`** (`--dk-radius-max-ceiling`). Bulbous `16px–24px` cards are forbidden.

### Surface Separation
- **Primary Default — Whisper Lift**: `1px` structural border (`--dk-border`) + subtle physical edge shadow in Light mode (`--dk-elevation-surface`); tonal step + `1px` hairline border (`shadow: none`) in Dark mode.
- **Secondary — Flat Hairline**: `1px` border with zero shadow for ultra-clean hardware/instrument consoles.

### Density Rhythm
- **Default — Balanced Studio**: `16px` card padding, `38px` table/list row height.
- **Secondary — Compact Instrument**: `12px` padding, `30px` row height for long lists, logs, and dense small tables.
- **Scoped — Airy**: `20px+` padding only on expressive/media pages where visual content carries attention.

### Typography & Label Grammar
- **Sans + Mono Only**: No serif display headings in `designkit`.
- **Normal UI Labels**: **Sentence-case quiet sans**; reserve monospace strictly for numbers, IDs, code, and timestamps.
- **Engineering / Telemetry Option**: **Uppercase tracked Mono** (`letter-spacing: 0.06em`) permitted for software-engineering and instrument UIs.
- **Mandatory `tabular-nums`**: All KPIs, table numeric columns, deltas, timers, and chart axes must enable `font-variant-numeric: tabular-nums`.

### Micro-Grammar
- **Primary CTA**: Uses the DNA's single signature **Accent** (`--dk-accent` / `--dk-accent-ink`).
- **Navigation Shell**: **Collapsible Left Rail** for intensive multi-view dashboards/workbenches; **Clean Horizontal Top Bar** for smaller, focused single-purpose tools.
- **Focus Ring**: **Quiet Tinted Halo** (`3px` `--dk-accent-halo`) as default; **Crisp `2px` Accent Offset** as secondary keyboard-heavy profile.
- **Iconography**: Single cohesive library (**Phosphor** `Regular`/`Fill` or **Iconoir** `1.5px`). Tasteful muted KPI icon badges (`--dk-accent-soft`) are welcome when paired cleanly with an inline tabular delta beside the metric.
- **Motion**: **Crisp Functional (`120–150ms`, `cubic-bezier(0.2, 0, 0, 1)`)**, honoring `prefers-reduced-motion`. Zero bounce/spring overshoot in functional tools.
- **Machine-Native First for Local Apps**: Prefer lightweight native UIs (KDE Plasma 6 QML/Kirigami, macOS SwiftUI, Windows WinUI 3) consuming compiled `designkit` tokens over shipping heavy Electron shells for local utilities.
- **Upstream Font Provenance**: Never commit third-party font binaries; reference upstream open-source sources via `tokens/fonts.json`.
