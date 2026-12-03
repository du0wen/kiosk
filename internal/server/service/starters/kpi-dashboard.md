# KPI Dashboard — Swiss Precision Style Guide

> **Use for**: Operational telemetry, SaaS growth dashboards, funnel analytics, and weekly metric snapshots.

## 1. Visual Identity & Color Tokens

High-clarity Swiss analytical grid: cool neutral canvas, crisp white cards, sharp tabular typography, and disciplined semantic chart colors.

```css
:root {
  --bg-canvas: #f6f8fb;
  --bg-card: #ffffff;
  --bg-muted: #f1f5f9;
  --border: #e2e8f0;
  --border-strong: #cbd5e1;

  --ink-primary: #0f172a;
  --ink-secondary: #475569;
  --ink-muted: #64748b;

  --blue: #2563eb;       /* Primary series & active control */
  --blue-soft: #eff6ff;
  --teal: #0d9488;       /* Secondary series / positive trend */
  --teal-soft: #f0fdfa;
  --amber: #d97706;      /* Warning / mid-tier */
  --amber-soft: #fffbeb;
  --rose: #e11d48;       /* Negative delta */
  --rose-soft: #fff1f2;
}
```

## 2. Typography & Numeric Discipline

- **Font Stack**: `-apple-system, BlinkMacSystemFont, "Inter", "Segoe UI", "PingFang SC", sans-serif` (monospace `ui-monospace, SFMono-Regular, Menlo, monospace` for IDs/deltas).
- **Mandatory Tabular Numerals**: Apply `font-variant-numeric: tabular-nums` to every metric, percentage, sparkline label, and table cell.
- **Scale**:
  - Dashboard Title: `22px / 1.25`, weight `600`, `letter-spacing: -0.02em`
  - KPI Hero Number: `28px / 1.15`, weight `600`, `letter-spacing: -0.02em`
  - Card Title: `14px / 1.4`, weight `600`
  - Micro Label: `12px / 1.3`, weight `500`, color `var(--ink-muted)`

## 3. Grid & Layout Structure

- **Container**: `max-width: 1200px`, margin `0 auto`, padding `28px 24px 48px`.
- **Top Control Bar**: Left title + live range summary; right segmented timeframe switcher (`7D` / `30D` / `90D`) that dynamically updates all cards and charts.
- **12-Column Responsive Grid** (`gap: 16px`):
  - **Row 1**: 4 equal KPI cards (`span 3` each, `span 6` on tablet, `span 12` on mobile) with metric, delta pill, and inline SVG sparkline.
  - **Row 2**: Primary trend chart (`span 8`) + Conversion/Breakdown panel (`span 4`).
  - **Row 3**: Sortable or scannable detail table (`span 12`).

## 4. Interactive & Chart Conventions

- **Interactive Timeframe / Filter**: All numbers, SVG paths, and labels must update smoothly from an embedded JSON dataset in `<script>`.
- **Inline SVG Charts**:
  - Crisp `1px` horizontal dashed gridlines (`#e2e8f0`).
  - Smooth area fill under primary curve (`rgba(37, 99, 235, 0.10)`).
  - Interactive hover crosshair + floating tooltip showing exact period values.
- **No Wall of Text**: Keep cards scannable—use concise labels, badges, and micro-bars rather than prose paragraphs.

## 5. Self-Contained Constraints

- **Zero External Assets**: Inline all CSS, JavaScript, and SVG icons/charts. No CDN chart libraries, external fonts, or network requests.
