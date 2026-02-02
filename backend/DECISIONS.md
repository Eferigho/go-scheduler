# Technical Decisions

Notes on the choices we made and why. If something seems odd, it's probably documented here.

---

## What counts as a conflict?

We treat a conflict as any two appointments that overlap in time. The overlap check is the usual one: `(start_a < end_b) AND (end_a > start_b)`.

We assume a single shared calendar-no per-room or per-person scheduling. So any overlap is a conflict, regardless of who booked it.

When we detect one, we return gRPC `AlreadyExists` with a message like: "This time slot overlaps with an existing appointment."

---

## Handling concurrent bookings

We use PostgreSQL's serializable isolation with retries. When two people try to book the same slot at once, one succeeds and the other gets a serialization failure (PostgreSQL 40001). We retry up to 3 times with short backoff (50ms, 100ms, 150ms). If it still fails, we return `Aborted` with a clear message.

**Trade-offs:**
- **Upside:** Serializable isolation keeps things correct. No lost updates, no phantom reads.
- **Downside:** Under heavy load, some requests might retry a few times before succeeding or failing.

We considered READ COMMITTED with advisory locks, but that adds complexity. Serializable is simpler and fine for typical scheduling workloads.

---

## Why PostgreSQL?

We needed ACID transactions and serializable isolation for concurrent booking. PostgreSQL gives us both, plus a solid ecosystem (pgx, golang-migrate). It also fits well if we ever add recurring appointments or more relational data.

We looked at SQLite (simpler, weaker concurrency) and in-memory (no durability). PostgreSQL was the right fit.

---

## Scaling beyond one instance

Right now: single instance, single Postgres.

If we needed to scale:
1. **Read replicas** - Route List/Get to replicas; keep Create/Delete on the primary.
2. **Idempotency keys** - Add an optional idempotency key to CreateAppointment so retries don't double-book.
3. **Distributed locking** - For strict single-writer per time range across regions, we'd look at Redis or etcd.
4. **Partitioning** - Partition `appointments` by date for large datasets.

---

## Recurring appointments (documented only)

We'd store recurrence rules separately and either generate instances on read or materialize them with a background job.

1. Add a `recurrence_rule` table (RRULE or custom: frequency, interval, end_date).
2. Link appointments to a series via `series_id`.
3. **Option A:** Generate instances on-the-fly when listing (bounded by date range).
4. **Option B:** Background job materializes instances into `appointments`; conflict checks use those rows.

We'd lean toward Option B for predictable conflict detection. Option A is more flexible but trickier to query.

---

## Real-time updates (documented only)

Options: polling, gRPC streaming, or SSE/WebSocket.

1. **Polling** - Frontend polls ListAppointments every N seconds. Simple, works with gRPC.
2. **gRPC streaming** - Add a `SubscribeAppointments` streaming RPC; server pushes changes. Needs change detection (DB triggers, event bus).
3. **SSE/WebSocket** - HTTP endpoint that streams events. Needs an event bus (e.g. Redis Pub/Sub) when multiple instances run.

We'd start with polling and add streaming if the UX needs it.

---

## Questions we'd ask stakeholders

If we had more time with stakeholders, we'd clarify:

1. **Conflict scope** - Single shared calendar, or per-resource (room, person)? *We assumed:* single shared calendar; any overlap is a conflict.

2. **User identity** - How is `user_id` determined? Auth token, SSO, or client-provided? *We assumed:* client provides it; no auth in MVP.

3. **Conflict UX** - Should we suggest alternative time slots when a conflict happens? *We assumed:* just show a clear error; no suggestions.

4. **Recurring vs one-off** - How important are recurring appointments? *We assumed:* document the approach; don't implement yet.

5. **Timezone** - Store UTC or user-local? *We assumed:* Unix timestamps (UTC); client handles display.

---

## Assumptions we're making

- **Single resource** - One shared calendar. No per-resource scheduling.
- **No auth in MVP** - `user_id` comes from the client. No authentication or authorization.
- **Unix timestamps** - All times in the proto are Unix seconds. Client handles timezone for display.
- **Idempotent delete** - Deleting a non-existent appointment succeeds (no error).

---

## What we'd do with more time

1. **Authentication** - JWT or mTLS; validate `user_id` against the token.
2. **UpdateAppointment RPC** - Add update with overlap check and optimistic locking.
3. **Pagination** - Cursor or offset for ListAppointments when result sets get large.
4. **Integration tests** - Testcontainers for Postgres; end-to-end gRPC tests.
5. **Metrics** - Prometheus for request latency, conflict rate, retry count.
6. **gRPC-Gateway** - HTTP REST gateway if we ever need it alongside gRPC-Web.
