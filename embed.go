package designkit

import "embed"

// EmbeddedAssets bundles canonical W3C DTCG tokens, font provenance manifest,
// and zero-FOUC theme-init helper so `designkit` works deterministically from
// any directory after installation to ~/.local/bin/designkit.
//
//go:embed tokens/base/*.json tokens/dnas/*.json tokens/motifs/*.json tokens/fonts.json adapters/theme-init.js
var EmbeddedAssets embed.FS
