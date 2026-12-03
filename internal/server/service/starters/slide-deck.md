# Interactive Slide Deck — Dark Editorial Style Guide

> **Use for**: Product vision decks, engineering all-hands presentations, customer pitches, and launch walkthroughs.

## 1. Visual Identity & Color Tokens

Cinematic dark editorial stage: deep obsidian canvas, subtle slate elevation, warm ivory typography, and a focused amber-coral accent.

```css
:root {
  --bg-stage: #0b0c0e;
  --bg-card: #14161a;
  --bg-card-alt: #1a1d23;
  --border: #262930;

  --ink-primary: #f5f3ee;     /* Warm ivory */
  --ink-secondary: #a1a1aa;   /* Muted zinc */
  --ink-muted: #71717a;

  --accent: #e88b5a;          /* Warm amber-coral */
  --accent-soft: rgba(232, 139, 90, 0.14);
  --teal: #2dd4bf;            /* Secondary data accent */
}
```

## 2. Stage & Navigation Mechanics

- **Viewport-Locked Stage**: `100vw x 100vh` (`overflow: hidden`) with a centered slide frame (`max-width: 1120px`, `padding: 48px 56px`).
- **Navigation**:
  - Keyboard: `ArrowRight` / `Space` / `PageDown` (next), `ArrowLeft` / `PageUp` (previous), `Home` / `End`.
  - Bottom HUD bar: Slide counter (`02 / 06`), clickable progress dots, and Previous / Next buttons.
  - Smooth opacity + `12px` vertical/horizontal transition (`240ms cubic-bezier(0.22, 1, 0.36, 1)`).

## 3. Slide Archetypes & Typography

- **Display Title**: `"Newsreader", Georgia, "Songti SC", serif` (`clamp(36px, 5vw, 60px)`, `line-height: 1.08`, `letter-spacing: -0.025em`).
- **UI & Bullets**: `-apple-system, BlinkMacSystemFont, "Inter", "PingFang SC", sans-serif` (`18px–20px` body, max 3–4 concise bullets per slide, ≤ 12 words per bullet).
- **Recommended Archetypes**:
  1. **Title Slide**: Eyebrow pill, large serif headline, concise subtitle, presenter/date footer.
  2. **Thesis / Problem Slide**: Bold 2-column contrast (Before vs. After) or centered statement.
  3. **3-Pillar Grid**: 3 equal dark cards with numbered `01 / 02 / 03` accent markers.
  4. **Big Stat Slide**: 2–3 oversized tabular numbers (`clamp(44px, 6vw, 72px)`) with short context captions.
  5. **Chart Slide**: Clean inline SVG trajectory chart on dark background with glowing accent line.

## 4. Self-Contained Constraints

- **100% Self-Contained**: Inline CSS, JS, and SVG only. No external fonts, images, or presentation frameworks (no Reveal.js CDN).
