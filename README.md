# PriceTrack

PriceTrack is a browser extension that allows you to track the prices of items on any website. Select an element on a page, and PriceTrack will periodically check for changes and notify you of any price drops.

## Features

- **Element Picker:** A user-friendly picker to select the exact price element on a product page.
- **Backend Price Checking:** A Go backend periodically scrapes the tracked items and checks for price changes.
- **Price Drop Notifications:** The extension provides notifications when a tracked item's price has dropped.
- **User Authentication:** Secure user authentication using Supabase.
- **Tracked Items Dashboard:** A popup dashboard to view and manage all your tracked items.

## Architecture

- **`frontend/`**: Chrome extension (TypeScript, esbuild): element picker, popup dashboard.
- **`backend/`**: one Go binary, `deals`, with subcommands:
  - `serve`: applies migrations (`backend/internal/db/migrations`), then serves the API
  - `worker`: re-checks prices every `WORKER_INTERVAL`
  - `migrate`, `healthcheck`
- **Postgres 17**, run by `compose.yaml` on an internal-only network.

See [`docs/PLAN.md`](docs/PLAN.md) for the roadmap and decisions.

## Local development

Prerequisites: Docker with Compose v2, Go 1.26, Node.js 22.

```bash
cp .env.example .env        # then fill in POSTGRES_PASSWORD (openssl rand -hex 24)
make up                     # build and start postgres + api + worker
curl http://127.0.0.1:8081/healthz
make test                   # Go tests (with a throwaway Postgres) + extension tests
make help                   # all targets
```

The image is multi-arch (amd64/arm64) and runs as a non-root user from a
distroless base. Live-site scraper tests are opt-in: `LIVE_TESTS=1 go test ./internal/scheduler/...`.

### Extension

```bash
cd frontend && npm install
npm run dev                 # watches; API defaults to http://localhost:8081
```

Load `frontend/dist` via `chrome://extensions` → Developer mode → Load unpacked.

## Usage

1.  Open the extension popup by clicking the PriceTrack icon in your browser toolbar.
2.  Sign up or sign in to your account.
3.  Navigate to a product page you want to track.
4.  Click the "Select Price" button in the extension popup.
5.  The page will enter "picker mode". Click on the element containing the price you want to track.
6.  The item will be added to your tracked items list.
7.  The backend will now periodically check for price changes and you will be notified of any drops.

## Building for Production

To create a production-ready build of the extension, run the following command in the `frontend` directory:

```bash
npm run build
```

Note you will need to set the `API_BASE_URL` environment variable to the URL of your backend server. This is required for production builds.

This will create an optimized build in the `dist` directory, which can then be packaged and distributed or uploaded to the Chrome Web Store.
