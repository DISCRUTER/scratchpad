# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

- **Public readers (primary):** Anyone on the public web looking for a fast, lightweight pastebin to read shared text snippets without creating an account.
- **Snippet publishers:** Visitors who sign up and log in to publish temporary text snippets with a chosen lifespan.

## Product Purpose

ScratchPad lets people publish and share self-destructing text snippets on the web with minimal friction. It exists to provide a fast, dependable, low-overhead pastebin where snippets automatically expire after 1 day, 1 week, or 1 year. Success means readers can open and scan snippets immediately, and logged-in authors can publish a snippet reliably without clutter or unnecessary steps.

## Positioning

A fast, zero-bloat, server-rendered pastebin: anyone can read the active feed and individual snippets immediately, publishing is gated behind lightweight account authentication, and every snippet carries a clear expiration window (1 day, 1 week, or 1 year) backed by standard-library Go simplicity rather than heavy client-side tooling.

## Operating Context

- Accessed in desktop and mobile web browsers over HTTPS (TLS 1.3).
- Core user workflows:
  - Browse the 10 most recent non-expired snippets on `/` (`Home`).
  - Read an individual snippet and its creation/expiration metadata at `/pads/view/{id}`.
  - Sign up (`/user/signup`), log in (`/user/login`), and log out (`/user/logout`).
  - Create and publish a snippet with title, content, and expiry (`1`, `7`, or `365` days) at `/pads/create` (authentication required; redirects unauthenticated visitors to `/user/login`).
- Flash messages confirm key actions (signup, snippet creation, logout); validation failures re-render the form with HTTP `422` and field/non-field error messages.
- Self-hosted / containerized stack supported via Podman/Docker Compose (`db`, `migrate`, `scratchpad`, `prometheus`, `grafana`, `pgadmin`), with Prometheus metrics on a separate listener (`:8081/metrics`).

## Capabilities and Constraints

- **Confirmed capabilities:**
  - Public listing of the 10 latest active (unexpired) snippets; public individual snippet viewing by numeric ID.
  - Account registration (name, unique email, password >= 8 chars, bcrypt cost 12), session-based login/logout stored in PostgreSQL (`scs/v2`), and CSRF protection (`nosurf`) on all POST forms.
  - Snippet creation with title (required, <= 100 chars), content (required), and expiry (`1`, `7`, or `365` days, defaulting to `365`).
- **Technical constraints:**
  - Server-rendered Go 1.26 (`net/http` ServeMux + `html/template` embedded from `ui/` via `embed.FS`) with PostgreSQL persistence (`lib/pq`).
  - Keep client-side JavaScript minimal and avoid introducing an SPA or heavy frontend framework.
  - Strict Content-Security-Policy (`default-src 'self'; style-src 'self' fonts.googleapis.com; font-src fonts.gstatic.com`) in `cmd/web/middleware.go` and `Secure` cookies requiring HTTPS.
  - Current routes (`/`, `/pads/view/{id}`, `/pads/create`, `/user/signup`, `/user/login`, `/user/logout`, `/ping`, `/static/`) must remain intact.
- **Current scope boundaries / open product decisions:**
  - Snippets are currently public once published; editing, deleting, private/unlisted snippets, and syntax highlighting are not implemented and remain undecided.

## Brand Commitments

- **Product name:** `ScratchPad`
- **Existing brand assets to preserve:** `ui/static/img/logo.svg`, `ui/static/img/logo.png`, and `ui/static/img/favicon.ico` (ripped pocket-notebook mark).
- **Route & architecture commitment:** Keep the `ScratchPad` identity and existing public/authenticated route structure.

## Evidence on Hand

- Templates and static assets in `ui/`: `ui/html/base.tmpl`, `ui/html/partials/nav.tmpl`, `ui/html/pages/{home,view,create,login,signup}.tmpl`, `ui/static/css/main.css`, `ui/static/js/main.js`, `ui/static/img/logo.svg`, `ui/static/img/logo.png`, and `ui/static/img/favicon.ico`.
- Documentation and configuration: `README.md`, `AGENTS.md`, `Makefile`, `docker-compose.yml`, `cmd/web/middleware.go`.
- **Absences:** No customer testimonials, user counts, usage benchmarks, pricing tiers, or third-party press exist in the repository; future work must not fabricate them.

## Product Principles

1. **Speed over bloat:** Keep pages server-rendered, lightweight, and immediate for both reading and publishing snippets.
2. **Clarity in lifecycle:** Make snippet timestamps and expiration windows unambiguous so readers and authors know how long content lives.
3. **Predictable, honest forms:** Preserve direct, accessible server-validated flows with clear error states and flash feedback.
4. **Standards-first craft:** Honor strict security headers, clean semantic markup, and standard-library Go simplicity.

## Accessibility & Inclusion

- Target **WCAG 2.1 AA** across desktop and mobile web viewports:
  - Full keyboard operability and visible focus order across navigation, tables, links, and forms.
  - Explicit `<label>` associations (`for`/`id`), programmatic error messaging, and clear non-color-only error states.
  - Compliant text/UI color contrast and responsive layout readability on narrow mobile screens as well as desktop browsers.
