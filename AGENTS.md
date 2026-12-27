# Orpheus contributor guide

Orpheus has two Go entry points. The desktop runs a Wails v3 presenter and
a separate audience window. The `server` build runs Eurydice, the HTTP API
that owns accounts, karaoke sessions, the song queue and scores.

## Where a change belongs

- `main.go` starts the desktop. `internal/app` owns native windows and Wails
  bindings. `internal/embed` serves the player on loopback.
- `main_server.go` dispatches to the Cobra commands in `cmd`.
  `eurydice/app` assembles the server's Fx modules.
- `internal/domain` defines entities, errors and ports. `eurydice/usecase`
  owns the rules for adding songs, sharing scores and editing the queue.
- `eurydice/handlers` authenticates HTTP requests, decodes input and maps
  results to Gin responses. `eurydice/realtime` delivers server-sent events.
- `eurydice/repository/postgres` implements storage with pgx. SQL migrations
  live in `migrations`. Reuse `eurydice/tools` for yt-dlp and FFmpeg,
  `eurydice/metadata` for iTunes and `eurydice/paths` for local directories.

Keep dependencies pointing toward the domain. Follow
[Go style](docs/go-style.md) for package boundaries, session scope, error
handling and shutdown.

Keep the main window centered on the primary display. In `mainWindowSize`,
use 60% of the work-area width and its full height. The fullscreen audience
window is exempt.

## Before editing

Trace the behavior through callers, tests and storage. For a bug, reproduce it
with a failing test. For a new behavior, identify the observable result and
the cases that must still fail. Update affected callers and fixtures together.
Leave unrelated files alone.

## Go checks

Use `mise install` on a fresh checkout. Run pinned tools through `mise`.
The desktop embeds `frontend/dist`. If it is missing, build the assets as
described in the [README](README.md) before checking desktop packages.

| Command | Purpose |
| --- | --- |
| `mise run fmt` | Format Go with vxc, gofmt and goimports. |
| `mise run lint` | Check formatting, vxc rules and import boundaries without editing files. |
| `mise exec -- go test ./eurydice/usecase -run TestManageQueue` | Run a focused queue test during development. |
| `mise exec -- go test ./...` | Run the Go suite. |
| `mise exec -- go build ./...` | Compile desktop and packages. |
| `mise exec -- go build -tags server,production ./...` | Compile the production server. |
| `mise exec -- go test -tags server,production ./...` | Test with the production server tags. |

Keep `TEST_DATABASE_URL` unset for the ordinary suite. For database changes,
use the [isolated PostgreSQL checks](docs/go-style.md#postgresql-tests).
Report checks that failed or were skipped and the reason.

## Cleanup before review

Apply the pstack cleanup pass to the paths you changed.

1. **Subtract before you add.** Reuse the existing owner of the rule. Remove
   obsolete callers, compatibility wrappers with no consumers and duplicate
   representations of the same data.
2. **Minimize reader load.** Follow the successful path from input to result.
   Name each helper after its job. Inline pass-through helpers that add no
   validation, conversion or boundary.
3. **Cut redundant comments.** Delete narration and generated summaries.
   Keep compiler directives and explanations of constraints the code cannot
   show, such as why an event must follow a successful write.

Rerun the affected checks. Keep tests, authorization, error handling and
rollback behavior intact. Never weaken a fixture or suppress a finding to
make a check pass.

## Git and privacy

- Work on `main` unless the user requests a branch. Keep each commit small,
  buildable and tested. Use one concise Conventional Commits subject with no
  trailing period, body, trailers or tool attribution.
- Use the configured Git identity. Never put a contributor's private address
  in a file or commit message.
- Enable the repository hooks with `git config --local core.hooksPath .githooks`.
  Review `git diff --cached` and filenames before committing. Use synthetic
  fixtures. Keep credentials, real guest data, local paths and database dumps
  out of commits, messages and logs.
- Before publication, fetch all branches and tags, then run
  `mise exec -- scripts/check-secrets.sh publication`. Review release files
  and CI logs separately.
- If a secret was committed, report its location without printing the value.
  Revoke or rotate it before publishing. Get explicit approval before
  rewriting history or force-pushing.
