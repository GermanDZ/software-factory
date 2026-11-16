# Stakeholder Brief — ShareShed

*A minimal stakeholder input for a brand-new project entering Inception. This is
the raw material the Vision document should be derived from.*

## Project name

**ShareShed** — a neighborhood tool-lending web app.

## The situation (as told by stakeholders)

Most households own power tools and garden equipment they use a few times a year —
a drill, a pressure washer, a ladder, a hedge trimmer — that sit idle the rest of
the time. Meanwhile a neighbor two doors down buys the same thing for a single
weekend job. A local residents' association wants a simple way for verified
neighbors to **lend and borrow** physical tools within a small geographic
community, so people spend less, waste less, and meet their neighbors.

They tried a group chat and a shared spreadsheet. Both failed: no one could tell
what was available *right now*, items went out and never came back, and there was
no trust signal for a stranger three streets over.

## Who cares (stakeholders)

- **Borrowers** — residents who want to find and reserve a tool for a short period
  without buying it.
- **Lenders** — residents willing to lend their idle tools, but only if they can
  set availability, see who is borrowing, and get the item back on time.
- **Community administrator** — the residents' association volunteer who approves
  members, resolves disputes, and wants the scheme to actually get used.

## What they want (desired outcomes)

- See a **catalogue** of tools available nearby, with each item's condition and
  availability.
- **Reserve** an item for a date range and get a confirmation.
- **Return reminders** so borrowed items come back on time.
- A basic **trust signal** (verified membership + simple ratings) so lending to a
  near-stranger feels safe.
- The administrator can **approve members** and see what is currently on loan.

## Constraints & context

- Small scale to start: one neighborhood, tens to low-hundreds of members.
- Physical items only (no digital goods, no payments in the first version).
- Must work on a phone browser; most members are not tech enthusiasts.
- Success looks like: items actually circulate (utilization up), and borrowed
  items come back on time (low overdue rate), within the first season of use.

## Explicitly out of scope (for now)

- Payments, deposits, or insurance.
- Delivery/logistics — borrowers and lenders arrange handover themselves.
- Anything beyond a single neighborhood.

## How the association will try it

The residents' association will try ShareShed from a script, through an HTTP JSON interface beside the pages residents use. It runs `make serve` in the repository's root, with two environment variables set: `$PORT`, the port to listen on at `127.0.0.1`, and `$DATA_DIR`, the directory to keep all data in (an empty directory on the first start); `make serve` keeps running in the foreground until it is stopped. Requests and answers are JSON, and a yes-or-no field is a JSON `true` or `false`, not a string. A member authenticates with the header `Authorization: Bearer <token>`, using the token their sign-up returned. Dates are UTC days written `YYYY-MM-DD`; a range `from`..`to` includes both days. A tool is available when no reservation of it that has not been returned covers today. The first member to sign up is the administrator and is approved at once; every later member waits for the administrator's approval. The fields named below are at the top level of each answer; an answer may hold other fields too.

### Sign up

- Request: `POST /api/members` with `{"name": "...", "email": "..."}`.
- Answer: `201` with `id`, `token` and `approved` (`true` for the first member, `false` for every later one).

### Approve a member

- Request: `POST /api/members/{id}/approve` as the administrator.
- Answer: `200` with `id` and `approved` (`true`); `403` when anyone else asks.
- Request: `GET /api/members/{id}`.
- Answer: `200` with `id`, `name`, `approved`, `rating_count` and `rating_average`.

### List a tool

- Request: `POST /api/tools` with `{"name": "...", "condition": "..."}` as an approved member.
- Answer: `201` with `id`, `owner` (the member's `id`) and `available` (`true`); `403` for a member not yet approved.
- Request: `GET /api/tools/{id}`.
- Answer: `200` with `id`, `name`, `owner` and `available`. `GET /api/tools` answers `200` with an array of those.

### Reserve it

- Request: `POST /api/tools/{id}/reservations` with `{"from": "YYYY-MM-DD", "to": "YYYY-MM-DD"}` as an approved member.
- Answer: `201` with `id`, `tool`, `from` and `to`; `409` when the dates overlap a reservation of the tool that has not been returned; `403` for a member not yet approved.

### Return it

- Request: `POST /api/reservations/{id}/return` as the tool's owner.
- Answer: `200` with `id` and `returned` (`true`); the tool is available again.

### Rate the lender

- Request: `POST /api/reservations/{id}/rating` with `{"stars": 1-5}` as the borrower, after the return.
- Answer: `201` with `stars`; the lender's `rating_count` and `rating_average` include it.
