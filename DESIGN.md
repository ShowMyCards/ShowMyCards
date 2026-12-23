---
name: ShowMyCards
description: Self-hosted Magic: The Gathering collection manager that knows where every physical card lives.
colors:
  ink-shelf: "oklch(21.15% 0.012 254.09)"
  slate-drawer: "oklch(23.26% 0.014 253.1)"
  slate-page: "oklch(25.33% 0.016 252.42)"
  paper-white: "oklch(97.807% 0.029 256.847)"
  index-violet: "oklch(58% 0.233 277.117)"
  index-violet-ink: "oklch(96% 0.018 272.314)"
  sleeve-pink: "oklch(65% 0.241 354.308)"
  sleeve-pink-ink: "oklch(94% 0.028 342.258)"
  tab-teal: "oklch(77% 0.152 181.912)"
  tab-teal-ink: "oklch(38% 0.063 188.416)"
  void-neutral: "oklch(14% 0.005 285.823)"
  void-neutral-ink: "oklch(92% 0.004 286.32)"
  status-info: "oklch(74% 0.16 232.661)"
  status-success: "oklch(76% 0.177 163.223)"
  status-warning: "oklch(82% 0.189 84.429)"
  status-error: "oklch(71% 0.194 13.428)"
  rarity-uncommon: "#707883"
  rarity-rare: "#a58e4a"
  rarity-mythic: "#bf4427"
typography:
  headline:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.875rem"
    fontWeight: 700
    lineHeight: 1.2
  title:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: 1.55
  stat:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.5rem"
    fontWeight: 700
    lineHeight: 1.33
  body:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.43
  label:
    fontFamily: "Inter, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 500
    lineHeight: 1.33
  code:
    fontFamily: "ui-monospace, SFMono-Regular, Menlo, monospace"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.43
rounded:
  field: "0.25rem"
  selector: "0.5rem"
  box: "0.5rem"
  card-art: "4.75% / 3.5%"
spacing:
  hair: "4px"
  tight: "8px"
  snug: "12px"
  page: "16px"
  section: "24px"
components:
  button-primary:
    backgroundColor: "{colors.index-violet}"
    textColor: "{colors.index-violet-ink}"
    rounded: "{rounded.field}"
    height: "2.5rem"
    padding: "0 1rem"
  button-primary-sm:
    backgroundColor: "{colors.index-violet}"
    textColor: "{colors.index-violet-ink}"
    rounded: "{rounded.field}"
    height: "2rem"
    padding: "0 0.75rem"
  button-ghost:
    textColor: "{colors.paper-white}"
    rounded: "{rounded.field}"
    height: "2rem"
    padding: "0 0.75rem"
  input:
    backgroundColor: "{colors.slate-page}"
    textColor: "{colors.paper-white}"
    rounded: "{rounded.field}"
    height: "2.5rem"
    padding: "0 0.75rem"
  badge:
    textColor: "{colors.paper-white}"
    typography: "{typography.label}"
    rounded: "{rounded.selector}"
    height: "1.25rem"
    padding: "0 0.5rem"
  badge-primary:
    backgroundColor: "{colors.index-violet}"
    textColor: "{colors.index-violet-ink}"
    rounded: "{rounded.selector}"
  card-tile:
    backgroundColor: "{colors.slate-drawer}"
    textColor: "{colors.paper-white}"
    rounded: "{rounded.box}"
    padding: "8px"
  nav-sidebar:
    backgroundColor: "{colors.slate-drawer}"
    textColor: "{colors.paper-white}"
    width: "16rem"
  navbar:
    backgroundColor: "{colors.ink-shelf}"
    textColor: "{colors.paper-white}"
  modal:
    backgroundColor: "{colors.slate-page}"
    textColor: "{colors.paper-white}"
    rounded: "{rounded.box}"
    padding: "24px"
---

# Design System: ShowMyCards

<!-- Scope: the SvelteKit app in /frontend. The marketing site in /website has its own design system in website/DESIGN.md. -->

## Overview

**Creative North Star: "The Binder Index"**

ShowMyCards is the index card at the front of a well-kept binder. Everything
is labelled and easy to find, and it is dense enough to scan a whole page of
inventory at a glance. The chrome is a quiet slate catalogue. Colour comes
from the cards themselves (art, mana symbols, set and rarity marks) and from a
small set of status signals. The interface should feel like a reference tool
the collector trusts, never a showcase competing with the cards.

