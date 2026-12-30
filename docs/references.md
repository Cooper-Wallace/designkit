# External References & Open-Source Tooling Catalog

Verified modern, tech-forward public design systems and open-source building blocks informing `designkit`.

---

## 1. Public Design System Directories & Standards
- **W3C Design Tokens (DTCG `v2025.10`)** — https://tr.designtokens.org *(canonical `$value`/`$type`/`$description` JSON schema)*
- **The Component Gallery** — https://component.gallery *(cross-system component nomenclature & pattern comparisons)*
- **Design Systems Surf** — https://designsystems.surf *(modern index of foundations, states, and token structures)*
- **DesignSystems.one** — https://designsystems.one *(filterable visual catalog + contrast/grid workbench)*

## 2. Tech-Forward Public Design Systems (Reference Benchmarks)
- **IBM Carbon** (`https://www.carbondesignsystem.com/`) — 4-theme contextual token architecture, mathematical 2x grid, and **IBM Plex** typography.
- **GitHub Primer** (`https://primer.style/`) — Strict separation between raw primitives (forbidden in UI) and functional tokens with seamless Light/Dark/High-Contrast parity.
- **Grafana Saga** (`https://grafana.com/developers/saga`) — Light/Dark parity engineered for dense observability dashboards and time-series alerts.
- **Elastic EUI** (`https://eui.elastic.co/`) — Filter bars, query builders, data grids, and compact vs. balanced density modes.
- **Nord Design System (Nordhealth)** (`https://nordhealth.design/`) — Calm, authoritative clinical precision with strict token discipline and zero visual fluff.
- **Vercel Geist** (`https://vercel.com/geist`) — Structured 10-step role-locked color scales and crisp dark-mode border luminance.
- **Atlassian Design System** (`https://atlassian.design/`) — Clean semantic token naming taxonomy (`foundation.property.role.state`).
- **Adobe Spectrum + Leonardo** (`https://spectrum.adobe.com/` / `https://leonardocolor.io`) — Algorithmic contrast-targeted color ramp generation.
- **Shopify Polaris** (`https://polaris.shopify.com/`) — Clear boundary between dense workspace back-office UI and marketing pages.
- **Wise Design** (`https://wise.design/`) — Distinct modern financial trust palette without generic SaaS tropes.
- **U.S. Graphics Company / SRCL** (`https://usgraphics.com` / `https://sacred.computer`) — Explicit anti-fluff engineering clarity and CLI/web parity.
- **Financial Times Origami** (`https://origami.ft.com/`) & **Tufte CSS** (`https://edwardtufte.github.io/tufte-css/`) — High-signal analytical tables and minimal-chrome data presentation.

## 3. Recommended Open-Source Stack
- **Token Compiler**: **Style Dictionary v4** (`Apache-2.0`, https://styledictionary.com) + `designkit`'s pure-Go offline DTCG emitter for Web CSS/Tailwind v4, KDE Plasma 6 QML, macOS SwiftUI, and Windows WinUI XAML.
- **Perceptual Color Tools**: **OKLCH Picker** (`MIT`, https://oklch.com), **Radix Colors** (`MIT`, https://radix-ui.com/colors), **Adobe Leonardo** (`Apache-2.0`, https://leonardocolor.io), **Huetone** (`MIT`, https://huetone.ardov.me).
- **Web Primitives (v0.1 React Focus)**: **Base UI** (`MIT`, https://base-ui.com) + **TanStack Table** (`MIT`, https://tanstack.com/table).
- **Iconography**: **Phosphor Icons** (`MIT`, https://phosphoricons.com) or **Iconoir** (`MIT`, https://iconoir.com).
- **Typography (Upstream Reference Only — SIL OFL 1.1)**: **IBM Plex** (`github.com/IBM/plex`), **JetBrains Mono** (`github.com/JetBrains/JetBrainsMono`), **Geist** (`github.com/vercel/geist-font`), **Instrument Sans** (`github.com/Instrument/instrument-sans`) via `@fontsource/*` npm packages or OS-native system fonts.
- **3-Tier Data Visualization**:
  - **Observable Plot** (`ISC`, https://github.com/observablehq/plot) — Analytical/statistical SVG with native CSS `var(--*)` inheritance.
  - **uPlot** (`MIT`, https://github.com/leeoniya/uPlot) — 60fps high-density time-series telemetry (Canvas).
  - **TradingView Lightweight Charts** (`Apache-2.0` with visible attribution notice, https://github.com/tradingview/lightweight-charts) — Financial OHLC candlesticks & volume.
- **Living Showcase Portal**: **Astro Starlight** (`MIT`, https://github.com/withastro/starlight).
- **Automated Auditing**: `designkit audit` (Go static scanner) + optional **Stylelint** (`stylelint-declaration-strict-value`), **Biome** (`noTailwindRawColors`, `noTailwindArbitraryValue`) / **`eslint-plugin-better-tailwindcss`**, and **Playwright + `@axe-core/playwright`** (`MPL-2.0`, WCAG 2.2 AA).
