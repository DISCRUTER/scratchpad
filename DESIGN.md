---
name: ScratchPad
description: Spiral-notebook torn pocket-pad and tactile paper-and-ink board for ephemeral text snippets with explicit self-destruct timers.
colors:
  canary: "#FFE14D"
  canary-hover: "#FFD41A"
  canary-muted: "#473D10"
  canary-fold: "#E3BE1E"
  peach-note: "#FFD6BA"
  peach-muted: "#5C2E14"
  peach-fold: "#EBBA98"
  signal-vermilion: "#C42B16"
  vermilion-ink: "#A62210"
  pine-confirm: "#1B6B3A"
  board-ground: "#F3EFE4"
  rail-surface: "#EAE4D4"
  ivory-sheet: "#FFFDF7"
  ivory-fold: "#E3DEC9"
  marker-ink: "#181714"
  ink-muted: "#4F4A3F"
  soft-ink-border: "rgba(24, 23, 20, 0.24)"
  paper-white: "#FFFFFF"
typography:
  display:
    fontFamily: "\"Bricolage Grotesque\", system-ui, -apple-system, sans-serif"
    fontSize: "clamp(1.9rem, 3.2vw, 2.55rem)"
    fontWeight: 800
    lineHeight: 1.1
    letterSpacing: "-0.03em"
  headline:
    fontFamily: "\"Bricolage Grotesque\", system-ui, -apple-system, sans-serif"
    fontSize: "clamp(1.45rem, 2.5vw, 1.9rem)"
    fontWeight: 800
    lineHeight: 1.2
    letterSpacing: "-0.025em"
  title:
    fontFamily: "\"Bricolage Grotesque\", system-ui, -apple-system, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 700
    lineHeight: 1.25
    letterSpacing: "-0.02em"
  body:
    fontFamily: "\"Work Sans\", system-ui, -apple-system, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.6
    letterSpacing: "0em"
  label:
    fontFamily: "\"Work Sans\", system-ui, -apple-system, sans-serif"
    fontSize: "0.95rem"
    fontWeight: 700
    lineHeight: 1.2
  mono:
    fontFamily: "\"JetBrains Mono\", ui-monospace, SFMono-Regular, Menlo, monospace"
    fontSize: "0.95rem"
    fontWeight: 400
    lineHeight: "26px"
rounded:
  sm: "4px"
  md: "6px"
  lg: "8px"
spacing:
  xs: "8px"
  sm: "12px"
  md: "16px"
  lg: "20px"
  xl: "24px"
  2xl: "36px"
components:
  button-primary:
    backgroundColor: "{colors.canary}"
    textColor: "{colors.marker-ink}"
    rounded: "{rounded.md}"
    padding: "10px 18px"
  button-primary-hover:
    backgroundColor: "{colors.canary-hover}"
    textColor: "{colors.marker-ink}"
  button-ink:
    backgroundColor: "{colors.marker-ink}"
    textColor: "{colors.ivory-sheet}"
    rounded: "{rounded.md}"
    padding: "10px 18px"
  button-ghost:
    backgroundColor: "{colors.ivory-sheet}"
    textColor: "{colors.marker-ink}"
    rounded: "{rounded.md}"
    padding: "10px 18px"
  button-ghost-hover:
    backgroundColor: "{colors.rail-surface}"
    textColor: "{colors.marker-ink}"
  note-card-canary:
    backgroundColor: "{colors.canary}"
    textColor: "{colors.marker-ink}"
    rounded: "{rounded.sm}"
    padding: "14px 20px 18px"
  note-card-ivory:
    backgroundColor: "{colors.ivory-sheet}"
    textColor: "{colors.marker-ink}"
    rounded: "{rounded.sm}"
    padding: "14px 20px 18px"
  note-card-peach:
    backgroundColor: "{colors.peach-note}"
    textColor: "{colors.marker-ink}"
    rounded: "{rounded.sm}"
    padding: "14px 20px 18px"
  sheet-container:
    backgroundColor: "{colors.ivory-sheet}"
    textColor: "{colors.marker-ink}"
    rounded: "{rounded.md}"
    padding: "24px"
  input-field:
    backgroundColor: "{colors.paper-white}"
    textColor: "{colors.marker-ink}"
    rounded: "{rounded.sm}"
    padding: "11px 14px"
  expiry-badge-soon:
    backgroundColor: "{colors.signal-vermilion}"
    textColor: "{colors.paper-white}"
    rounded: "{rounded.sm}"
    padding: "3px 9px"
  expiry-badge-week:
    backgroundColor: "{colors.marker-ink}"
    textColor: "{colors.canary}"
    rounded: "{rounded.sm}"
    padding: "3px 9px"
  nav-link:
    textColor: "{colors.marker-ink}"
    rounded: "{rounded.md}"
    padding: "7px 14px"
  nav-link-active:
    backgroundColor: "{colors.rail-surface}"
    textColor: "{colors.marker-ink}"
  nav-cta:
    backgroundColor: "{colors.canary}"
    textColor: "{colors.marker-ink}"
    rounded: "{rounded.md}"
    padding: "7px 14px"
  flash-banner:
    backgroundColor: "{colors.pine-confirm}"
    textColor: "{colors.paper-white}"
    rounded: "{rounded.md}"
    padding: "13px 18px"