The app is built on DaisyUI 5 components and Tailwind 4 utilities, with
almost no custom CSS. That is deliberate. Semantic DaisyUI roles carry every
colour decision, so the system stays consistent and accessible. Custom CSS is
reserved for things only a card collection needs: card-shaped image corners,
the foil shimmer, rarity-coloured set icons, and hover previews of cards.

**Theming is in transition.** Today users can pick any of DaisyUI's 35
built-in themes, with `dark` as the default. The intent is to replace that
choice with a single owned ShowMyCards theme. Until then, the `dark` theme's
values in the frontmatter are the reference tokens, and every surface must
keep working through DaisyUI's semantic roles.

**Key Characteristics:**
- Neutral slate chrome, with card art and status as the only strong colour.
- Dense and scannable. Small type (14px body, 12px labels) and tight gaps
  (4–8px) inside components.
- Depth comes from tonal layers, not shadows.
- Built from DaisyUI primitives, with custom CSS only for card-specific
  behaviour.
- Keyboard-first, with `kbd` hints and a global shortcuts overlay.

## Colors

A cool slate catalogue with one violet index colour. Everything else that
carries colour is a status signal or the card itself.

### Primary
- **Index Violet** (oklch(58% 0.233 277.117), the DaisyUI `primary`): the one
  action colour. Primary buttons, quantity badges on result tiles, and the
  hover colour on card titles. Text on it is **Index Violet Ink**
  (oklch(96% 0.018 272.314)).

### Secondary
- **Sleeve Pink** (oklch(65% 0.241 354.308), the DaisyUI `secondary`):
  available through the `Lozenge` component but rarely used. Don't give it a
  new job without a reason.

### Tertiary
- **Tab Teal** (oklch(77% 0.152 181.912), the DaisyUI `accent`): selection
  controls such as the bulk-select checkboxes on card tiles.

### Neutral
- **Slate Page** (oklch(25.33% 0.016 252.42), `base-100`): the page
  background, modals, inputs, and small buttons inside a tile.
- **Slate Drawer** (oklch(23.26% 0.014 253.1), `base-200`): the sidebar, card
  tiles, and grouped panels. One step recessed from the page.
- **Ink Shelf** (oklch(21.15% 0.012 254.09), `base-300`): the top navbar,
  borders, and image placeholders. The deepest structural tone.
- **Paper White** (oklch(97.807% 0.029 256.847), `base-content`): all text.
  Lower the emphasis with opacity (`/70` for descriptions, `/60` for
  secondary metadata, `/40` for the version stamp) rather than with new
  greys.
- **Void Neutral** (oklch(14% 0.005 285.823), `neutral`): neutral buttons
  only.

### Status
- **Info, Success, Warning, Error** (DaisyUI `info`, `success`, `warning`,
  `error`): alerts, banners, toast notifications, and status badges. Success
  also marks cards that are free to use (`badge-success`) as opposed to
  committed elsewhere (`badge-ghost`).

