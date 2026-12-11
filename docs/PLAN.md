# Deal Finder — Plan

Family deal finder (≤10 users, one admin) built from the original PriceTrack
extension + Go backend. This file records decisions and the phase plan; update it
as decisions change.

## Decisions

| Topic | Decision |
|---|---|
| Auth | Self-hosted in the Go app (Supabase dropped). argon2id passwords, admin-issued single-use invite links, opaque session tokens stored hashed. Web: HttpOnly cookie + CSRF. Extension: revocable device token. Admin issues reset links (no email needed). |
| Data | Start fresh. Postgres 17 in compose, migrations in repo, applied on start. Prices in integer cents + currency. |
| Users | Up to 10. Single admin (owner). |
| Notifications | Self-hosted ntfy stack (deny-all, per-user read token for own topic). Email optional via SMTP. Weekly digest + instant alerts. |
| Flights | Out of scope for now. |
| Electronics | Low priority: generic watchlist covers it; optional category feeds later. |
| Groceries | Official APIs where they exist (e.g. Kroger); otherwise weekly-ad link or robots-permitted parsing. No coupon clipping / store-account logins. |
| Scraping | Structured data (JSON-LD/microdata/OG) first, then CSS selector, then XPath. Honest UA, robots.txt, per-host rate limits, SSRF-safe dialer, body/time caps. Headless browser optional, off by default, separately capped. |
| Hosting | Oracle Always Free A1 (account to be upgraded to PAYG to avoid capacity/idle reclaim issues); fallback: small ARM VPS (e.g. Hetzner CAX11). amd64 + arm64 images. |
| Edge | Shared Caddy stack (`/srv/edge`), each app its own compose stack on an external `edge` network. Only Caddy publishes ports. Replaces nginx/certbot. |
| Deploys | GitHub Actions → multi-arch images on GHCR → SSH as restricted `deploy` user (forced command). Secrets live in server `.env` files, never in git. |
| Backups | Nightly `pg_dump` → restic (encrypted) → off-provider object storage; scripted restore test. |

## Phases

0. **Foundations** — migrations in repo, Postgres in compose, single `deals` binary (`serve`/`worker`/`migrate`), non-root multi-arch images, Makefile, CI.
1. **Security + auth** — audit fixes (popup XSS, SSRF, CORS, open signup, server timeouts/limits, rate limiting), self-hosted auth + invites, extension signs in to our server; Firefox + Chrome builds.
2. **Watchlist core** — lists with sharing (owner/editor/viewer), price history, extraction pipeline, robots/rate limiting, scraper health states, alert rules (target, all-time low, big drop). Tests: parsing, alert logic, permission matrix.
3. **Notifications** — ntfy, email, weekly digest, admin health alerts.
4. **Hosting** — Caddy edge stack, server setup guide + scripts, deploy workflow, backups + restore test.
5. **Deal sources** — groceries (per chosen stores), optional electronics feeds.
6. **Paper Trail** — design note only: per-user read-only tokens (`deals:read`), `GET /api/v1/deals?since=`.

## Security audit findings (original code)

1. Stored XSS in popup (`productName`, `pageUrl`, `imageUrl`, ids via `innerHTML`).
2. SSRF: scraper fetches arbitrary user URLs incl. internal/metadata addresses.
3. Open sign-up (popup `signUp`, Supabase public signups).
4. CORS `*` for all methods.
5. Scraper uses stealth/anti-bot evasion, spoofed UA, ignores robots.txt.
6. Unbounded scraper concurrency; Playwright installs browsers at runtime; debug screenshots.
7. No server timeouts, no body limits, no rate limiting, internal errors echoed to clients.
8. Schema not reproducible from repo (`backend/migrations` gitignored; init SQL incomplete).
9. Containers run as root; unpinned base images.
10. nginx: permissive CSP, deprecated headers, no rate limiting.
11. Price parsing breaks on `1.299,00` / ranges; no history; any glitch triggers an alert.
12. Live third-party sites hit in the default test run.

No secrets were found in git history.

## Open items

- Domain name (to buy) and DNS provider.
- ZIP code and grocery store list.
- Email sender, backup target, Firefox distribution, Paper Trail connectivity — see recommendations in chat / below once confirmed.