---

# Design System: ScratchPad

## Overview

**Creative North Star: "The Tactile Paper & Ink Noteboard"**

ScratchPad treats every shared text snippet as a spiral-bound pocket-notepad sheet torn cleanly at the coil holes and pinned onto a warm drafting board, complete with an explicit self-destruct clock. Instead of a sterile dark-mode developer console or generic green-and-grey tutorial table, the interface pairs a dotted drafting-board ground with keyhole spiral-punch top tears, stacked under-sheets, ruled pocket-pad lines with a red notebook margin rule on reading sheets, dog-ear corner folds, heavy marker-ink borders, and dashed tear-off perforation dividers.

Every choice favors immediacy and physical clarity over client-side ornament. A streamlined single-row masthead links the torn-note brand mark back to the board alongside concise right-aligned account actions, while server-rendered pages open directly into scannable torn notes (`#ID` stamps, trimmed monospace previews, and tiered expiration badges) or stacked ivory reading and composing sheets topped with canary spiral-torn header bands.

**Key Characteristics:**
- Warm dotted drafting-board ground (`#F3EFE4`) paired with deep marker ink (`#181714`) and `2px` structural borders, showing directly through each torn spiral punch hole.
- Bold Canary (`#FFE14D`) reserved as the energetic signature for primary actions, torn sheet header bands, and sticky-note highlights.
- Spiral-notebook physicality: `24px`-tall keyhole-punch top-tear SVGs (`vector-effect: non-scaling-stroke`), offset stacked under-sheets (`::before`), `26px` horizontal ruled lines, a `1.5px` vermilion left margin rule on desktop reading sheets, subtle diagonal paper creases, and bottom-right dog-ear corner folds.
- Explicit lifecycle signaling through monospace `JetBrains Mono` countdown stamps, with Signal Vermilion (`#C42B16`) strictly isolated to imminent expiry, errors, and subtle notebook margin ruling.
- Lightweight server-rendered ergonomics with minimal progressive-enhancement JavaScript and full keyboard accessibility.

## Colors

Warm archival paper neutrals establish a calm drafting surface so high-saturation Canary actions and Vermilion expiration warnings register immediately without visual noise.

### Primary
- **Canary Sticky** (`#FFE14D`): Primary brand accent used for primary CTA buttons, the masthead `Sign up` CTA pill, selected expiry picker cards, torn sheet header bands, text selection highlights, the custom SVG logo pad, every first-of-three board note card, and the under-sheet beneath Ivory cards.
- **Canary Press** (`#FFD41A`): Hover state for primary buttons and the masthead CTA, deepening the yellow without losing black ink contrast.
- **Canary Muted Ink** (`#473D10`): Secondary metadata, `#ID` stamps, note previews, and sheet header subtitles placed on Canary surfaces to preserve WCAG 2.1 AA contrast.
- **Canary Fold** (`#E3BE1E`): Slightly darkened yellow flap fill for the bottom-right dog-ear fold on Canary note cards and the brand mark.

