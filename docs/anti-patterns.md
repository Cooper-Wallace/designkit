# `designkit` Anti-Slop Guardrails ("Never X → Always Y")

Coding agents drift toward a recognizable "AI SaaS" mean unless concrete negative constraints are enforced in both prompts and static audits (`designkit audit`).

| Anti-Pattern ("Coding Agent Style") | Never Do This | Always Do This Instead | Enforced By |
| :--- | :--- | :--- | :--- |
| **Raw / Improvised Palette Classes** | `bg-slate-900`, `text-indigo-400`, `border-zinc-800`, hardcoded `#0f172a` | Semantic tokens only: `bg-canvas`, `bg-surface`, `text-ink`, `border-hairline` (`--dk-*`) | `designkit audit` (`no-raw-color`) |
| **Decorative Gradients** | `bg-gradient-to-r from-purple-500 to-cyan-500`, gradient text headers, gradient buttons | Flat semantic surfaces (`--dk-surface`) and solid signature `--dk-accent` CTAs | `designkit audit` (`no-ai-slop-gradient`) |
| **Fake Glassmorphism & Heavy Shadows** | `backdrop-blur-md` on solid cards, `shadow-xl`, `shadow-2xl`, neon drop glows | **Whisper Lift** (`1px` border + `--dk-elevation-surface`) or **Flat Hairline** (`1px`, zero shadow) | `designkit audit` (`no-fake-glass`, `no-heavy-shadow`) |
| **Bulbous AI Cards** | `rounded-2xl` (`16px`), `rounded-3xl` (`24px`), pill-shaped dashboard panels | **Precision** (`6px` containers / `4px` controls), `0px` Razor, or max **`10px`** Soft Utility | `designkit audit` (`radius-ceiling`) |
| **Emoji UI Icons & Mixed Sets** | 🚀/⚡/🔥 in headers or buttons; mixing Lucide + Heroicons + FontAwesome | One cohesive icon library (**Phosphor** or **Iconoir** `1.5px`) with consistent stroke weight | `SKILL.md` + review |
| **Marketing Hero Inside Tools** | Pill badges ("✨ Powered by AI"), 3-column SaaS feature cards inside a workbench | Direct workbench header with context metadata, range/filter controls, and primary action | `SKILL.md` + review |
| **Proportional Numbers in Metrics** | Default font spacing in KPI tiles, tables, latency readouts, and axis ticks | `font-variant-numeric: tabular-nums` (`tabular-nums` + `--dk-font-mono`) on all numeric data | `designkit audit` (`tabular-nums`) |
| **Playful Spring Bounce in Tools** | `350ms+` overshoot springs, pulsing status dots, staggered card entrance fades | **Crisp Functional** (`120–150ms`, `cubic-bezier(0.2, 0, 0, 1)`) + `prefers-reduced-motion` | `designkit audit` (`no-bounce-motion`) |
| **Dark-Only Hardcoding** | Shipping only dark surfaces or ignoring visitor OS color scheme | Dual-mode Light + Dark with `User Toggle` → `prefers-color-scheme` → **Light** fallback | `theme-init.js` + Playwright |
| **Lifted Font Binaries** | Checking `.woff2`/`.ttf`/`.otf` files from third-party foundries into git | Declarative upstream references in `tokens/fonts.json` (`@fontsource/*` or native OS fonts) | `designkit audit` (`no-vendored-fonts`) |
| **Full-App Motif Misuse** | Applying `blueprint-cad` to an entire daily dashboard or `terracotta-atelier` to a telemetry console | Respect each DNA's `scope` and `tier` (`dashboard-core` vs `expressive-app` vs `scoped-motif`) | `designkit init` / `audit` |
