# ADR 0001: Two-Tier W3C DTCG Token Architecture & Multi-Platform Native Outputs

- **Status**: Accepted
- **Date**: 2026-12-31
- **Context**: AI coding agents default to generic "Coding Agent Style" (indigo/cyan gradients, dark-only glassmorphism, bulbous cards) when building UIs. Baking visual tokens, CSS presets, docs, and specimen galleries into `agentkit` would conflate AI harness runtime governance with frontend/desktop aesthetics.

## Decision

1. **Standalone `designkit` Repository**: Govern visual craft, tokens, and UI auditing in its own repo (`~/Projects/designkit`), integrating with `agentkit` solely via a thin skill/workspace bridge.
2. **Two-Tier Design System**:
   - **Universal Craft Baseline** (`tokens/base/foundation.tokens.json`): Locked Precision (`6px`/`4px`) radii with `10px` hard ceiling, Whisper Lift surface separation, Balanced Studio density, Sans + Mono typography, Accent CTA, Quiet Tinted Halo focus ring, Crisp Functional (`120–150ms`) motion, and first-class Light/Dark resolution (`User Toggle` → `prefers-color-scheme` → `Light` fallback).
   - **Archetype-Scoped DNAs & Motifs** (`tokens/dnas/`, `tokens/motifs/`): Products choose a DNA suited to their archetype (`dashboard-core`, `expressive-app`, or `scoped-motif`) all implementing the exact same semantic token surface.
3. **W3C DTCG (`v2025.10`) → Multi-Platform Native Outputs**:
   - Canonical tokens are authored once in W3C DTCG JSON and compiled deterministically into **Web** (CSS custom properties, Tailwind v4 `@theme`, TS constants), **KDE Plasma 6 QML**, **macOS SwiftUI**, and **Windows WinUI 3 XAML** via both `designkit tokens build` (zero-dep Go emitter) and `build/sd.config.mjs` (Style Dictionary v4).
4. **React-First Web Primitives (v0.1)**: Narrow web adapter recipes initially to **React (`Base UI` + `TanStack Table`)** while keeping the underlying CSS/DTCG contract framework-agnostic for future expansion.
5. **Upstream Font Provenance**: Never commit third-party font binaries; track upstream `@fontsource/*` packages and native OS fonts declaratively in `tokens/fonts.json` and enforce zero vendored binaries in `designkit audit`.

## Consequences

- Agents receive deterministic CLI commands (`designkit list`, `designkit init`, `designkit audit --json`) instead of vague prose guidelines.
- Web apps and machine-native desktop utilities (`agentkit` Plasmoid / SwiftUI MenuBarExtra / WinUI tools) share a single verified visual identity with zero runtime bloat.