### Secondary
- **Peach Note** (`#FFD6BA`): Alternating sticky-note paper tint (every third card on the board) that introduces tactile variety across multi-note grids while keeping Canary primary.
- **Peach Muted Ink** (`#5C2E14`): Metadata, timestamps, and preview ink inside Peach note cards.
- **Peach Fold** (`#EBBA98`): Dog-ear corner flap shade paired with Peach note cards.

### Tertiary
- **Signal Vermilion** (`#C42B16`): Urgent semantic accent reserved for imminent self-destruct badges (`<= 25h` remaining), form-level alert banners, invalid input borders, the text caret, the urgency line on the brand mark, and (at `22%` alpha) the classic spiral-notebook vertical margin rule on desktop reading sheets.
- **Vermilion Ink** (`#A62210`): High-contrast inline field error copy and text-link hover states against warm ivory and drafting-board backgrounds.
- **Pine Confirm** (`#1B6B3A`): Success-only accent used for session flash banners and the temporary `"Copied!"` confirmation state on the copy button.

### Neutral
- **Drafting Board Ground** (`#F3EFE4`): Full-viewport canvas combined with a `22px × 22px` radial dot-grid pattern (`rgba(24, 23, 20, 0.11)`), visible behind cards and through every spiral-punch cutout.
- **Paper Rail** (`#EAE4D4`): Recessed warm neutral used for sheet footers, stacked under-sheets behind `.note-sheet` and `.form-sheet`, active navigation backgrounds, ghost/nav hover fills, and scrollbar tracks.
- **Ivory Sheet** (`#FFFDF7`): Crisp paper surface for the sticky masthead, footer, reading sheets, form sheets, empty-board callout, every second-of-three board note card, and the under-sheet behind Canary and Peach cards.
- **Ivory Fold** (`#E3DEC9`): Warm parchment flap fill for the bottom-right dog-ear fold on Ivory note cards.
- **Marker Ink** (`#181714`): Universal dark ink for primary copy, headings, `2px` borders (`--border-ink`), `3px` keyboard focus rings, dark utility buttons, and week-tier expiry badges.
- **Ink Muted** (`#4F4A3F`): Secondary prose, board intro text, field hints, footer captions, and metadata on neutral surfaces.
- **Soft Ink Border** (`rgba(24, 23, 20, 0.24)`): Dashed perforation dividers (`border-top` / `border-bottom`) and subtle hover outlines on navigation links.
- **Pure Paper White** (`#FFFFFF`): High-clarity interior fill for form inputs, textareas, and unselected expiry picker cards, as well as inverse text on Vermilion and Pine surfaces.

### Named Rules
**The Signal Reservation Rule.** Signal Vermilion (`#C42B16` / `#A62210`) is reserved exclusively for imminent expiration (`<= 25h`), validation failures, link hovers, text carets, and subtle `22%`-alpha margin ruling; never use solid Vermilion for primary CTAs or decorative fills.
**The Surface-Matched Ink Rule.** Muted metadata on tinted sticky notes must use the hue-matched dark ink (`#473D10` on Canary, `#5C2E14` on Peach, `#4F4A3F` on Ivory/Board) rather than translucent black, guaranteeing accessible contrast on every paper tone.

## Typography

**Display Font:** Bricolage Grotesque (with `system-ui, -apple-system, sans-serif`)
**Body Font:** Work Sans (with `system-ui, -apple-system, sans-serif`)
**Label/Mono Font:** JetBrains Mono (with `ui-monospace, SFMono-Regular, Menlo, monospace`)

**Character:** Expressive, heavy-weight `Bricolage Grotesque` headings give board titles and note headers physical poster weight, `Work Sans` keeps UI controls and prose crisp, and `JetBrains Mono` grounds every snippet body, `#ID`, and countdown stamp—locking to a `26px` baseline rhythm over ruled spiral-pad lines.

