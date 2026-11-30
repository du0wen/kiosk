# 09 - UI and Style Guidelines

[简体中文](../zh-CN/09-UI与样式规范.md)

Apply these guidelines to the web console, the built-in `/v/{id}` viewer, and the browser callback for CLI login. Use shared CSS classes and component variants.

## Design principles

Use warm parchment for the canvas and warm stone for navigation. Give cards definition with a 1 px border and reserve shadows for floating menus and dialogs. Use a humanist serif for page and card headings and a clean sans-serif for forms, tables, and controls. Keep each row to at most two actions of equal prominence. Use pill switches for Boolean policies and localize all visible interface text.

## Color tokens

| Role | CSS tokens |
|---|---|
| Canvas and surfaces | `--bg-canvas #faf9f5`, `--bg-sidebar #f3f1ea`, `--bg-surface #ffffff`, `--bg-subtle #ece9e0`, `--bg-hover #e5e1d6` |
| Text | `--ink-primary #141413`, `--ink-secondary #5e5d59`, `--ink-tertiary #87867f`, `--ink-on-accent #ffffff` |
| Borders and focus | `--border-subtle #ebe7dd`, `--border-default #ded9ce`, `--border-strong #c7c1b4`, `--focus-ring rgb(201 100 66 / 26%)` |
| Accent | `--accent #c96442`, `--accent-hover #b55535`, `--accent-subtle #f8efea` |
| Semantic states | `--success #2e6f40` / `--success-subtle #eaf3ec`, `--warning #9a6700` / `--warning-subtle #faf2e1`, `--danger #b83b2a` / `--danger-subtle #fbece9` |

## Typography

The serif stack uses Newsreader, Source Serif 4, Georgia, Songti SC, and STSong. The sans-serif stack uses Plus Jakarta Sans, Inter, system fonts, and PingFang SC. The monospace stack uses JetBrains Mono, SFMono-Regular, and Menlo.

| Element | Family | Size / line height / weight |
|---|---|---|
| Page heading | Serif | 26 px / 1.25 / 500 with `-0.02em` tracking |
| Card and dialog heading | Serif | 18 px / 1.35 / 500 |
| Section heading | Sans | 14 px / 1.4 / 600 |
| Body and controls | Sans | 14 px / 1.55 / 400–500 |
| Table headings, labels, badges | Sans | 12 px / 1.4 / 500 |
| Short IDs, tokens, and code | Mono | 12.5 px / 1.5 / 400 |

Use `font-variant-numeric: tabular-nums` for metrics, file sizes, view counts, quota values, and dates.

## Layout and responsive behavior

- Use a 244 px desktop sidebar with a warm stone surface and a 1 px border. Center the main area. List views use a 1080 px maximum width with `36px 40px` padding. Settings views use 760 px. Standalone cards use 420 px, or 520 px for setup.
- Use 6 px radii for inline code and small buttons, 8 px for standard controls and navigation, and 12 px for cards, panels, table frames, and dialogs. Menus use `0 8px 24px rgb(20 20 19 / 8%)` shadows and dialogs use `0 24px 60px rgb(20 20 19 / 16%)`.
- Use a four-column grid for four key metrics and switch to a 2 × 2 grid on narrow screens.
- At 880 px or below, replace the fixed sidebar with a 52 px sticky top bar containing the drawer button, wordmark, and language picker. Open the sidebar as a drawer with a backdrop. Support dismissal through the backdrop, navigation, Escape, or the drawer close button. Keep the desktop sidebar collapsible.
- Use `min-width: 0` on the main content and grid items. Wrap data tables in `.table-scroll` and attach row menus to `document.body` so they can escape scrolling containers. At 640 px or below, use one column for `.form-grid-2` and `.quota-grid`, and make `.segmented-tabs` scroll horizontally.

## Components

| Component | Rules |
|---|---|
| Buttons | Standard height is 34 px and compact height is 28 px. Use one solid accent primary action per main view. Secondary buttons use a white surface and strong border. Ghost buttons use a transparent surface with a hover fill. Danger buttons use a soft red fill for deletion or emergency unpublishing. |
| Segmented tabs | Use a warm stone track with 3 px padding and a 10 px radius. Selected tabs use a white surface and subtle shadow. Other tabs use secondary ink. |
| Settings switches | Use `.setting-row` with a bold label and secondary description on the left and a 38 × 22 px pill switch on the right. Use the accent for the on state. |
| Tables | Use 12 px tertiary headings on `#f7f5ee` with 12 px vertical padding. Keep row actions to Copy link and the overflow menu. Put history, export, rename, visibility, and delete in the menu. |
| Dropdowns | Use `selectBox` for workspace, language, visibility, sorting, and other enums. The white trigger is 34 px or 28 px with a strong border, 14 px chevron, and accent focus ring; set `min-width: 0` on `.field`, `.select-wrap`, and `.select-trigger` (`minmax(0, 1fr)` grid tracks) so long labels truncate cleanly with a `title` tooltip instead of overflowing `.form-grid-2`. Use an 8 px white popover with 4 px padding, menu shadow, and automatic right-edge alignment inside modals. Highlight the active option with the soft accent and a check mark. Support keyboard arrows and outside-click dismissal. |
| Icons and empty states | Use 15–16 px monochrome line icons with `stroke-width="1.75"` and `currentColor`. Center empty states with a line icon, serif heading, short instruction, and optional action. |
| Health cards | Use `.health-card` with a component label and `.status-dot`, a serif headline metric, and a one-line status detail. Use semantic green, amber, or red with a soft halo, and a hollow tertiary dot for disabled services. |

## Language and styles

Place a compact globe language picker at the top of the sidebar and on standalone sign-in, sign-up, setup, invitation, and report cards. Offer **Interface language** under Organization settings → General and security (`/settings/general`). Apply changes immediately and persist them in `localStorage("kiosk_locale")`. Use the active locale for dates and the viewer toolbar, and translate user-facing enum labels.

Keep view styles in CSS classes. In `apps/web/src/views/*.ts`, inline styles are reserved for dynamic branding preview colors.

## Viewer and CLI callback

The built-in viewer uses the organization’s accent or the default `#c96442`. Give its toolbar a `#faf9f5` surface, a `#ded9ce` divider, and a small organization color dot. The CLI browser callback uses the same canvas, a centered white card, and a serif heading.
