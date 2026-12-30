/**
 * designkit 3-tier chart token bridge.
 * Reads live CSS custom properties (--dk-*) from the active DNA & Light/Dark mode so
 * Observable Plot (SVG), uPlot (Canvas telemetry), and TradingView Lightweight Charts (OHLC)
 * stay visually unified without hardcoding hex values.
 */

export interface DesignKitChartTokens {
  canvas: string;
  surface: string;
  border: string;
  ink: string;
  inkMuted: string;
  accent: string;
  positive: string;
  negative: string;
  warning: string;
  series: [string, string, string, string];
  fontMono: string;
  fontSans: string;
}

export function resolveChartTokens(el: HTMLElement = document.documentElement): DesignKitChartTokens {
  const cs = getComputedStyle(el);
  const read = (name: string, fallback: string) => cs.getPropertyValue(name).trim() || fallback;

  return {
    canvas: read('--dk-canvas', '#F3F2EE'),
    surface: read('--dk-surface', '#FFFFFF'),
    border: read('--dk-border', '#D8D5CC'),
    ink: read('--dk-ink', '#171715'),
    inkMuted: read('--dk-ink-muted', '#5C5B55'),
    accent: read('--dk-accent', '#D9480F'),
    positive: read('--dk-positive', '#1F6E43'),
    negative: read('--dk-negative', '#B82E2E'),
    warning: read('--dk-warning', '#A66500'),
    series: [
      read('--dk-chart-1', '#D9480F'),
      read('--dk-chart-2', '#2D5D7B'),
      read('--dk-chart-3', '#1F6E43'),
      read('--dk-chart-4', '#6B6A63')
    ],
    fontMono: read('--dk-font-mono', '"JetBrains Mono", ui-monospace, monospace'),
    fontSans: read('--dk-font-sans', '"IBM Plex Sans", system-ui, sans-serif')
  };
}

/**
 * Tier 1: Observable Plot (ISC, SVG)
 * Style helper — Plot SVG nodes also inherit CSS custom properties natively.
 */
export function observablePlotStyle(tokens: DesignKitChartTokens) {
  return {
    background: 'transparent',
    color: tokens.ink,
    fontFamily: tokens.fontMono,
    fontSize: '12px',
    overflow: 'visible'
  } as const;
}

/**
 * Tier 2: uPlot (MIT, Canvas 2D — high-density 10k-500k+ point telemetry)
 */
export function uPlotThemeConfig(tokens: DesignKitChartTokens) {
  return {
    axes: [
      {
        stroke: tokens.inkMuted,
        font: `12px ${tokens.fontMono}`,
        grid: { stroke: tokens.border, width: 1, dash: [2, 3] },
        ticks: { stroke: tokens.border, width: 1 }
      },
      {
        stroke: tokens.inkMuted,
        font: `12px ${tokens.fontMono}`,
        grid: { stroke: tokens.border, width: 1, dash: [2, 3] },
        ticks: { stroke: tokens.border, width: 1 }
      }
    ],
    seriesPalette: tokens.series
  };
}

/**
 * Tier 3: TradingView Lightweight Charts (Apache-2.0 — financial OHLC/candlesticks)
 * NOTE: Apache-2.0 attribution requires keeping `attributionLogo: true` (or visible TradingView credit).
 */
export function lightweightChartsThemeConfig(tokens: DesignKitChartTokens) {
  return {
    layout: {
      background: { color: tokens.surface },
      textColor: tokens.inkMuted,
      fontFamily: tokens.fontMono,
      fontSize: 12,
      attributionLogo: true
    },
    grid: {
      vertLines: { color: tokens.border },
      horzLines: { color: tokens.border }
    },
    crosshair: {
      vertLine: { color: tokens.inkMuted, labelBackgroundColor: tokens.ink },
      horzLine: { color: tokens.inkMuted, labelBackgroundColor: tokens.ink }
    },
    candlestick: {
      upColor: tokens.positive,
      downColor: tokens.negative,
      borderUpColor: tokens.positive,
      borderDownColor: tokens.negative,
      wickUpColor: tokens.positive,
      wickDownColor: tokens.negative
    }
  };
}