### Hierarchy
- **Display** (`800`, `clamp(1.9rem, 3.2vw, 2.55rem)`, `line-height: 1.1`, `letter-spacing: -0.03em`): Primary board `<h1>` headline paired with `text-wrap: balance`.
- **Headline** (`800`, `clamp(1.45rem, 2.5vw, 1.9rem)`, `line-height: 1.2`, `letter-spacing: -0.025em`): Individual snippet reading sheet titles; form sheet `<h1>` headings use a compact `1.65rem` (`line-height: 1.15`).
- **Title** (`700`, `1.25rem`, `line-height: 1.25`, `letter-spacing: -0.02em`): Sticky-note card titles with `overflow-wrap: anywhere` to prevent long tokens from breaking card geometry; masthead brand name steps slightly larger at `1.35rem` (`800`, `-0.03em`).
- **Body** (`400`, `1rem`, `line-height: 1.6`, `letter-spacing: 0em`): Default UI copy, form inputs, empty-state explanations, and board intro (`1.05rem`).
- **Label** (`700`, `0.95rem`, `line-height: 1.2`): Form field labels, button captions, and navigation items (`0.9375rem`, `600`/`700`).
- **Mono** (`400`–`700`, `0.75rem`–`0.95rem`, `line-height: 26px` on ruled sheets/textareas): Raw snippet content (`0.95rem` read, `0.9375rem` edit, `0.875rem` / `1.55` card preview), `#ID` stamps (`0.8125rem`), sheet footers (`0.8125rem`), character counters (`0.78rem`), and expiry badges (`0.75rem`).

### Named Rules
**The Tabular Clock Rule.** Every `#ID`, countdown badge, timestamp footer, and character counter must set `JetBrains Mono` with `font-variant-numeric: tabular-nums` so columns and clocks never jitter across values.
**The Ruled Baseline Rule.** Multi-line snippet readers (`.note-sheet__body`) and ruled editors (`.field__textarea--ruled`) enforce `line-height: 26px` to stay locked to the `26px` repeating notebook rule interval.

## Layout

The shell uses a full-height flex column (`min-height: 100vh`) with a sticky single-row top masthead (`z-index: 30`), a centered content canvas (`max-width: 1120px`, `padding: 36px 20px 64px`), and an auto-pushed bottom footer (`margin-top: auto`).

- **Board Grid:** Responsive CSS Grid (`grid-template-columns: repeat(auto-fill, minmax(290px, 1fr))`) with `44px` vertical and `24px` horizontal gaps (`padding: 32px 0 10px` to clear the `24px` spiral-torn top edges, `-26px` masking tape, and rotated under-sheets).
- **Reading & Compose Widths:** Single-snippet reading sheets (`.note-sheet`), form sheets (`.form-sheet`), flash banners (`.flash`), and back-link bars (`.sheet-nav`) constrain to `max-width: 72ch` centered (with `28px` top margin on torn sheets to clear the `24px` spiral SVG tear); `.note-sheet__body` indents `52px` on the left on desktop to clear the `34px`–`35.5px` notebook margin rule; login and signup sheets narrow to `480px` (`.form-sheet--narrow`); the empty-board panel narrows to `52ch`.
- **Expiry Picker Grid:** Three equal columns (`repeat(3, minmax(0, 1fr))`, `12px` gap) for `1 Day`, `1 Week`, and `1 Year` duration cards.
- **Mobile Breakpoint (`<= 640px`):** Outer horizontal padding tightens to `16px` (`10px 16px` header, `24px 16px 48px` on main), the streamlined account nav stays inline on the single header row, `.note-grid` collapses to `1fr` (`38px` gap), `.note-sheet::before` / `.form-sheet::before` tighten their offset (`4px -3px -4px 3px`), `.note-sheet__body` reverts to `16px` horizontal padding without the vertical margin rule, `.expiry-options` collapses to `1fr`, and `.form-actions .btn` expands to `width: 100%`.

## Elevation & Depth

Depth relies on physical paper stacking: crisp `2px solid #181714` ink borders, skewed `::before` under-sheet layers in complementary paper tones, and soft offset ambient ink shadows that lift tactile paper surfaces off the flat drafting-board dot grid.

