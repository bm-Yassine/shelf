# Shelf — a trading platform for collectors

Swap the things you collect. List what you can part with, browse what other people have, offer a straight item-for-item trade — and when both sides agree, you get each other's contact details and arrange the handover yourselves. No money, no shipping labels, no middleman.

Books, trading cards, vinyl, toys, retro electronics, comics, coins — whatever fills your shelf.

```
Go 1.23 + PostgreSQL  ·  Next.js 15 + TypeScript + Tailwind
```

## How it works

1. **Sign up** with a username, email and (optionally) a phone number. Your contact details stay private.
2. **List items** — either *on offer* (you have it, you'd trade it) or *wanted* (you're hunting for it).
3. **Browse** everything on the platform, filtered by text, type, collector, or offer/wanted. Save the ones you like with ♡. Or **ask** in plain words - "who has vinyl they'd trade?" - and get an answer plus the collectors worth talking to.
4. **Offer a swap**: pick one of your items to trade for theirs, add a message.
5. **They accept** → both of you see each other's email and phone, and take it from there.

## Running it locally

You need a Postgres to point at — locally that's one command:

```bash
createdb shelf
```

Backend:

```bash
cd backend
SEED=true DATABASE_URL="postgres://localhost:5432/shelf?sslmode=disable" go run .
```

Frontend:

```bash
cd frontend
npm install
npm run dev                 # http://localhost:3000
```

### Demo data

`SEED=true` fills an empty database with 6 collectors and 30 listings so the site isn't a blank page. All of it is openly marked as fake: accounts are named `demo_*` with `example.invalid` emails, every listing carries a `demo` tag (the UI turns it into a badge and a banner) and every description is stored with a `[DEMO LISTING — generated sample data, not a real item]` prefix. The seeder refuses to run once the database has any users, so it can never overwrite real accounts.

Demo accounts share the password `demo-password-123` — handy for trying a trade with yourself in two browsers.

The browser only ever calls `/api/...` on its own origin; Next forwards those to the Go server (`API_ORIGIN`, default `http://localhost:8080`). That keeps the session cookie first-party, so there's no CORS to configure and nothing for Safari's third-party-cookie blocking to break.

## The assistant

`/ask` takes a question in plain language and answers from the listings. It is a small agent loop with exactly one tool:

```
question -> Claude -> search_listings(query, category, shelf, condition, tag)
                   -> the same SQL the browse page uses
                   -> rows back to Claude -> two or three sentences
```

Claude can search up to three times (it usually needs one) and then has to answer. It never touches the database itself and has no tool that writes anything, so the worst a strange question can do is find nothing.

Underneath the answer the page shows what it searched for, the listings as normal cards, and **who to ask** - the collectors with the most matching things on their shelves, ranked by the same filter. That last part is the useful bit: on a barter site the person with nine jazz records is the one who can tell you whether a pressing is worth trading for.

**What it can see.** Only public listing data: title, description, category, condition, offer/wanted, tags, and the owner's username. Emails and phone numbers are not in the payload - contact details are released by an accepted trade and nothing else, and there is a test that fails if they ever appear in what we send. Listing text is written by users, so the prompt says to treat it as data; the real guarantee is that the model has no tool that can act on it.

**Without an API key** - the default - `/api/ask` falls back to searching for the most distinctive words in the question and says so on the page. The same thing happens if the API call fails or times out, so the page never breaks on a bad key.

Questions are capped at 300 characters and 10 per hour per account (per IP when logged out), since every one of them costs money. Roughly two cents a question on Opus; set `ANTHROPIC_MODEL=claude-haiku-4-5` if you'd rather it be a fifth of that.

```bash
cd backend
ANTHROPIC_API_KEY=sk-ant-... DATABASE_URL="postgres://localhost:5432/shelf?sslmode=disable" go run .
```

### Configuration

| Variable | Default | What it does |
|---|---|---|
| `PORT` | `8080` | API port |
| `DATABASE_URL` | `postgres://localhost:5432/shelf?sslmode=disable` | Postgres connection string |
| `SCHEMA_PATH` | `schema.sql` | Applied on startup (idempotent) |
| `SECURE_COOKIES` | `false` | Set `true` when serving over HTTPS |
| `SEED` | `false` | Insert demo collectors and items |
| `ALLOW_ORIGIN` | `http://localhost:3000` | Only matters if you call the API directly instead of through the proxy |
| `ANTHROPIC_API_KEY` | *(unset)* | Turns the assistant on. Without it `/api/ask` does a keyword search |
| `ANTHROPIC_MODEL` | `claude-opus-5` | Any model id, e.g. `claude-haiku-4-5` for a cheaper one |

Frontend: `API_ORIGIN` — where to forward `/api` (the deployed API URL in production).

## Tests

```bash
cd backend && go test ./...
```

The suite drives the real HTTP router and pins down the rules that matter: you can't act as another user, you can't see anyone's contact details before a trade is accepted, and an outsider can't see the trade at all.

