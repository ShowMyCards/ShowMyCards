---
name: ShowMyCards Website
description: The marketing and install site for ShowMyCards, the self-hosted Magic: The Gathering collection manager.
colors:
  cover-indigo: "#4f46e5"
  cover-indigo-bright: "#6366f1"
  link-indigo: "#818cf8"
  link-indigo-hover: "#a5b4fc"
  night-slate: "#020617"
  panel-slate: "#0f172a"
  rule-slate: "#1e293b"
  divider-slate: "#334155"
  heading-white: "#ffffff"
  body-mist: "#e2e8f0"
  lead-slate: "#cbd5e1"
  copy-slate: "#94a3b8"
  muted-slate: "#64748b"
  fine-print-slate: "#475569"
typography:
  display:
    fontFamily: "ui-sans-serif, system-ui, sans-serif"
    fontSize: "3.75rem"
    fontWeight: 700
    lineHeight: 1
    letterSpacing: "-0.025em"
  headline:
    fontFamily: "ui-sans-serif, system-ui, sans-serif"
    fontSize: "2.25rem"
    fontWeight: 700
    lineHeight: 1.11
    letterSpacing: "-0.025em"
  title:
    fontFamily: "ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 600
    lineHeight: 1.4
  subtitle:
    fontFamily: "ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: 1.56
  lead:
    fontFamily: "ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 400
    lineHeight: 1.78
  body:
    fontFamily: "ui-sans-serif, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.5
  small:
    fontFamily: "ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.43
  fine-print:
    fontFamily: "ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 400
    lineHeight: 1.33
  code:
    fontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.43
rounded:
  nav: "0.375rem"
  control: "0.5rem"
  panel: "0.75rem"
spacing:
  tight: "8px"
  stack: "16px"
  block: "24px"
  panel: "32px"
  group: "48px"
  intro: "64px"
  section: "96px"
  hero: "128px"
components:
  button-primary:
    backgroundColor: "{colors.cover-indigo}"
    textColor: "{colors.heading-white}"
    typography: "{typography.small}"
    rounded: "{rounded.control}"
    padding: "12px 20px"
  button-primary-hover:
    backgroundColor: "{colors.cover-indigo-bright}"
  link-cta:
    textColor: "{colors.lead-slate}"
    typography: "{typography.small}"
  link-cta-hover:
    textColor: "{colors.heading-white}"
  link-inline:
    textColor: "{colors.link-indigo}"
  link-inline-hover:
    textColor: "{colors.link-indigo-hover}"
  navbar:
    backgroundColor: "{colors.night-slate}"
    textColor: "{colors.copy-slate}"
    height: "4rem"
  nav-link:
    textColor: "{colors.copy-slate}"
    typography: "{typography.small}"
    rounded: "{rounded.nav}"
    padding: "8px 12px"
  nav-link-active:
    backgroundColor: "{colors.rule-slate}"
    textColor: "{colors.heading-white}"
  panel:
    backgroundColor: "{colors.panel-slate}"
    textColor: "{colors.copy-slate}"
    rounded: "{rounded.panel}"
    padding: "32px"
  code-block:
    backgroundColor: "{colors.night-slate}"
    textColor: "{colors.lead-slate}"
    typography: "{typography.code}"
    rounded: "{rounded.control}"
    padding: "16px"
  footer:
    backgroundColor: "{colors.night-slate}"
    textColor: "{colors.muted-slate}"
---

# Design System: ShowMyCards Website

<!-- Scope: the Astro marketing site in /website. The SvelteKit app in /frontend is covered by the root DESIGN.md. Product truth for both lives in the root PRODUCT.md. -->

## Overview

**Creative North Star: "The Binder Cover"**

The website is the cover of the binder that the app indexes. It is made from
the same materials as the app (cool slate and one indigo accent), so a
visitor who installs ShowMyCards recognises it at once. On the cover those
materials get more room: bigger type, wide margins, and one idea per
section. Its job is to tell a collector what ShowMyCards does and get it
running on their hardware. It frames the app and never competes with it.

The site is a small static Astro build styled entirely with Tailwind 4
utilities. Two custom scales live in `src/styles/global.css`: `brand`
(Tailwind's indigo) and `surface` (Tailwind's slate). It is dark only
(`color-scheme: dark`). The look is plain and credible, like a well-kept
open-source project page. It rejects generic SaaS templates (gradient
heroes, glassy cards, stock icon grids), fantasy and parchment Magic
styling, neon or gamer glow, and anything that could be mistaken for
official Wizards of the Coast branding.

**Known gaps:** `public/favicon.svg` is still Astro's default logo, there is
no ShowMyCards mark (the wordmark is bold white text), and the site shows no
imagery of the app yet.

**Key Characteristics:**
- Same family as the app: slate neutrals and an indigo accent on the same
  hue (Index Violet).
