# 🎤 Orpheus — Karaoke Night, Sorted

Orpheus turns any laptop (plus an optional second screen) into a full karaoke
party machine. Search for songs on YouTube, line them up with each singer's
name, throw the lyrics up on the big screen, and give everyone a score at the
end. No subscriptions, no fuss.

It works great on a single laptop, and it really shines on a **two‑screen
setup**: you run the show from your laptop while the audience watches the video
on a TV or projector — just like presenter mode in a slideshow.

---

## ✨ What it does

- **🔎 Search any song on YouTube** — type a song, pick a version. Orpheus
  automatically steers results toward karaoke/lyrics versions.
- **📝 A queue with names** — add songs and tag who's singing each one, so
  everyone knows who's up next ("Wicked Game — John", "Espelho — Anna").
- **🖥️ One screen or two** — sing from one laptop, or send the video full‑screen
  to a TV/projector while you control everything from the laptop.
- **🎙️ Scoring** — Orpheus listens through your microphone and scores each
  performance (pitch, energy, timing) when the song ends, with a dramatic
  reveal and confetti for the big numbers.
- **🏆 Leaderboard** — every session keeps a running scoreboard, shown
  automatically when the queue runs out. The end-of-session overlay shows the
  top 3 singers; the full list stays in the Leaderboard tab.
- **🌍 English & Português (Brasil)** — switch language in Settings.
- **💾 Remembers your preferences** — gap length, screens, language, and more.

---

## ⬇️ Download & run

Grab the latest version from the **[Releases](../../releases)** page and pick the
file for your computer.

### macOS

1. Download the `.zip` (or `.app`), unzip it, and drag **Orpheus** to your
   Applications folder.
2. The first time you open it, macOS may say it's from an *"unidentified
   developer."* That's normal for apps outside the App Store — **right‑click the
   app → Open → Open**, and it'll remember your choice next time.
