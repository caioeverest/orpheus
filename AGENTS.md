# Orpheus contributor guide

Orpheus has three clients in one Go module. The default build starts
Orpheu. The `server` build hosts Eurydice and Hades alongside the API.

## Where a change belongs

- `orpheu/` contains the installed desktop client. `desktop.go` starts Wails,
  `app/` owns native windows and bindings, `embed/` serves the player on
  loopback, and `src/` contains the React UI.
- `eurydice/` contains the guest UI and the Go handler for session links.
  Vite builds `src/` into `dist/` for Go to embed.
- `hades/` contains the admin panel and initial setup. Its Go handler embeds
  the hand-written files in `web/` directly.
- `main_server.go` dispatches to the Cobra commands in `cmd/`.
  `server/app` assembles the server's Fx modules.
- `internal/domain` defines entities, errors and ports. `server/usecase`
  owns the rules for adding songs, sharing scores and editing the queue.
- `server/handlers` authenticates HTTP requests, decodes input and maps
  results to Gin responses. `server/realtime` delivers server-sent events.
- `server/repository/postgres` implements storage with pgx. SQL migrations
  live in `migrations/`. Reuse `server/tools` for yt-dlp and FFmpeg,
  `server/metadata` for iTunes and `server/paths` for local directories.
- Share TypeScript types and queue logic in `shared/`. Regenerate Orpheu's
  Wails bindings with `mise run generate` after changing a bound Go method.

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
Before checking all Go packages on a fresh checkout, build the embedded web assets.

```sh
mise exec -- npm ci --prefix orpheu
mise exec -- npm run build --prefix orpheu
mise exec -- npm ci --prefix eurydice
mise run eurydice:build
```

| Command | Purpose |
| --- | --- |
| `mise run fmt` | Format Go with vxc, gofmt and goimports. |
| `mise run lint` | Check formatting, vxc rules and import boundaries without editing files. |
| `mise exec -- go test ./server/usecase -run TestManageQueue` | Run a focused queue test during development. |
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