- Dark only, on the deepest slate (Night Slate).
- Generous space: 96px sections and a 42rem reading column.
- Flat. Panels separate by border and tone, not shadow.
- Install-first. Real commands and real configuration carry the pitch.

## Colors

Deep slate with one indigo accent. Colour means "act here" or "follow this
link", and nothing else.

### Primary
- **Cover Indigo** (#4f46e5, `brand-600`): the primary button, the one main
  action on a page. Text on it is Heading White.
- **Cover Indigo Bright** (#6366f1, `brand-500`): the primary button's hover
  and the focus ring. This is the app's Index Violet in Tailwind's older hex
  form, and it is the colour that ties the site to the app.
- **Link Indigo** (#818cf8, `brand-400`): inline links and
  environment-variable names in tables. It hovers to **Link Indigo Hover**
  (#a5b4fc, `brand-300`).

### Neutral
- **Night Slate** (#020617, `surface-950`): the page, navbar, footer, and
  the inset behind code blocks.
- **Panel Slate** (#0f172a, `surface-900`): raised panels such as the
  install steps on the download page.
- **Rule Slate** (#1e293b, `surface-800`): every border and divider, and the
  background of the active nav link.
- **Divider Slate** (#334155, `surface-700`): table header rules only.
- **Heading White** (#ffffff): headings, the wordmark, and hovered links.
- **Body Mist** (#e2e8f0, `surface-200`): the default body text colour.
- **Lead Slate** (#cbd5e1, `surface-300`): lead paragraphs, code, and table
  cells.
- **Copy Slate** (#94a3b8, `surface-400`): supporting copy, nav links, and
  section descriptions.
- **Muted Slate** (#64748b, `surface-500`): footnotes under panels and the
  footer tagline. It only reaches 4.24:1 on Night Slate and 3.75:1 on Panel
  Slate, which fails AA for small text.
- **Fine Print Slate** (#475569, `surface-600`): the Fan Content Policy
  notice. It only reaches 2.66:1, which fails AA.

### Named Rules
**The Same Binder Rule.** The site shares the app's materials: slate
neutrals and an indigo accent on the app's primary hue. Never introduce a
second accent hue, and never move the accent off indigo without changing
the app's primary too.

**The Legible Small Print Rule.** Text that must be read, including the Fan
Content Policy notice, meets WCAG 2.2 AA contrast. Copy Slate (7.87:1) is
the dimmest colour for text. *Drift to fix:* Muted Slate and Fine Print
Slate text currently fail AA. Move them to Copy Slate when those components
are next touched.

## Typography

**UI Font:** the system sans stack (`ui-sans-serif, system-ui, sans-serif`,
Tailwind's default). No webfont is loaded, so the site renders in each
visitor's native UI font. That keeps pages fast and makes the site feel
like a tool, not a brochure.

**Code Font:** the system monospace stack (`font-mono`), for commands,
environment variables, and inline values.

### Hierarchy
- **Display** (700, 3.75rem, line height 1, -0.025em tracking): the home
  page hero only. It steps down to 2.25rem below 640px.
- **Headline** (700, 2.25rem, -0.025em tracking): the title of every other
  page. It steps down to 1.875rem below 640px.
- **Title** (600, 1.25rem): section headings inside a page, such as each
  feature or each install panel.
- **Subtitle** (600, 1.125rem): smaller headings in grids and lists, such as
  the home page highlights and docs groups.
- **Lead** (400, 1.125rem, 2rem line height): the paragraph under a page
  title, in Lead Slate.
- **Body** (400, 1rem, 1.5): descriptive copy, in Copy Slate.
- **Small** (400 to 600, 0.875rem): buttons, nav links, tables, footnotes,
  and short copy in grids.
- **Fine Print** (400, 0.75rem): the legal notice only.

### Named Rules
**The Room to Breathe Rule.** This is the cover, not the index. Body copy is
16px with an 18px lead, and hierarchy comes from size steps and tracking.
The app's 14px density belongs inside the app.

## Layout

- **Container:** `max-w-7xl` (80rem), centred, with gutters of 16px, 24px
  from 640px, and 32px from 1024px.
- **Reading column:** page content sits in a centred `max-w-2xl` (42rem)
  column, so line length stays readable at every width.
- **Sections:** 96px top and bottom padding (`py-24`). The hero gets 128px
  from 640px (`py-32`). Sections on the home page are separated by a Rule
  Slate top border.
- **Rhythm:** 24px from a page title to its lead, 64px from the intro to
  the content, 48px between panels, 16px between a heading and its copy
  inside a panel, and 8px between a grid heading and its copy.
- **Grids:** the home page highlights go from 1 column to 2 (640px) to 3
  (1024px), with 48px gaps.
- **Navigation:** a 64px sticky bar. Below 768px the links collapse into a
  toggle menu.
- **Breakpoints:** Tailwind defaults (640, 768, 1024, 1280, 1536).

## Elevation & Depth

The site is flat. Depth comes from two tones (Night Slate for the page,
Panel Slate for panels) and from Rule Slate borders. The sticky navbar uses
Night Slate at 80% opacity with a small backdrop blur, so content scrolling
underneath stays faintly visible.

### Shadow Vocabulary
- **Button Lift** (`shadow-sm`: `0 1px 3px 0 rgb(0 0 0 / 0.1), 0 1px 2px -1px rgb(0 0 0 / 0.1)`):
  the primary button only.

### Named Rules
**The Bordered, Not Lifted Rule.** Panels, tables, and the footer separate
with a 1px Rule Slate border and a tone step. Never with a shadow, glow, or
gradient.

## Shapes

- **Nav** (0.375rem): nav links and the mobile menu button.
- **Control** (0.5rem): the primary button and code blocks.
- **Panel** (0.75rem): bordered content panels.
- **Borders:** 1px, Rule Slate for structure, Divider Slate under table
  headers. Corners get rounder as elements get larger, never the other way
  round.

## Components

### Buttons
One confident button per page. **Primary** is Cover Indigo with white
semibold 14px text, 12px by 20px padding, the control radius, and Button
Lift. It hovers to Cover Indigo Bright and shows a 2px Cover Indigo outline,
offset 2px, on keyboard focus. The secondary action next to it is never a
second button. It is a **CTA link**: semibold 14px Lead Slate text with a
trailing arrow (→, hidden from screen readers) that hovers to white.

### Links
**Inline links** are Link Indigo and hover to Link Indigo Hover. Links in
running copy are underlined, and links that stand alone in a list may drop
the underline. External links open in a new tab with
`rel="noopener noreferrer"`.

### Navigation
A sticky 64px bar holds the white bold wordmark on the left, then the page
links, with a GitHub link (icon and label) on the right. Nav links are 14px
medium Copy Slate with the nav radius and 8px by 12px padding. They hover to
a half-strength Rule Slate fill with white text. The current page gets a
solid Rule Slate fill and white text. Below 768px a menu button (Copy Slate,
with a Cover Indigo Bright focus ring) toggles a stacked menu at 16px, and
`aria-expanded` tracks its state.

### Panels (Signature)
The download page's install steps are the site's signature unit: a Panel
Slate box with a Rule Slate border, the panel radius, and 32px padding. Each
holds a Title heading, a Body paragraph, then a code block or table, and an
optional Small footnote.

### Code Blocks
`pre` blocks inset back to Night Slate inside a panel, with the control
radius, 16px padding, 14px monospace Lead Slate text, and horizontal scroll
for long lines. Commands are real and copy-paste ready.

### Tables
The configuration table uses 14px Lead Slate text. The header is medium
Copy Slate over a Divider Slate rule, and rows are split by Rule Slate
dividers. The first column holds variable names in monospace Link Indigo.
The table scrolls horizontally inside its panel on narrow screens.

### Footer
Night Slate with a Rule Slate top border. It holds the wordmark and tagline,
a link row that repeats the main nav plus GitHub, then a divided legal block
with the Fan Content Policy notice and the MIT licence line.

## Do's and Don'ts

### Do:
- **Do** use the `brand` and `surface` scales from `src/styles/global.css`
  for every colour, and keep them on the app's slate and indigo.
- **Do** give each page one primary button (Cover Indigo) and make any
  secondary action a CTA link with an arrow.
- **Do** keep page content in the 42rem reading column, inside the 80rem
  container.
- **Do** separate surfaces with a 1px Rule Slate border and a tone step.
- **Do** show real commands, real configuration, and real defaults. The
  install path is the strongest pitch.
- **Do** keep the Fan Content Policy notice in the footer of every page.

### Don't:
- **Don't** use generic SaaS template styling: gradient heroes, glassy or
  frosted cards, stock icon grids, or "free trial" language.
- **Don't** use fantasy or parchment Magic styling: ornate frames, parchment
  textures, or faux-medieval type.
- **Don't** add neon glows, gaming-style RGB gradients, or aggressive
  motion. Motion stays at colour transitions of about 150ms.
- **Don't** use anything that could be mistaken for official Wizards of the
  Coast branding: their logos, mana-symbol artwork as decoration, or card
  frames.
- **Don't** add shadows to panels, tables, or sections. Button Lift on the
  primary button is the only shadow.
- **Don't** set readable text dimmer than Copy Slate (#94a3b8) on Night
  Slate or Panel Slate.
- **Don't** shrink body copy to the app's 14px. The cover gets room to
  breathe.