3. macOS will ask for **microphone access** the first time you score a song —
   click **Allow** (that's how scoring works).

### Windows

1. Download and run the installer (or the `.exe`).
2. Windows SmartScreen may show a warning for a new app — click **More info →
   Run anyway**.
3. Allow microphone access when prompted.

### First run — good to know

- **You need an internet connection.** Songs stream from YouTube, so Orpheus
  needs to be online.
- **You sign in.** Orpheus opens on a sign‑in screen; the person running your
  party server creates the accounts (and can hand you a temporary password you
  change on first use).
- **It sets itself up automatically.** The first time you search, Orpheus quietly
  downloads a small helper tool it needs — you don't have to install anything.
- **Use headphones or a separate speaker** if you turn on "hear my microphone"
  (see Settings), otherwise you may get feedback/echo.

---

## ▶️ How to use it

1. **Sign in and open Orpheus.** After signing in, a new session starts
   automatically.
2. **Search & add songs.** Type a song in the search box, find a karaoke
   version, type the singer's name, and hit **Add**. Repeat for everyone.
3. **Reorder if needed.** Use the ↑ / ↓ buttons in the queue; remove with ✕.
4. **Hit ▶ Play.** The video starts; the lyrics/karaoke play on the play screen.
   The current song and who's next are always shown at the top.
5. **Sing!** When the song ends, Orpheus tallies a score and shows it with a
   little fanfare, then counts down to the next singer.
6. **See the standings.** Tap **Leaderboard** any time, and the scoreboard pops
   up automatically when the queue is empty.

### Two‑screen mode (the party setup)

Plug in a TV or projector, open **Settings → Display mode**, and choose **Dual
screen**. The karaoke video goes full‑screen on the second display for the
audience, while your laptop keeps the controls, the queue, and a progress bar.
Set it to **Auto** and Orpheus will pick dual whenever a second screen is
connected.

### Sessions

Orpheus resumes the open session saved on this device. From the **Lounge**,
you can start a session or open one that's still active. **Sessions** shows
your history. Admins can see and end sessions across accounts.

---

## ⚙️ Settings, in plain language

Open **Settings** (top‑right). It's organized into tabs:

**Playback**
- **Gap between songs** — how long the break is after each song (default 20s).
- **Next‑song countdown** — when, during that gap, the "up next" preview appears.
- **Songs to preload** — how many upcoming songs to get ready in the background
  so they start instantly.
- **End trim** — many karaoke videos have silence at the end; this ends the song
  a few seconds early to skip that dead air (set to 0 to turn it off).
- **Display mode** — Auto / Single screen / Dual screen.

**Microphone**
- Pick which microphone to use, and optionally **hear yourself** through the
  speakers (use headphones to avoid feedback), with a volume slider and a live
  test button.

**Scoring** — fine‑tune how strict the judge is. Each dial has a short
description; in short you can decide how much **pitch**, **energy**, and
**timing** matter, and how forgiving each one is.

**Appearance**
- Choose the app icon and the language (English / Português).

---

## 🆘 Troubleshooting

- **"This video can't be embedded."** That particular YouTube video has playback
  on other sites disabled by its uploader — nothing any app can do. Just pick a
  different version from the search results (there are usually plenty).
- **No score / "No microphone."** Make sure you allowed microphone access, and
  pick the right input in **Settings → Microphone**.
- **A video won't start on the audience screen.** Some screens block autoplay —
  press **Play** on your laptop to kick it off.
- **Search finds nothing.** Check your internet connection.

---

## 🛠️ For the curious (building it yourself)

Orpheus is open source. It's a [Wails v3](https://v3.wails.io/) desktop app:
a Go backend (clean architecture, wired with uber‑go/fx) and a React +
TypeScript + Tailwind frontend.

Prerequisites: [mise](https://mise.jdx.dev/) (manages Go & Node versions),
the Wails v3 CLI, plus `ffmpeg` if you want to use the optional song‑download
tool.

```bash
git clone https://github.com/caioeverest/orpheus.git
cd orpheus
mise install
git config --local core.hooksPath .githooks
mise run dev                 # run in development with hot reload
mise run build               # build a production app into ./bin
```

The hooks check staged changes, filenames and commit messages
for secrets and personal data. A GitHub noreply address keeps your email out
of commit metadata.
Run `mise exec -- scripts/check-secrets.sh history` to check past changes,
filenames and commit messages. Before making a repository public, fetch all
branches and tags and run `mise exec -- scripts/check-secrets.sh publication`.
This also checks ref names, tag annotations, authors and committers.
If a credential reaches Git history, revoke it before cleaning up the commit.

### Project layout

| Module | Entry point | Code |
| --- | --- | --- |
| [Orpheu](orpheu/) | Installed desktop client | React in `src/`, Wails services in `app/`, player in `embed/`, interludes in `ost/`. |
| [Eurydice](eurydice/) | Guest app at `/s/{token}` | React in `src/`. The Go handler resolves the session and serves the Vite bundle. |
| [Hades](hades/) | Admin panel at `/admin` and first account at `/setup` | HTML, CSS and JavaScript in `web/` alongside the Go handler. |

The [server](server/) hosts Eurydice and Hades and provides the API used by
all three clients. The `serve` and `migrator` commands live in `cmd/`.
Go packages share domain types in `internal/domain/`. Orpheu and Eurydice
share TypeScript code in `shared/`.

Run `mise run stack:up` to build the server and both web apps with Docker.
For a native server build, run `mise exec -- npm ci --prefix eurydice` once,
then `mise run eurydice:build` before `mise exec -- go build -tags server,production .`.
The `mise run serve` task builds Eurydice automatically. Set
`VITE_ORPHEUS_API_URL` in `orpheu/.env.local` to use a custom local API port.

---

## ☁️ Cloud deploy (Heroku)

The desktop app is a thin client for a small cloud backend (search, sessions,
queue, scores, guest QR sessions). The backend runs on Heroku's
container stack at **https://orpheus.everest.codes**, built from the
multi‑stage [`Dockerfile`](./Dockerfile) (slim Debian base with the `yt-dlp`
standalone binary baked in — it cannot be distroless because the server execs
`yt-dlp` for search). It is a separate build from the desktop app: the server
binary is compiled with `go build -tags server`.

### One‑time setup

Run the idempotent bootstrap once. It creates the Heroku app (container stack),
provisions `heroku-postgresql:essential-0`, sets the config vars, attaches the
custom domain + ACM TLS, and configures the GitHub Actions secrets/variables
and the `production` deployment environment:

```bash
bash scripts/setup-deploy.sh
# override the defaults if needed:
#   PROD_APP=example-orpheus PROD_HOSTNAME=orpheus.everest.codes \
#     bash scripts/setup-deploy.sh
```

Then finish the **DNS CNAME** the script prints (point
`orpheus` → the Heroku DNS target at your DNS provider) and wait ~45 min for
Let's Encrypt to issue the cert (`heroku certs:auto -a orpheus`).

### Config vars

| Var | Source |
|:--|:--|
| `PORT` | injected by Heroku |
| `DATABASE_URL` | the `essential-0` Postgres add‑on |
| *(no credentials)* | the first admin is created once, through `/setup` |
| `ORPHEUS_PUBLIC_URL` | `https://orpheus.everest.codes` (encoded into every QR) |
| `ENV` | `prod` |

### First admin & Hades (the admin panel)

A fresh deployment has **no accounts**. Open `https://<your-host>/setup` and
create the first one — that account is the administrator. The form is only
offered while the user table is empty; afterwards `/setup` redirects to `/admin`.

The admin console is **Hades**, at `https://<your-host>/admin`. Sign in and you
get three tabs:

- **Dashboard** — users (and how many are admins), sessions (total and active),
  guests, songs queued and sung, average score, and the last seven days.
- **Users** — create accounts, change roles, generate a temporary password
  (shown once), reset a password, force a password change.
- **Sessions** — every session with its owner, song and guest counts, and an
  **Open** button that shows that session's live queue and scoreboard (the view
  refreshes itself every few seconds). Admins can end any session.

### Cutting a release

Deploys are tag‑driven. Pushing a `v*` tag builds the desktop binaries
(`desktop-release.yml`) and publishes a GitHub Release; **publishing the
release** triggers the cloud chain:

```bash
git tag -a v0.1.0 -m 'first cloud release' && git push origin v0.1.0
gh release create v0.1.0 --generate-notes
```

- `release.yml` builds the server image, pushes it to
  `registry.heroku.com/orpheus/web`, runs `heroku container:release web`, and
  pins the web dyno to `eco`.
- `migrate.yml` runs `heroku run migrator up` **only** when `migrations/`
  changed since the prior tag, gated behind the `production` environment.

Run a migration manually anytime (the image ENTRYPOINT is the server binary, so
pass only the subcommand tokens):

```bash
heroku run migrator up -a orpheus      # or: migrator down / migrator version
```

### Rollback

Releases are immutable; roll back to the previous one without rebuilding:

```bash
heroku releases -a orpheus             # find the good version, e.g. v41
heroku releases:rollback v41 -a orpheus
```

Note: a rollback reverts the **image/config**, not the database — if the bad
release ran a forward‑incompatible migration, restore the DB separately
(`heroku pg:backups`).

---

Made for singing badly with friends. 🎶