### Shadow Vocabulary
- **Note Lift** (`box-shadow: 0 8px 18px -6px rgba(24, 23, 20, 0.16), 0 2px 4px rgba(24, 23, 20, 0.08)`): Resting elevation for sticky-note board cards and session flash banners.
- **Note Hover Lift** (`box-shadow: 0 14px 26px -8px rgba(24, 23, 20, 0.24), 0 4px 8px rgba(24, 23, 20, 0.1)`): Elevated shadow on card hover or keyboard `:focus-within`, paired with `translateY(-4px) rotate(0deg)` (`translateY(-2px)` on `<= 640px` viewports) over `180ms cubic-bezier(0.16, 1, 0.3, 1)`.
- **Sheet Elevation** (`box-shadow: 0 12px 28px -10px rgba(24, 23, 20, 0.18), 0 2px 6px rgba(24, 23, 20, 0.08)`): Grounded paper depth for reading sheets and form containers.
- **Primary Button Lift** (`box-shadow: 0 3px 8px rgba(24, 23, 20, 0.14)` rest; `0 6px 14px rgba(24, 23, 20, 0.18)` hover): Subtle tactile lift on primary Canary actions.
- **Brand Mark Drop** (`filter: drop-shadow(0 2px 3px rgba(24, 23, 20, 0.2))`): Light contour shadow following the irregular torn-note SVG logo silhouette.

### Named Rules
**The Ink-Anchored Lift Rule.** Shadows and stacked under-sheets never stand alone without a `2px solid #181714` outline; ink lines define form, while soft drop shadows signal lift.
**The Reduced-Motion Straighten Rule.** Under `@media (prefers-reduced-motion: reduce)`, all card tilts and hover/focus translations flatten to `transform: none` and `transition: none`.

## Shapes

Geometry balances crisp `2px` ink-bordered rectangles (`4px` cards/inputs/badges, `6px` sheets/buttons/nav links, `8px` empty-board box) with spiral-punched top tears and folded corners.

- **Spiral Keyhole Top Tear:** Board cards (`.note-card__tear`) and reading/form sheets (`.note-sheet__tear`) omit the CSS `border-top` and cap the perimeter with a `24px`-tall SVG path featuring keyhole spiral-coil punch cutouts (`--note-fill` body + `2px` `non-scaling-stroke` ink outline, `stroke-linejoin: round`) so the `#F3EFE4` drafting board shows through each torn ring hole.
- **Stacked Under-Sheets:** Both `.note-card::before` (`1.9deg` / `-1.7deg` counter-tilt) and `.note-sheet::before` / `.form-sheet::before` (`0.7deg` tilt) project a second `2px`-bordered sheet underneath (`z-index: -1`, `isolation: isolate`).
- **Ruled Paper, Margin Line & Crease Texture:** `.note-card` layers a faint diagonal corner crease gradient over `26px` horizontal notebook rules (`rgba(24, 23, 20, 0.075)`). On desktop, `.note-sheet__body` combines a `1.5px` vermilion left margin rule (`34px`–`35.5px`, `rgba(196, 43, 22, 0.22)`) with `26px` horizontal rules (`rgba(24, 23, 20, 0.08)`), dropping the vertical margin rule below `640px`; `.field__textarea--ruled` applies the same `26px` horizontal rules.
- **Dog-Ear Corner Fold:** Each `.note-card` finishes at bottom-right with a `22px × 22px` `.note-card__fold` SVG triangle (`--note-fold` flap + `1.5px` ink crease line), cleared by `24px` right padding on `.note-card__foot`.
- **Masking Tape Tab:** Each board note card anchors a centered `60px × 16px` translucent ivory strip (`.note-card__tape`, `top: -26px`, `2px` radius, `1.5px solid rgba(24, 23, 20, 0.28)`, `rgba(255, 253, 247, 0.86)`), alternating `-2.2deg` and `+2.1deg` (`2n`) tilts.
- **Perforation Dividers & Card Tilt:** Dashed horizontal rules (`2px dashed rgba(24, 23, 20, 0.24)` on board headers, sheet footers, and form action bars; `1.5px dashed` on card footers) evoke tear-off pads; cards tilt `-0.75deg` (`3n+1`), `0.6deg` (`3n+2`), and `-0.35deg` (`3n`), straightening to `0deg` on hover/focus and flattening to `none` on mobile (`<= 640px`).

