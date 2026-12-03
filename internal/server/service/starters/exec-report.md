# Executive Report — Warm Editorial Style Guide

> **Use for**: Quarterly business reviews, board memos, strategy readouts, and customer-facing executive summaries.

## 1. Visual Identity & Color Tokens

Adopt a calm, warm paper-and-ink editorial aesthetic. Avoid harsh pure-black text, neon gradients, and heavy drop shadows.

```css
:root {
  --bg-canvas: #faf9f5;       /* Warm parchment background */
  --bg-surface: #ffffff;      /* Elevated card & table surface */
  --bg-subtle: #f3f1ea;       /* Callout & table header fill */
  --border-hairline: #ded9ce; /* 1px crisp structural divider */
  --border-subtle: #ebe7dd;   /* Row divider */

  --ink-primary: #141413;     /* Headlines & primary body */
  --ink-secondary: #5e5d59;   /* Subtitles, table headers, captions */
  --ink-muted: #87867f;       /* Dates, footnotes, axis labels */

  --accent: #c96442;          /* Terracotta: primary highlight & chart line */
  --accent-soft: #f8efea;     /* Subtle highlight fill */
  --positive: #2e6f40;        /* Positive delta & status */
  --positive-soft: #eaf3ec;
  --warning: #9a6700;         /* Caution status */
  --warning-soft: #faf2e1;
}
```

## 2. Typography & Scale

- **Display & Section Headings**: `"Newsreader", "Iowan Old Style", "Georgia", "Songti SC", "STSong", serif`
  - Document H1: `32px / 1.2`, weight `500`, `letter-spacing: -0.02em`
  - Section H2: `21px / 1.3`, weight `500`, top margin `40px`, bottom hairline border
- **Body, Tables & UI**: `"Plus Jakarta Sans", "Inter", -apple-system, BlinkMacSystemFont, "PingFang SC", sans-serif`
  - Body text: `15.5px / 1.68`, color `var(--ink-primary)`, max paragraph width `68ch`
  - Numeric alignment: Always set `font-variant-numeric: tabular-nums` on KPI values, tables, and percentages.

## 3. Layout & Rhythm

- **Single Reading Column**: Centered container `max-width: 860px`, padding `48px 24px 72px`.
- **Masthead**: Kicker pill/eyebrow (quarter + team), serif H1, 1–2 sentence executive dek, and metadata row (Author · Date · Confidentiality).
- **4-Card KPI Strip**: `grid-template-columns: repeat(4, minmax(0, 1fr))` (`2x2` below `720px`). Each card has a muted label, large serif or tabular metric (`28px`), and a compact delta pill.
- **Zero-Shadow Cards**: Use `1px solid var(--border-hairline)` and `border-radius: 12px` instead of box shadows.

## 4. Components & Data Visualization

- **Executive Callout**: Left `3px solid var(--accent)` bar on `--bg-subtle` background for the 2–3 key takeaways.
- **Tables**: Full-width, `border-collapse: collapse`, uppercase/small-caps `11.5px` header on `--bg-subtle`, `1px solid var(--border-subtle)` row borders, right-aligned numeric columns, optional inline horizontal progress bars.
- **Charts**: Self-contained inline `<svg>` with `viewBox`, subtle horizontal gridlines (`#ebe7dd`), terracotta (`#c96442`) primary series, muted slate (`#87867f`) comparison series, and lightweight JS hover/click inspection.

## 5. Self-Contained & Print Constraints

- **100% Self-Contained HTML**: Inline all CSS and JS; use inline `<svg>` only. Never reference external fonts, CDNs, scripts, images, or `fetch()` calls.
- **Print-Friendly**: Include `@media print` rules removing interactive controls and keeping page breaks clean.
