# Shelf — a trading platform for collectors

Swap the things you collect. List what you can part with, browse what other people have, offer a straight item-for-item trade — and when both sides agree, you get each other's contact details and arrange the handover yourselves. No money, no shipping labels, no middleman.

Books, trading cards, vinyl, toys, retro electronics, comics, coins — whatever fills your shelf.

```
Go 1.23 + SQLite  ·  Next.js 15 + TypeScript + Tailwind
```

## How it works

1. **Sign up** with a username, email and (optionally) a phone number. Your contact details stay private.
2. **List items** — either *on offer* (you have it, you'd trade it) or *wanted* (you're hunting for it).
3. **Browse** everything on the platform, filtered by text, type, collector, or offer/wanted. Save the ones you like with ♡.
4. **Offer a swap**: pick one of your items to trade for theirs, add a message.
5. **They accept** → both of you see each other's email and phone, and take it from there.

## Running it locally

Two processes. Backend first:

```bash
cd backend
SEED=true go run .          # http://localhost:8080, creates exchange.db with demo data
```

Then the frontend:

```bash
cd frontend
npm install
npm run dev                 # http://localhost:3000
```

The seeded accounts (`mara`, `tomek`, `ines`, `kuba`) all use the password `password123` — handy for trying a trade with yourself in two browsers.

### Configuration

| Variable | Default | What it does |
|---|---|---|
| `PORT` | `8080` | API port |
| `DB_PATH` | `exchange.db` | SQLite file |
| `SCHEMA_PATH` | `schema.sql` | Applied on startup (safe to re-run) |
| `ALLOW_ORIGIN` | `http://localhost:3000` | CORS origin of the frontend |
| `SECURE_COOKIES` | `false` | Set `true` when serving over HTTPS |
| `SEED` | `false` | Insert demo collectors and items |

The frontend reads `NEXT_PUBLIC_API_URL` (defaults to `http://localhost:8080`).

## Tests

```bash
cd backend && go test ./...
```

The suite drives the real HTTP router and pins down the rules that matter: you can't act as another user, you can't see anyone's contact details before a trade is accepted, and an outsider can't see the trade at all.

## The API

| Method | Path | Notes |
|---|---|---|
| `POST` | `/api/register`, `/api/login`, `/api/logout` | session cookie |
| `GET` `PATCH` | `/api/me` | who am I / edit contacts + bio |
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
  db/                               all SQL lives here
  schema.sql                        tables + seed categories
  api_test.go                       end-to-end HTTP tests
frontend/
  src/app/                          pages: browse, item, new, shelf, saved, trades, profile, auth
  src/components/                   Nav, ItemCard, ItemForm
  src/lib/api.ts                    typed API client
  src/lib/auth.tsx                  session context
```

## Deploying

The backend is a single binary with a SQLite file next to it, so it fits anywhere you can mount a small volume (Fly.io, Render, a VPS):

```bash
cd backend && go build -o shelf .
ALLOW_ORIGIN=https://your-frontend SECURE_COOKIES=true DB_PATH=/data/exchange.db ./shelf
```

The frontend is a normal Next.js app — Vercel works out of the box; set `NEXT_PUBLIC_API_URL` to the deployed API. Because the session cookie is `SameSite=Lax`, put both behind the same site (e.g. `shelf.example.com` and `shelf.example.com/api` via a proxy) or switch to `SameSite=None; Secure` for a cross-site setup.

## History

This started as a group project for Software Engineering at Politechnika Śląska, built by
**Paraross**, **SPHI**, **Robson**, **Aleksandra Śliwowska**, **WiktorChrobak**, **jakubszoska** and me — the original repo is [SPHEI/SE-project](https://github.com/SPHEI/SE-project). It had accounts, listings, a search and the beginnings of trading.

I picked it up after graduating and rebuilt it into something that could actually go online:

- **Real sessions.** The old version put the bcrypt hash in a cookie and logged you in by matching that hash in SQL — anyone holding a hash (they were committed to the repo) could sign in as that user. Now: random session tokens in the database, `HttpOnly` cookies, hashes never leave the server.
- **Authorization.** Every mutation used to take the acting user from a form field (`owner`, `userId`), so any request could act as anyone. Now the identity always comes from the session, and ownership is checked.
- **Contact exchange**, the point of the whole app, which didn't exist — users had no email or phone at all.
- **Filters** by text, type, collector, shelf and tag, instead of a name-prefix search.
- **Saved items**, a proper trade lifecycle (pending → accepted/declined/cancelled, competing offers auto-cancelled), and a redesigned frontend.
