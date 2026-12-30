/**
 * designkit theme-init.js
 * Zero-FOUC theme resolution contract:
 *   1. Explicit user choice persisted in localStorage ('light' | 'dark' | 'system')
 *   2. Visitor OS/browser prefers-color-scheme
 *   3. Industry-standard Light fallback when no preference is advertised
 *
 * Inline in <head> before first paint or import from your app entrypoint.
 */
(function initDesignKitTheme() {
  const STORAGE_KEY = 'designkit-theme-mode';
  const root = document.documentElement;
  const mq = typeof window !== 'undefined' && window.matchMedia
    ? window.matchMedia('(prefers-color-scheme: dark)')
    : null;

  function readPref() {
    try {
      const saved = window.localStorage.getItem(STORAGE_KEY);
      if (saved === 'light' || saved === 'dark' || saved === 'system') return saved;
    } catch (_) {
      // Ignore storage access errors in restricted frames
    }
    return 'system';
  }

  function resolveMode(pref) {
    if (pref === 'light' || pref === 'dark') return pref;
    return mq && mq.matches ? 'dark' : 'light';
  }

  function applyTheme(pref) {
    const mode = resolveMode(pref);
    root.dataset.themePref = pref;
    root.dataset.theme = mode;
    root.style.colorScheme = mode;
    window.dispatchEvent(new CustomEvent('designkit:themechange', { detail: { pref, mode } }));
    return mode;
  }

  const initialPref = readPref();
  applyTheme(initialPref);

  if (mq && typeof mq.addEventListener === 'function') {
    mq.addEventListener('change', () => {
      if (readPref() === 'system') applyTheme('system');
    });
  }

  window.__designkitTheme = {
    getPreference: readPref,
    getResolvedMode: () => resolveMode(readPref()),
    setPreference(nextPref) {
      const valid = nextPref === 'light' || nextPref === 'dark' ? nextPref : 'system';
      try {
        window.localStorage.setItem(STORAGE_KEY, valid);
      } catch (_) {
        // Ignore storage write failures
      }
      return applyTheme(valid);
    }
  };
})();
