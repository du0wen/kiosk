# Technical Architecture RFC — Engineering Monograph Style Guide

> **Use for**: Architecture RFCs, system design specs, post-mortems, migration plans, and API design proposals.

## 1. Visual Identity & Color Tokens

Clean technical monograph inspired by Stripe Docs and classic RFCs: high-contrast ink on pure white, cool slate code surfaces, and restrained indigo accents.

```css
:root {
  --bg-page: #ffffff;
  --bg-surface: #f8fafc;
  --bg-code: #f1f5f9;
  --border: #e2e8f0;

  --ink-primary: #0f172a;
  --ink-secondary: #334155;
  --ink-muted: #64748b;

  --accent: #4338ca;        /* Indigo: links, active TOC, badges */
  --accent-soft: #eef2ff;
  --green: #15803d;         /* Accepted / recommended */
  --green-soft: #dcfce7;
  --amber: #b45309;         /* Trade-off / caution */
  --amber-soft: #fef3c7;
}
```

## 2. Typography & Code

- **Prose**: `-apple-system, BlinkMacSystemFont, "Inter", "PingFang SC", sans-serif`, `15.5px / 1.7`.
- **Code & Identifiers**: `"JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, monospace`, `13px / 1.55`.
- **Headings**: Numbered sections (`1. Context`, `2. Proposed Design`, `3. Trade-offs`) with clear anchor IDs (`#context`, `#design`).

## 3. Two-Column Documentation Layout

- **Outer Wrapper**: `max-width: 1100px`, `display: grid; grid-template-columns: 220px minmax(0, 1fr); gap: 48px` (collapses to single column below `900px`).
- **Sticky Left TOC**: `position: sticky; top: 32px`, highlighting the currently visible section on scroll via `IntersectionObserver`.
- **Reading Column**: `max-width: 760px` so prose lines stay comfortable (`65–75ch`).
- **RFC Metadata Header**: Status pill (`Accepted` / `Proposed`), RFC ID, Authors, Target Release, and Last Updated in a structured 4-cell metadata strip.

## 4. Technical Diagram & Decision Components

- **Architecture Diagrams**: Crisp inline `<svg>` block diagrams using rounded `8px` boxes, `1.5px` strokes, directional arrowheads, and subtle zone grouping (`stroke-dasharray`).
- **Trade-off Matrix**: Clean comparison table contrasting options across Latency, Complexity, Cost, and Failure Mode with semantic status badges.
- **Collapsible Alternatives**: Use native `<details>` / `<summary>` blocks for "Rejected Alternatives" or deep-dive schemas so the main narrative stays focused.
- **Copyable Code Blocks**: Include a lightweight one-click `Copy` button on `<pre>` blocks.

## 5. Self-Contained Constraints

- **Zero External Assets**: Inline all CSS, JS, and SVG diagrams. No external Mermaid CDN, Prism CDN, or Google Fonts.