### Card Identity
- **Rarity Uncommon** (#707883), **Rarity Rare** (#a58e4a), and **Rarity
  Mythic** (#bf4427): set-icon tints taken from Keyrune. Common uses
  `base-content` so it adapts to the theme. Foil uses the rainbow
  `#foil-gradient`.

### Named Rules
**The Roles Only Rule.** UI colour always comes from a DaisyUI semantic role
(`base-*`, `primary`, `success`…), never from a raw hex value or a Tailwind
palette class like `bg-indigo-600`. Rarity tints and the foil gradient are
the only fixed colours, because they belong to the cards, not the theme.

**The Cards Bring the Colour Rule.** Chrome stays slate. If a screen feels
dull, the answer is a bigger card image or a set icon, not a coloured
background.

## Typography

**UI Font:** Inter (falling back to `ui-sans-serif, system-ui, sans-serif`).
It is neutral, highly legible at small sizes, and has tabular figures for
counts and prices. *Known gap:* `app.html` loads Inter from rsms.me but no
`font-family` applies it, so the app currently renders in the system stack.
Wiring it up is outstanding work.

**Code Font:** the system monospace stack (`font-mono`). Use it for sorting
rule expressions, search syntax, and set codes.

**Symbol Fonts:** the Mana font (self-hosted in `static/fonts/mana`, SIL OFL)
renders mana costs. Keyrune (from jsDelivr) and the Scryfall set SVGs render
set icons. Treat these as glyphs, not text styles.

### Hierarchy
- **Headline** (700, 1.875rem, 1.2): the page title in `PageHeader`. One per
  page.
- **Stat** (700, 1.5rem): numbers in dashboard stats and the large counts on
  tiles.
- **Title** (600, 1.125rem): card names on tiles, modal titles, and section
  headings.
- **Body** (400, 0.875rem, 1.43): the default for tables, descriptions, and
  form help. Page descriptions sit at 70% opacity.
- **Label** (500, 0.75rem): badges, metadata, `kbd` hints, and the version
  stamp. Set codes in badges are uppercase.

### Named Rules
**The Small Print Is the Product Rule.** Body text is 14px, not 16px. This
tool is for scanning inventories, so keep the density. Build hierarchy from
weight and opacity, not from bigger sizes.

## Layout

- **Shell:** a DaisyUI drawer. Below `lg` (1024px) the sidebar is an overlay.
  At `lg` and above it is always open, collapsing to a 56px icon rail
  (`w-14`, with tooltips) or expanding to 256px (`w-64`). The navbar spans
  the content column.
- **Content:** a 16px page gutter (`p-4`). Wide pages cap at `max-w-7xl`
  (80rem). Forms and modals use `max-w-md` or `max-w-2xl`.
- **Grids:** card grids step up from 1 column to 2 (`sm`/`md`), 3 (`lg`), and
  4–5 (`xl`). Stats stack vertically below `lg` and sit horizontally above
  it.
- **Rhythm:** 4px and 8px gaps inside components (`gap-1`, `gap-2`), 12–16px
  between related groups (`gap-3`, `gap-4`), and 24px under page headers
  (`mb-6`).
- **Breakpoints:** Tailwind defaults (640, 768, 1024, 1280, 1536). Card hover
  previews are hidden below 768px.

## Elevation & Depth

Depth is tonal. The page (`base-100`) sits above recessed panels such as
tiles and the sidebar (`base-200`), and above the deepest structure such as
the navbar and borders (`base-300`). DaisyUI `--depth: 1` adds its subtle
built-in bevel to fields and buttons.

### Shadow Vocabulary
- **Float** (`shadow-lg`: `0 10px 15px -3px rgb(0 0 0 / 0.1), 0 4px 6px -4px rgb(0 0 0 / 0.1)`):
  toast notifications.
- **Overlay** (`shadow-xl`: `0 20px 25px -5px rgb(0 0 0 / 0.1), 0 8px 10px -6px rgb(0 0 0 / 0.1)`):
  modals and the keyboard shortcuts overlay.
- **Card Lift** (`filter: drop-shadow(0 10px 15px rgba(0,0,0,0.3))`): the
  floating card-image preview.

### Named Rules
**The Only Floaters Cast Shadows Rule.** Shadows belong to things that float
above the page: modals, toasts, popovers, and card previews. Things resting
on the page, such as tiles, stats, and tables, separate by tone and borders
(`border-base-300`). *Drift to migrate:* result tiles currently use
`shadow-lg` with `shadow-xl` on hover, and `StatsCard` uses `shadow`. Change
them to tonal treatments when those components are next touched.

## Shapes

- **Field** (0.25rem): buttons, inputs, and selects. Crisp, nearly square.
- **Selector and Box** (0.5rem): badges, checkboxes, tiles, panels, modals,
  and alerts (`rounded-box`).
- **Card Art** (4.75% / 3.5%): every card image and placeholder is clipped
  to the real Magic card's corner radius at any size, with a 5:7 aspect
  ratio. Never use a generic `rounded-*` on card art.
- **Full-bleed:** banners at the top of the app are `rounded-none` so they
  read as part of the frame.

## Components

### Buttons
Compact, rectangular, and quiet. DaisyUI `btn` uses the field radius,
semibold 14px text, and is 40px tall (32px for `btn-sm`, the most common
size in the app). **Primary** (`btn-primary`) is reserved for the main
action on a page or in a modal. **Ghost** (`btn-ghost`) is for toolbar,
dismiss, and navbar actions. **Outline** is for secondary actions next to a
primary. **Square/Circle** is for icon-only buttons, always with an
`aria-label`. Hover and active states come from DaisyUI. Focus uses the
native focus-visible outline.

### Inputs and Selects
DaisyUI `input` and `select` sit on `base-100`, with field radius and 40px
height (`-sm` in dense toolbars). Wrap them in `FormField` for the label and
help text. Use `-bordered` only where a field sits on a `base-200` panel.

### Badges and Lozenges
Small pills (the selector radius, 12px label text). `Lozenge` wraps DaisyUI
`badge` with a size (`xsmall`–`xlarge`), a role colour, and a style
(`outline`, `dash`, `ghost`, or `soft`). Uppercase outline badges carry set
codes. A large primary badge carries the quantity owned. `PriceLozenge` and
`TreatmentBadge` are specialised versions.

### Card Tiles (Signature)
The core unit of the app. A `base-200` tile with 8px padding holds the card
image (card-art radius, 5:7), followed by a body with the title, set and
treatment badges, availability per deck, and per-finish quantity steppers
with `kbd` shortcut hints. Hover reveals an overlay button in the top-right
(`base-100/85` with a backdrop blur). It is always visible on coarse
pointers and on focus. A bulk-select checkbox in the accent colour sits
top-left.

### Card Image and Preview (Signature)
`CardImage` clips Scryfall art to the card-art radius. Foil printings get a
rainbow overlay (`mix-blend-mode: color-dodge`) that shimmers over 3s.
`CardPreview` shows a 200px card on hover, offset 12px to the side, fading
and scaling in over 150ms. It is disabled below 768px.

### Set Icons (Signature)
`SetIcon` inlines Scryfall set SVGs at 2em, rebinds every fill and stroke to
`currentColor`, and tints by rarity, or with the foil gradient. Common
follows `base-content`, so it works in every theme.

### Navigation
A DaisyUI `menu` in the `base-200` sidebar, with a 16px Lucide icon and a
label per item. In rail mode the labels become right-side tooltips. The
version stamp sits at the bottom at 40% opacity. The navbar is a `base-300`
bar with a ghost square button that toggles the drawer.

### Feedback
- **Toasts:** DaisyUI `alert`s stacked top-right (`max-w-md`), with the Float
  shadow and a ghost circle button to dismiss.
- **Banners:** soft, full-bleed alerts at the top of the app, with ghost
  actions.
- **Empty State:** centred, 48px vertical padding, a 70%-opacity message,
  and an optional action.
- **Audio:** match, success, and error sounds go with these visual states.
  They are never the only signal.

### Modals
`Modal` wraps DaisyUI `modal-box` (`base-100`, box radius) with a bold 18px
title, a scrollable body up to two-thirds of the viewport, right-aligned
`modal-action` buttons, and a backdrop button that closes it.

## Do's and Don'ts

### Do:
- **Do** use DaisyUI semantic roles (`bg-base-200`, `text-primary`,
  `badge-success`) for every UI colour, so the app survives every theme
  until the owned theme lands.
- **Do** layer surfaces tonally: `base-100` for the page, `base-200` for
  panels and tiles, `base-300` for the navbar and borders.
- **Do** lower text emphasis with opacity on `base-content` (`/70`, `/60`,
  `/40`).
- **Do** clip every card image to the card-art radius (4.75% / 3.5%) at a
  5:7 aspect ratio.
- **Do** show a `kbd` hint next to actions that have a keyboard shortcut,
  and register them so they appear in the shortcuts overlay.
- **Do** keep hover-revealed controls visible on focus and on coarse
  pointers.
- **Do** reach for an existing component (`PageHeader`, `Lozenge`, `Modal`,
  `EmptyState`, `FormField`, `StatsCard`) before writing new markup.

### Don't:
- **Don't** use raw hex values or Tailwind palette colours (`bg-indigo-600`,
  `text-slate-400`) for UI chrome. Rarity tints and the foil gradient are
  the only exceptions.
- **Don't** add new shadows to things that rest on the page. Shadows are for
  modals, toasts, popovers, and card previews.
- **Don't** raise body text above 14px or pad tiles generously. Density is
  the point.
- **Don't** colour backgrounds to add interest. The cards bring the colour.
- **Don't** alter, crop, or recolour card art beyond the card-art corner
  clip and the foil overlay, in line with Scryfall's image guidelines.
- **Don't** ship looping or entrance motion without a `prefers-reduced-motion`
  fallback. The foil shimmer and preview fade currently lack one.
- **Don't** rely on sound alone to report a result.
