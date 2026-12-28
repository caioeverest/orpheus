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

Orpheus is a [Wails v3](https://v3.wails.io/) desktop app with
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

The hooks check staged changes and filenames for secrets and personal data,
including email addresses in code and agent instructions. The same checks
apply to Git metadata except that commit messages, authors, committers and
tag annotations can contain email addresses.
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

## Cloud deployment on Northflank

The server hosts [Eurydice](https://eurydice.everest.codes) for guest QR links
and the Orpheu API, and [Hades](https://hades.everest.codes) for administrators.
Both domains point to the same process. Use one replica because the live
event streams keep their subscribers in memory.

### Configure production

1. In the Northflank `default` project, create a private PostgreSQL 16 addon
   named `orpheus-postgres` with TLS. In the restricted runtime secret group
   `orpheus-server`, link the addon's `POSTGRES_URI` under the alias
   `DATABASE_URL`. The migrator holds a session lock, so use a direct
   connection instead of a transaction pooler.
2. Add a GitHub Container Registry integration in Northflank using a classic
   token with only `read:packages`. Keep `ghcr.io/caioeverest/orpheus-server`
   private. Create a deployment service named `orpheus-server` with that
   integration and an image tag built by CI. Keep the image entrypoint and
   command unchanged. GitHub Actions selects the image for each deploy.
3. Set `PORT=8080`, `ORPHEUS_PUBLIC_URL=https://eurydice.everest.codes` and
   `ORPHEUS_HADES_HOST=hades.everest.codes` in the runtime group. Under
   **Restrictions**, select only the `orpheus-server` service. An empty
   selection with restrictions enabled grants access to no services.
   Expose HTTP on port 8080 and assign both verified hostnames to it. Keep
   the verification TXT records and both DNS-only CNAME records in
   Cloudflare. Northflank terminates TLS.
4. In GitHub's `production` environment, set `NORTHFLANK_REGISTRY_ID` to the
   registry credential ID and store `NORTHFLANK_API_TOKEN` as a secret.
   Limit that token to **Services → General → Update** in this project.
   The workflow uses the built-in GitHub token to publish the image.

On the first push, if the service does not exist yet, use the image from
the publish step to create it, then rerun the failed job. Northflank needs
no access to the source repository.

### First administrator

Set a temporary `ORPHEUS_SETUP_PASSWORD` runtime secret. Visit
[Hades setup](https://hades.everest.codes/setup), sign in as `setup` with
that password, then create a separate administrator login. The database
accepts only one first account. Remove the temporary secret after sign-in.
Without it, the split-host server returns 404 for `/setup`. Local development
without `ORPHEUS_HADES_HOST` keeps both apps and setup on one host.

- **Dashboard** shows user, administrator and session counts, guest activity,
  songs queued and sung, average scores and trends over the last seven days.
- **Users** lets administrators create accounts, change roles, generate
  single-view temporary passwords, reset passwords and require a change.
- **Sessions** lists owners, guests and song counts. Select **Open** to
  monitor a live queue and scoreboard. Administrators can end any session.

### Deployments and rollbacks

A push to `main` runs [CI](.github/workflows/ci.yml). Once all checks pass,
CI publishes the server image to GHCR with the commit SHA as its tag.
The [deploy script](scripts/deploy-northflank.sh) skips superseded commits,
deploys by image digest on Northflank and checks both HTTPS hosts.
Each `/healthz` response must report the expected version, production mode
and a working database.

On every container start, `migrator up` applies pending migrations before
the server listens. A migration error stops startup. Keep migrations
compatible with the previous image during a rolling deployment. To roll
back, select the previous image digest in Northflank. The next successful
push resumes deployments. Rolling back an image leaves the database
unchanged. Check `migrator version` and review the down SQL and backups
before running `migrator down` as a separate command.

### Orpheu releases

Run `scripts/bump-version.sh X.Y.Z` and commit the version files before
publishing a GitHub Release tagged `vX.Y.Z`. The
[release workflow](.github/workflows/desktop-release.yml) verifies the tag,
builds and checks Orpheu for macOS, Windows and Linux, then attaches the
archives to that release. A manual run produces test artifacts only.

Production builds check the latest stable GitHub release once at startup.
Choose **Update and restart** in the presenter window to install it. The
app needs write access to its installation directory. On macOS, run the
installed `.app` bundle. Older versions without this button need one manual
upgrade to a build with the updater.

Use the `orpheus-*` archives for manual installation. The updater looks
for `update-<GOOS>-<GOARCH>.zip` and verifies its size and SHA-256 against
GitHub release metadata before extraction. It checks the Go executable's
module and platform before Wails replaces the binary or macOS bundle.
This trusts GitHub and the repository's release publishers.

## License

The original Orpheus code is available under the [MIT License](LICENSE).
The music and application icons are excluded from that grant. You need
separate permission to redistribute them, including in desktop builds.

Inter Medium uses the [SIL Open Font License 1.1](orpheu/Inter%20Font%20License.txt).
Third-party dependencies retain their own licenses. The desktop release
workflow includes the notices in each archive. Eurydice serves its frontend
notices at [`/guest/licenses.md`](https://eurydice.everest.codes/guest/licenses.md).

---

Made for singing badly with friends. 🎶
