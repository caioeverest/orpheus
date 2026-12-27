# Go style

Follow the [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md).
These rules cover decisions specific to Orpheus.

## Dependencies and ownership

Keep Gin, Wails, pgx and provider clients out of business rules. Use the
ports in `internal/domain` when calling storage, search or notification
adapters from a use case. Keep transport types at the edge. A Wails binding
or HTTP handler should delegate a decision such as who may remove a song.

Wire concrete dependencies in `fx.go`. Register constructors explicitly and
bind them to the ports their consumers need. Keep these files free of
commentary. Avoid `init`, mutable package state and panics for recoverable
errors. The import analyzer in `tools/analyzers/importboundary` checks the
direction of imports.

Before adding a type, interface, package or configuration flag, identify the
caller and the behavior it needs. Prefer a concrete type for a local operation.
Extract a helper when two callers must agree on a rule. Keep independent
rules separate even if the current code looks alike.

## Session boundaries

Get the actor and authorized session from the request context. A submitted
singer name, guest ID or queue item ID grants no permission. Check the role
and guest ownership in the use case. For a guest adding a song, the resolved
guest determines the lead. Check every companion against the same session.

Pass the session ID explicitly into repository operations on session-owned
rows. Bind both IDs in the SQL predicate for reads, updates and deletes.
`QueueRepo.UpdatePlayback` in
[`queue_repo.go`](../eurydice/repository/postgres/queue_repo.go) uses
`WHERE session_id = $1 AND id = $2`. Check the affected row count. A missing
item and an item in another session must give the same not-found result.

Write the final score, status and completion time atomically. Publish queue
changes only after the write or transaction succeeds. Verify that a rejected
write leaves both the queue and its subscribers unchanged.

## Errors and logs

- Pass `context.Context` first. Carry request cancellation and deadlines
  through SQL, HTTP and subprocess calls.
- Translate driver errors at the repository boundary. Map `pgx.ErrNoRows`
  to the relevant domain error. Add the operation with `%w` when propagating
  an unexpected error. Use `errors.Is` or `errors.As` to classify causes,
  including cancellation and deadlines.
- Map domain failures to HTTP status codes in
  [`handlers/errors.go`](../eurydice/handlers/errors.go). Return safe client
  messages. Log unexpected failures once at the handling boundary. Exclude
  connection strings, credentials, token-bearing URLs and raw request bodies.
- Handle failed writes and shutdown errors. Explain a deliberate discard at
  the call site only when the failure is harmless or already handled elsewhere.

## Lifetimes

Start long-running services through Fx lifecycle hooks. Give each goroutine
a termination path. A disconnected SSE client must release its subscription
and stop its heartbeat. Run external tools with `exec.CommandContext` and
separate arguments.

Stop accepting work before closing shared clients. Drain pending work with
a fresh, bounded shutdown context, close pools and flush logs last. A one-shot
command such as `migrator` closes its resources and returns.

## PostgreSQL tests

Add a numbered pair of `.up.sql` and `.down.sql` files in `migrations`. Check
both directions and call out any data the rollback cannot restore. Leave
migrations that have shipped unchanged.

Use a **disposable PostgreSQL database**. The migration tests reset the
schema and the repository tests truncate tables. Set `TEST_DATABASE_URL`
only for this run, keep its value out of shell history and run the packages
serially against that database.

```sh
mise exec -- go test -p 1 -count=1 -v ./migrations ./eurydice/repository/postgres
```

Check that the live tests ran. They skip when the variable is unset.

## Review the diff

Keep tests focused on observable results. For queue authorization, exercise
two sessions and assert the HTTP result and stored state. Reuse
`eurydice/internal/testutil` for in-memory tests. Use PostgreSQL to check
SQL behavior, transactions and migrations.

Skip comments on self-explanatory constructors, accessors and private
helpers. Keep package intent, required directives and brief reasons for
surprising behavior. Remove dead branches, speculative fallbacks and copied
blocks that duplicate a rule. Preserve checks at each trust boundary.