## Components

Every interactive surface pairs a `2px` ink stroke with high-contrast keyboard focus outlines (`3px solid #181714`, `outline-offset: 3px`).

### Buttons
Tactile, ink-bordered controls that invite a deliberate press without heavy gloss.
- **Shape:** Gently rounded corners (`6px` radius) with `2px solid #181714` borders and `8px` icon-to-label gap (primary "Stick a Note" buttons pair with a torn-sheet-plus SVG icon).
- **Primary (`.btn--primary`):** Canary Sticky (`#FFE14D`) fill, Marker Ink (`#181714`) bold text, `10px 18px` padding, `min-height: 44px`, and subtle rest shadow.
- **Hover / Focus:** Transitions over `150ms ease` to Canary Press (`#FFD41A`), lifts `-1px` with deeper shadow on hover, depresses `1px` on `:active`, and shows a `3px solid #181714` offset focus ring.
- **Secondary Variants:** Ink action (`.btn--ink` — `#181714` fill, `#FFFDF7` text, switches to `#1B6B3A` Pine Confirm and `#FFFFFF` text for `2s` on `.is-copied`) and Ghost paper (`.btn--ghost` — `#FFFDF7` fill shifting to `#EAE4D4` on hover); compact `.btn--sm` tightens padding to `7px 13px`.

### Chips
Compact monospace countdown stamps showing remaining snippet lifespan at a glance.
- **Style:** `JetBrains Mono` (`0.75rem`, `700`, `tabular-nums`), `4px` radius, `1.5px solid #181714` border, `3px 9px` padding, and a `14px` clock icon.
- **State:** Urgent (`<= 25h`, `.expiry-badge--soon`) uses Signal Vermilion (`#C42B16`) with `#FFFFFF` text; Week (`<= 8d`, `.expiry-badge--week`) uses Marker Ink (`#181714`) with Canary (`#FFE14D`) text; Long (`> 8d`, `.expiry-badge--long`) uses translucent ivory (`rgba(255, 253, 247, 0.72)`) with Marker Ink (`#181714`).

### Cards / Containers
Spiral-torn, stacked pocket-pad sheets that separate board scanning from deep reading and composing.
- **Corner Style:** Flat top edge capped by a `24px` spiral-punch SVG tear (`border-top: 0`), with `4px` bottom corners on `.note-card` items and `6px` bottom corners on `.note-sheet` and `.form-sheet` (`.note-sheet__foot` nests `4px` bottom corners); `.empty-board` uses `8px` corners with a `2px dashed #181714` border.
- **Background:** Board cards cycle Canary (`#FFE14D`), Ivory (`#FFFDF7`), and Peach (`#FFD6BA`) over ruled notebook lines and counter-tilted under-sheets; reading and form sheets use Ivory (`#FFFDF7`) bodies topped by Canary (`#FFE14D`) spiral-torn headers and Paper Rail (`#EAE4D4`) under-sheets/footers.
- **Shadow Strategy:** Note Lift on board cards (shifting to Note Hover Lift on hover/focus); Sheet Elevation on reading and form containers.
- **Border & Layering:** `2px solid #181714` perimeter with `2px dashed` internal perforation separators; `.note-card__meta` carries `position: relative; z-index: 2` so expiry tooltips stay interactive above the full-card `.note-card__link::after` hit target.
- **Internal Padding:** `14px 20px 18px` on board cards; `24px` (`16px 24px 20px` head, `14px 24px` foot) on sheets, with `24px 24px 24px 52px` on `.note-sheet__body` on desktop (`16px` horizontal on all sheet sections at `<= 640px`).

