# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

**Primary:** a Magic: The Gathering collector with a large paper collection,
sitting at a desk with stacks of physical cards. They enter cards, decide
where each copy goes (which binder, box, or deck), and put it there. Later
they come back to find out what they own and where it physically sits,
often while building a deck.

**Secondary:**

- People deciding whether to self-host ShowMyCards. They arrive at the
  marketing website (`/website`, showmy.cards) to judge what it does and
  how to install it.
- Open-source contributors and developers who build against the backend
  API, including alternative UIs or a possible future native mobile app.

## Product Purpose

ShowMyCards is a self-hosted collection manager for Magic: The Gathering.
It records every physical copy a collector owns and where that copy lives:
storage locations such as binders and boxes, decks, and unassigned
inventory. It also tells the collector where a new card should go. Card
data and imagery come from Scryfall.

Success: the collector trusts the app as the source of truth for their
physical collection. Entering a stack of cards is fast enough to keep up
with their hands, and "do I own this, and where is it?" has a correct
answer.

## Positioning

- **Physical location truth.** The app tracks which binder, box, or deck
  each physical copy is in, not just whether the collector owns the card.
- **Rules route cards.** A rule engine decides where a card belongs when
  it is evaluated. Scryfall-syntax rules are planned for 0.6.
- **Self-hosted, your data.** No account, cloud, or subscription. Data
  lives in SQLite on the user's own hardware, and a public JSON API means
  anyone can build their own UI.
- **Open source, shaped by its community.** Outside contributors drive
  real features, for example the 0.6 cards page and physical decks.

## Operating Context

- Runs locally or on a home server through Docker (one image: API on 3000,
  UI on 3001) or directly on the machine. The app has no authentication,
  by design.
- The main workflow is hands-on sorting: pick up a card, find it in the
  app, record it, see where it should go, and file it. Audio cues (match,
  success, error) confirm results without the collector looking at the
  screen. Sounds can be turned off in settings.
- Bulk import from card lists. Scryfall bulk data and search keep card
  data current, and long-running work shows up as background jobs.
- App areas: dashboard, search, card detail, inventory (all, recent,
  unassigned, per location), storage locations, decks, lists, sorting
  rules, import, jobs, settings.

## Capabilities and Constraints

- Monorepo. The Go (Fiber v3) API and SQLite backend serve JSON to the
  SvelteKit (Svelte 5) app. The Astro marketing site is deployed
  separately.
- The browser never calls the backend directly: all client requests go
  through SvelteKit server routes.
- The app has no authentication, no authorisation, and no inbound rate
  limiting. This is intentional. Outbound rate limiting toward Scryfall
  is a hard requirement.
- **Terminology:** *storage location* (binder or box), *inventory*
  (physical copies), *unassigned* (owned copies with no location),
  *deck*, *list* (master lists that track collections separately from
  inventory; planned to become decks of kind *wishlist* in 0.6),
  *rule* (a sorting rule), *job* (background work).
- **Planned for 0.6:** a cards page that replaces `/cards/[id]` with
  `/cards?card=`, lists becoming wishlist decks, physical decks that can
  have a storage location, and Scryfall-syntax sorting rules.

## Brand Commitments

- The product is called **ShowMyCards**, and its site is **showmy.cards**.
- Copy uses British/Australian spelling ("organise").
- **Scryfall attribution:** follow Scryfall's image and data guidelines.
  Never alter or crop card art misleadingly, and credit Scryfall as the
  data source.
- **Mana font** by Andrew Gioia renders mana symbols, licensed under SIL
  OFL 1.1 (its CSS is MIT). Keep the attribution.

## Evidence on Hand

- Real feature copy is in `README.md` and `website/src/pages/*.astro`
  (home, features, download, docs).
- Real assets: Mana font (`frontend/static/fonts/mana`), UI sounds
  (`frontend/static/sounds`), and the site favicon
  (`website/public/favicon.svg`).
- There are no testimonials, user counts, benchmarks, or press. Do not
  invent any.

## Product Principles

1. **The physical collection is the truth.** Every design decision serves
   knowing where real cards are. Never let the app's model drift from the
   cards on the desk without making that visible.
2. **Keep up with the user's hands.** Card entry and sorting must be fast
   and work from the keyboard, with feedback the user can hear or take in
   at a glance.
3. **The user owns everything.** Self-hosted, with no lock-in and an open
   API. Never assume a cloud service, an account, or a SaaS dependency.
4. **Scryfall is a partner, not a resource to drain.** Respect its rate
   limits, attribution, and guidelines.

## Accessibility & Inclusion

- Target **WCAG 2.2 AA**.
- Every action is reachable from the keyboard, and the core entry and
  sorting flow is keyboard-first.
- Audio cues always have a visual equivalent and can be turned off.
