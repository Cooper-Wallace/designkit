# `designkit` React Primitive Standard (v0.1)

For v0.1, `designkit` focuses its web interactive layer strictly on **React** to maintain sharp craft and specialization:

- **Interactive Primitives**: [**Base UI**](https://base-ui.com) (`@base-ui/react`, MIT) — unstyled, accessible dialogs, menus, popovers, tabs, selects, switches, tooltips, and form controls.
- **Data Grids & Tables**: [**TanStack Table**](https://tanstack.com/table) (`@tanstack/react-table`, MIT) — headless sorting, filtering, pagination, and virtualization with mandatory `tabular-nums` alignment.
- **Iconography**: [**Phosphor Icons**](https://phosphoricons.com) (`@phosphor-icons/react`, MIT) or [**Iconoir**](https://iconoir.com) (`iconoir-react`, MIT) — never mix icon libraries or use emojis as UI chrome.
- **Fonts (Upstream Only)**: Install `@fontsource-variable/ibm-plex-sans` and `@fontsource-variable/jetbrains-mono` as app dependencies (never vendor `.woff2` files into git).

## Focus & State Styling Contract

Map Base UI `data-*` attributes directly to `designkit` CSS custom properties:

```css
/* Quiet Tinted Halo (Default) */
.dk-control:focus-visible {
  outline: none;
  border-color: var(--dk-accent);
  box-shadow: 0 0 0 var(--dk-focus-halo-width) var(--dk-accent-halo);
}

/* Crisp 2px Accent Offset (Secondary Keyboard Profile) */
.dk-control[data-focus-profile="offset"]:focus-visible {
  outline: var(--dk-focus-offset-width) solid var(--dk-accent);
  outline-offset: var(--dk-focus-offset-gap);
}

/* Active state tab/item */
.dk-tab[data-selected] {
  background-color: var(--dk-accent-soft);
  color: var(--dk-accent);
  border-color: var(--dk-accent);
}
```