The assistant is tested against a stub of the Messages API - it replies "search for this", then "here is the answer" - so the loop, the tool arguments, the rows fed back and the collector ranking are all covered without an API key and without spending anything.

## The API

| Method | Path | Notes |
|---|---|---|
| `POST` | `/api/register`, `/api/login`, `/api/logout` | session cookie |
| `GET` `PATCH` | `/api/me` | who am I / edit contacts + bio |
| `POST` | `/api/ask` | ask about the catalog in plain words |
| `GET` | `/api/items` | filters: `q`, `seller`, `category`, `shelf`, `condition`, `tag`, `mine`, `saved`, `others` |
| `GET` `POST` `PATCH` `DELETE` | `/api/items[/{id}]` | owner-only for writes |
| `PUT` `DELETE` | `/api/items/{id}/saved` | save / unsave |
| `GET` | `/api/saved`, `/api/categories`, `/api/sellers` | |
| `GET` | `/api/users/{name}` | public profile — never includes contacts |
| `GET` `POST` | `/api/trades` | list / propose |
| `GET` | `/api/trades/{id}` | participants only |
| `POST` | `/api/trades/{id}/{accept\|decline\|cancel}` | receiver accepts or declines, proposer cancels |

## Structure

```
backend/
  main.go, routes.go, server.go     config, routing, middleware (CORS, session, auth)
  handlers_auth.go                  register / login / logout / profile
  handlers_items.go                 catalog, listings, saved items
  handlers_trades.go                proposals and responses
  assistant.go                      the ask loop: one tool, Claude, the same SQL
  handlers_ask.go                   /api/ask, plus the keyword fallback
  ratelimit.go                      how often one person may ask
  db/                               all SQL lives here
  schema.sql                        tables + seed categories
  api_test.go                       end-to-end HTTP tests
  assistant_test.go                 the loop, against a stubbed Messages API
  seed.go                           demo data, clearly labelled as generated
frontend/
  src/app/                          pages: browse, ask, item, new, shelf, saved, trades, profile, auth
  src/components/                   Nav, Logo, ItemCard, ItemForm
  src/lib/api.ts                    typed API client
  src/lib/auth.tsx                  session context
  src/lib/demo.ts                   spots seeded listings so the UI can badge them
  scripts/logo.mjs                  the logo, drawn once
  scripts/make-icons.mjs            npm run icons -> favicon + app icons
```

## The logo

The mark — two collectibles on a shelf under a swap arc — is drawn once in `frontend/scripts/logo.mjs`. `npm run icons` re-renders `favicon.svg`, `icon-192.png`, `icon-512.png` and `apple-touch-icon.png` from it, and `src/components/Logo.tsx` carries the same shapes for the nav bar, so nothing drifts out of sync.

## Deploying

Three free pieces: **Neon** (Postgres), **Render** (the Go API), **Vercel** (the frontend).

**1. Database — Neon.** Create a project at [neon.tech](https://neon.tech) and copy the connection string (`postgres://…?sslmode=require`). The schema applies itself on first boot.

**2. API — Render.** New → Blueprint, point it at this repo; `render.yaml` describes the service. Set `DATABASE_URL` to the Neon string in the dashboard (it's deliberately not in the repo). To load the demo collectors, set `SEED=true` for one deploy, then set it back.

Render's free tier sleeps after 15 minutes idle, so the first request after a quiet spell takes ~50 s to wake. Fine for a portfolio, worth knowing before a demo.

**3. Frontend — Vercel.** Import the repo, set **Root Directory** to `frontend`, and add one environment variable:

```
API_ORIGIN = https://shelf-api.onrender.com     (your Render URL)
```

That's it — the frontend proxies `/api` to Render, the cookie stays first-party, and no CORS or third-party-cookie setting is involved.

Deploying elsewhere works the same way: any host that runs a container or a Go binary, plus any Postgres. `backend/Dockerfile` builds a ~20 MB static image.

## History

This started as a group project for Software Engineering at Politechnika Śląska, built by
**Paraross**, **SPHI**, **Robson**, **Aleksandra Śliwowska**, **WiktorChrobak**, **jakubszoska** and me — the original repo is [SPHEI/SE-project](https://github.com/SPHEI/SE-project). It had accounts, listings, a search and the beginnings of trading.

I picked it up after graduating and rebuilt it into something that could actually go online:

- **Real sessions.** The old version put the bcrypt hash in a cookie and logged you in by matching that hash in SQL — anyone holding a hash (they were committed to the repo) could sign in as that user. Now: random session tokens in the database, `HttpOnly` cookies, hashes never leave the server.
- **Authorization.** Every mutation used to take the acting user from a form field (`owner`, `userId`), so any request could act as anyone. Now the identity always comes from the session, and ownership is checked.
- **Contact exchange**, the point of the whole app, which didn't exist — users had no email or phone at all.
- **Filters** by text, type, collector, shelf and tag, instead of a name-prefix search.
- **Saved items**, a proper trade lifecycle (pending → accepted/declined/cancelled, competing offers auto-cancelled), and a redesigned frontend.