### Inputs / Fields
Clean white stationery boxes that stand out crisply from warm Ivory form sheets.
- **Style:** `#FFFFFF` fill, `#181714` text, `2px solid #181714` stroke, `4px` radius, `11px 14px` padding; `.field__textarea` switches to `JetBrains Mono` (`0.9375rem`, `line-height: 26px`, `min-height: 240px`, vertical resize) and `.field__textarea--ruled` draws `26px` local-scrolling notebook rules.
- **Focus:** `3px solid #181714` outline with `2px` offset (`caret-color: #C42B16`).
- **Error / Disabled:** Invalid fields (`[aria-invalid="true"]`) shift border to Signal Vermilion (`#C42B16`) paired with a bold `#A62210` `.field-error` (`role="alert"`) and form-level `#C42B16` `.form-alert` banner; non-color `aria-describedby` + text errors ensure WCAG AA clarity.
- **Expiry Radio Picker:** Custom visually hidden `<input type="radio">` controlling `.expiry-option__card` tiles (`#FFFFFF` rest, `#EAE4D4` hover, `#FFE14D` + `translateY(-1px)` checked, `3px` ink focus ring).

### Navigation
Sticky Ivory masthead (`border-bottom: 2px solid #181714`) pairing the board-home brand link with streamlined right-aligned account actions.
- **Brand Mark:** `38px × 38px` borderless torn-pad SVG `.brand__logo` (`/static/img/logo.svg`) with subtle drop shadow, paired with `1.35rem` `Bricolage Grotesque` `800` wordmark linking directly to `/`.
- **Account Nav (`.site-nav`):** Right-aligned (`justify-content: flex-end`, `aria-label="Account"`) holding `Login` and `Sign up` (`.nav-cta`) when logged out, or `Logout` (`.nav-logout`) when authenticated. `Work Sans` (`0.9375rem`, `600`), `7px 14px` padding, `6px` radius; hover shifts to `#EAE4D4` with soft ink border, active route (`[aria-current="page"]` / `.live`) locks `#EAE4D4` with a `2px solid #181714` border, and `.nav-cta` renders as a Canary pill with `2px solid #181714` border.
- **Mobile Treatment:** Remains single-row inline with `.brand` below `640px`, tightening outer padding to `10px 16px`.

### Flash Banner
High-contrast confirmation strip (`.flash`, `role="status"`) anchored above main content in Pine Confirm (`#1B6B3A`) with `#FFFFFF` text, `2px solid #181714` border, `6px` radius, `13px 18px` padding, check icon, and Note Lift shadow.

## Do's and Don'ts

### Do:
- **Do** keep `2px solid #181714` ink borders around every card, spiral-torn top edge, under-sheet, button, badge, and input so paper layers never dissolve into the `#F3EFE4` ground.
- **Do** pair Canary (`#FFE14D`) and Peach (`#FFD6BA`) note surfaces with their dedicated muted inks (`#473D10` and `#5C2E14`) and fold shades (`#E3BE1E` and `#EBBA98`) rather than generic grey or low-opacity text.
- **Do** format every snippet body, preview, `#ID`, timestamp, and countdown badge in `JetBrains Mono` with `font-variant-numeric: tabular-nums`, locking ruled bodies and textareas to `26px` line-height.
- **Do** preserve `1px`–`2px` dashed perforation dividers (`rgba(24, 23, 20, 0.24)`) for internal card/sheet footers and section headers while keeping outer perimeters solid ink.
- **Do** keep `vector-effect="non-scaling-stroke"` on responsive `24px` `.note-card__tear` and `.note-sheet__tear` SVGs and honor `prefers-reduced-motion: reduce` by removing card rotations and hover translations.

### Don't:
- **Don't** use solid Signal Vermilion (`#C42B16`) for primary CTAs, brand highlights, or decorative badges—reserve it strictly for `<= 25h` expiry urgency, validation errors, text carets, and subtle `22%`-alpha notebook margin rules.
- **Don't** apply `overflow: hidden` to `.note-sheet` or `.form-sheet` containers, as it clips the `24px` spiral-torn top SVG and `::before` stacked under-sheet.
- **Don't** replace warm paper tones (`#F3EFE4`, `#FFFDF7`, `#EAE4D4`) with cold pure-grey surfaces, rounded-pill (`9999px`) buttons, or heavy client-side JS frameworks.
- **Don't** omit explicit `<label>` associations, `aria-invalid`/`aria-describedby` error hooks, `z-index: 2` on card metadata over stretched links, or visible `3px solid #181714` `:focus-visible` outlines.
