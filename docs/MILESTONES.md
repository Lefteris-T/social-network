# Milestones and issues — social-network

The 5 milestones and the 17 issues, in build order. `scripts/gitea-setup.sh` reads this file and creates them on Gitea.

> **In short**
>
> - **17 issues in 5 milestones.** About 41 person-days. About 15.5 working days along the longest chain, to the audit.
> - **M5 Desktop support is not part of the audit.** It serves the desktop app.
> - **Take the open issue with the lowest number whose Needs are in `dev`.**
> - **One issue is Go and Vue together.** One branch per issue: `<username>/<n>`. Open a pull request to `dev`.
> - **Only `hmim` reviews and merges.** Merges are fast-forward only.
> - **Each issue section below is the body of its Gitea issue.**

## How the script reads this file

- Each `## M<n> — Name` heading is one milestone. The first line under it is the milestone description.
- Each `### #<n> — [milestone] Name` heading is one issue. The text after `— ` is the Gitea title. The body does not repeat it.
- The word in brackets is the milestone: `base` (M1), `accounts` (M2), `social` (M3), `release` (M4), `desktop` (M5).
- The issue body is all the text under that heading. It ends at the next line that starts with `## `, `### ` or `---`.
- The body starts with what the issue delivers, with no heading.
- Inside a body, headings are two levels lower: `####` and `#####`. The script removes two `#` before it sends the body. Gitea then shows `##` and `###`, as in the issue template.
- Inside a body, a `***` line separates the To do blocks. Never write a `---` line there: it ends the body.
- Each body has the headings To do and Done when. If one is missing, the script stops with an error.
- The Needs column of each milestone table becomes the Gitea dependencies: Depends on and Blocks.
- The scope of a commit is the part of the code it changes, e.g. `feat(http): add http.go`.
- The Slug column is the scope of the PR title, e.g. `feat(posts): posts and comments`.
- Relative links become full links to the file on `dev`.

## Milestones

Days count working days from the start, along the longest chain: #1 → #3 → #7 → #10 → #12 → #13.

| Milestone | Issues | Done when | Person-days | Ends about day |
|---|---|---|---|---|
| M1 Base | #1–#4 | The two containers run on a lab PC. Every table exists. The empty Quasar shell loads. | 6.5 | 3.5 |
| M2 Accounts and data | #5–#7 | Register and login work, also with GitHub or Google. Demo data loads. The hub and the rules exist. | 6.5 | 6.5 |
| M3 Social network | #8–#12 | Every feature of the subject works, with edit and delete. | 21 | 13.5 |
| M4 Release | #13–#15 | The audit passes on a lab PC. Version v1.0.0 is on Gitea. | 4.5 | 15.5 |
| M5 Desktop support | #16–#17 | The desktop app logs in, chats and sees who is online. Not part of the audit. | 2.5 | 18 |

## Labels

An issue can have more than one label.

| Label | When |
|---|---|
| `backend` | The issue changes Go code or the backend image. |
| `frontend` | The issue changes Vue code or the frontend image. |
| `ui` | Look and layout only: CSS, `src/css/app.css`, components. No new logic. |
| `bug` | Something does not work. |
| `bonus` | Optional work: a bonus question of the audit, or our own extra. |
| `docs` | README and docs. |
| `desktop support` | The server side of the desktop app `social-network-cross-platform-appimage`. |

---

## M1 — Base

The two containers run on a lab PC. Every table exists. The empty Quasar shell loads.

| # | Issue | Slug | Labels | Needs | Days |
|---|---|---|---|---|---|
| 1 | Docker and run | `docker` | `backend` · `frontend` · `bonus` · `docs` | – | 1.5 |
| 2 | Database | `database` | `backend` · `bonus` | #1 | 1.5 |
| 3 | HTTP and images | `http` | `backend` · `bonus` | #1 | 2 |
| 4 | Frontend base | `frontend-base` | `frontend` | #1 | 1.5 |

Audit parts: allowed packages and folder structure (#1–#4), SQLite and migrations (#2), Docker (#1).

### #1 — [base] Docker and run

Anyone can build and start the whole app with one command.
- `./scripts/docker.sh` builds two images and starts two containers: `backend` and `frontend`.
- The app opens at `http://localhost:3000`. It shows the empty Quasar start page.
- [Caddy](https://caddyserver.com/docs/) is a small web server. It runs in `frontend` and serves the Vue files.
- Caddy forwards `/api` and `/ws` to the Go server in `backend`.
- It works with Docker, and on a lab PC. There, `docker` runs Podman without root, and there is no `sudo`.
- **Bonus:** `docker.sh` answers the audit question about a build script.

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/1`
- [ ] Commit each new file on its own, e.g. `chore(docker): add compose.yaml`. Use `feat` for `server.go`. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `.gitignore`
- [ ] Copy it from real-time-forum. Keep its database, editor and OS lines. Template: [.gitignore](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/.gitignore).
- [ ] Replace the rtf binary names with `/backend/social-network`.
- [ ] Add the local data of #2 and #3: `/backend/data/` and `uploads/`.
- [ ] Add `.env`, for the GitHub keys of #7.
- [ ] Add the frontend build: `node_modules/`, `dist/` and `.quasar/`.
- [ ] Write a comment at the top: this one file covers every issue. Change it only here.

***

##### `backend/go.mod`, `backend/server.go`
- [ ] Create the Go module `social-network` in `backend/`, with the line `go 1.22`.
- [ ] Answer `GET /api/health` on port `8080`, with `200` and the JSON `{"status":"ok"}`. Use the [routing patterns](https://go.dev/blog/routing-enhancements) of [net/http](https://pkg.go.dev/net/http).
- [ ] Add nothing else. #2 adds the database and the shutdown. #3 adds the routes.

***

##### `backend/Dockerfile`, `backend/.dockerignore`
- [ ] Copy both from forum. Keep its two stages, the `/data` folder and the user `10001`. Template: [Dockerfile](https://platform.zone01.gr/git/kchatzian/forum/src/branch/main/Dockerfile), [.dockerignore](https://platform.zone01.gr/git/kchatzian/forum/src/branch/main/.dockerignore). See the [Dockerfile reference](https://docs.docker.com/reference/dockerfile/).
- [ ] Use full image names, for Podman: `docker.io/library/golang:1.26-bookworm` and `docker.io/library/debian:bookworm-slim`.
- [ ] Build with CGO. `mattn/go-sqlite3` needs it from #2 on.
- [ ] Copy the module files with `COPY go.* ./`. `go.sum` comes only with #2 and #3.
- [ ] Install the `sqlite3` tool in the run stage. The audit opens the database with it.
- [ ] Leave out forum's `ENV` lines. #2 adds our own settings.
- [ ] Remove `.codex` and `task-contracts` from `.dockerignore`. Add `uploads/`.

***

##### `frontend/` (the Quasar project)
- [ ] Create it with `npm init quasar@latest`, from the repo root. Read [Quasar CLI](https://quasar.dev/start/quasar-cli) first.
- [ ] Choose Quasar v2, the Vite CLI, JavaScript and Composition API with `<script setup>`.
- [ ] Choose plain CSS and Pinia only. No Sass, ESLint, axios or vue-i18n.
- [ ] Install the packages with npm. Commit `package-lock.json`: the Dockerfile runs `npm ci`.
- [ ] Keep `quasar.config.js` as it is. #4 changes it.

***

##### `frontend/Caddyfile`, `frontend/Dockerfile`, `frontend/.dockerignore`
- [ ] Copy the `Caddyfile` and the `Dockerfile` from [plan.md → Τα αρχεία του Docker](resources/plan.md#τα-αρχεία-του-docker). See [reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy), [file_server](https://caddyserver.com/docs/caddyfile/directives/file_server) and [try_files](https://caddyserver.com/docs/caddyfile/directives/try_files).
- [ ] Keep `node_modules`, `dist` and `.quasar` out of the image. The image builds its own.

***

##### `compose.yaml`, `scripts/docker.sh`
- [ ] Copy `compose.yaml` from [plan.md → Τα αρχεία του Docker](resources/plan.md#τα-αρχεία-του-docker). The audit commands use its container names. See [Compose](https://docs.docker.com/compose/) and [podman compose](https://docs.podman.io/en/latest/markdown/podman-compose.1.html).
- [ ] Keep the named volume and port `3000`. Rootless Podman cannot use a host folder or a port below 1024.
- [ ] Write `docker.sh` from forum's script. Template: [run-docker.sh](https://platform.zone01.gr/git/kchatzian/forum/src/branch/main/scripts/run-docker.sh).
- [ ] Make it work from any folder.
- [ ] When `podman` is installed, start `podman.socket` with `systemctl --user`. It needs no `sudo`.
- [ ] Run `docker compose up --build -d`. Then print `http://localhost:3000`.
- [ ] Make it executable: `chmod +x scripts/docker.sh`.

***

##### On a lab PC
- [ ] Push your branch.
- [ ] On a lab PC, clone your branch: `git clone -b <username>/1 https://platform.zone01.gr/git/hmim/social-network.git`
- [ ] Run the preflight script of [zone01-lab-pc.md → 11](resources/zone01-lab-pc.md#11-preflight-script) as `zone01-preflight.sh`, outside the repo (in Terminal app).
- [ ] Compare the parts `toolchains`, `containers` and `network` with the reference output.
- [ ] Run the audit steps 1, 2, 3, 6 and 7, in [plan.md → Στα PC του lab και στο audit](resources/plan.md#στα-pc-του-lab-και-στο-audit). Steps 4 and 5 need #2 and #5.
- [ ] If `docker compose` cannot connect to the Docker daemon, check that `podman.socket` runs.
- [ ] Write the results in a comment on this issue:
  - each preflight difference;
  - the `docker compose version` output;
  - each audit step command that differs on the lab PC, and the command that works.

#### Done when
These checks come from [edge-cases.md → 2](resources/edge-cases.md#2-server-and-docker-1-2-3) and the plan.
- [ ] Run `./scripts/docker.sh`. `docker ps -a --size` shows `backend` and `frontend`, both with a size above zero.
- [ ] Run `curl -i http://localhost:3000/api/health`. You see `200` and `{"status":"ok"}`.
- [ ] Open `http://localhost:3000`. You see the Quasar start page.
- [ ] Open `http://localhost:3000/profile/1` and refresh. The Vue app opens, not an empty Caddy page.
- [ ] Run `docker exec -it backend sqlite3 --version`. You see a version number.
- [ ] Run `docker volume ls`. You see a volume whose name ends in `sn-data`.
- [ ] Run `docker compose down`, then `./scripts/docker.sh`. Both containers start again.
- [ ] Run `git status`. It lists no `node_modules/`, `dist/` or `.quasar/`.
- [ ] On a lab PC, run every check above. No command needs `sudo`.
- [ ] On a lab PC, run `systemctl --user stop podman.socket`, then `./scripts/docker.sh`. Both containers start.

### #2 — [base] Database

The Go server gets its SQLite database. Every later issue keeps its data there.
- At start, the server opens SQLite and applies the migrations. Every table exists.
- The data lives in `DATA_DIR`: `/data` in Docker, `data/` on your PC.
- The server stops cleanly on Ctrl+C and on `docker compose stop`.

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/2`
- [ ] Commit each new file on its own, e.g. `feat(db): add sqlite.go`. Use `test(db):` for the bonus test. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `backend/internal/db/migrations/sqlite/` (four migrations, `.up.sql` and `.down.sql`)
- [ ] Write the tables below. Template: [schema.sql](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/core/schema.sql). See [SQL of SQLite](https://www.sqlite.org/lang.html).
- [ ] Make every `id` `INTEGER PRIMARY KEY AUTOINCREMENT`. Ids only grow, so `before=<id>` paging works.
- [ ] Add `created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP` to every table.
- [ ] Give every foreign key `ON DELETE CASCADE`.
- [ ] Use a `CHECK` for each list of allowed values, and for each "exactly one of".
- [ ] Leave out `IF NOT EXISTS`. golang-migrate runs each file once.
- [ ] Let `posts.group_id` point to `groups`, which comes in 000003. SQLite allows it.
- [ ] Index the chat history: `messages(sender_id, recipient_id, id)` and `messages(group_id, id)`.
- [ ] Make `chat_reads` unique per (`user_id`, `peer_id`) and per (`user_id`, `group_id`).
- [ ] Use partial unique indexes there. A plain `UNIQUE` lets duplicates in, because of the `NULL` values.
- [ ] Drop the tables in reverse order in each `.down.sql`.
- [ ] Commit the four migrations together.

| File | Table | Key | Columns and rules |
|---|---|---|---|
| `000001_create_accounts_tables` | `users` | `id` | `NOT NULL`: `email` (unique, `COLLATE NOCASE`), `password_hash` (a [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt) hash, #7), `first_name`, `last_name`, `date_of_birth`, `is_public` (`0` or `1`, no default). Optional: `avatar`, `nickname`, `about_me`. |
| `000001_create_accounts_tables` | `sessions` | `token` | `user_id`, `expires_at`. No `UNIQUE` on `user_id`: a user can log in from many browsers. |
| `000002_create_social_tables` | `follows` | `follower_id`, `followed_id` | `status`: `pending` or `accepted`. |
| `000002_create_social_tables` | `notifications` | `id` | `user_id`, `type`, `from_user_id`, `ref_id` (no foreign key), `read`. `type`: `follow_request`, `follow_accepted`, `group_invite`, `group_request`, `group_event`. |
| `000002_create_social_tables` | `posts` | `id` | `author_id`, `body` (may be empty), `image`, `privacy`, `group_id` (`NULL` outside a group), `edited_at`. `privacy`: `public`, `almost_private`, `private`. |
| `000002_create_social_tables` | `post_viewers` | `post_id`, `user_id` | – |
| `000002_create_social_tables` | `comments` | `id` | `post_id`, `author_id`, `body`, `image`, `edited_at`. |
| `000003_create_groups_tables` | `groups` | `id` | `creator_id`, `title`, `description`. |
| `000003_create_groups_tables` | `group_members` | `group_id`, `user_id` | `status`: `invited`, `requested` or `member`. |
| `000003_create_groups_tables` | `events` | `id` | `group_id`, `title`, `description`, `starts_at`. |
| `000003_create_groups_tables` | `event_responses` | `event_id`, `user_id` | `response`: `going` or `not_going`. |
| `000004_create_chat_tables` | `messages` | `id` | `sender_id`, `recipient_id`, `group_id`, `body`, `edited_at`. Exactly one of `recipient_id` and `group_id`. |
| `000004_create_chat_tables` | `chat_reads` | the two unique indexes | `user_id`, `peer_id`, `group_id`, `last_read_id`. Exactly one of `peer_id` and `group_id`. |

***

##### `backend/internal/db/sqlite/sqlite.go`
- [ ] Add `Open(path string) (*sql.DB, error)`, with foreign keys on, a 5-second busy timeout and WAL. Template: [db.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/core/db.go). See [database/sql](https://pkg.go.dev/database/sql) and [mattn/go-sqlite3](https://github.com/mattn/go-sqlite3).
- [ ] Add `Migrate(db *sql.DB, files fs.FS) error`. Use golang-migrate with the [`iofs`](https://github.com/golang-migrate/migrate/tree/master/source/iofs) source and the [`sqlite3`](https://github.com/golang-migrate/migrate/tree/master/database/sqlite3) driver.
- [ ] Treat `migrate.ErrNoChange` as success. Return other errors with the migration version.
- [ ] Never call `m.Close()`. It closes the shared `*sql.DB` too.
- [ ] Commit `go.mod` and `go.sum` with this file.

***

##### `backend/server.go`, `backend/Dockerfile`
- [ ] In `server.go`, read `PORT` (default `8080`) and `DATA_DIR` (default `data`). Template: [config.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/core/config.go).
- [ ] Add `ENV DATA_DIR=/data` to the run stage of the `Dockerfile`.
- [ ] Embed the migrations with [`go:embed`](https://pkg.go.dev/embed). Pass them to `sqlite.Migrate` through `fs.Sub`.
- [ ] Create `<DATA_DIR>/uploads`. Open `<DATA_DIR>/social-network.db` and apply the migrations. Template: [main.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/main.go).
- [ ] Keep the `GET /api/health` of #1 on `PORT`. #3 moves it into `app.Routes()`.
- [ ] Stop with a clear log line if a step fails or the port is busy.
- [ ] Log one line at start: the port and the database path.
- [ ] Stop on Ctrl+C and on `SIGTERM`. Let running requests finish, then close the database.
- [ ] Commit the `server.go` and `Dockerfile` changes together.

***

##### Bonus, not required: tests (`backend/internal/db/sqlite/sqlite_test.go`)
Skip this block if you want. Leave its boxes empty, and leave "Bonus done" empty in your PR.
- [ ] Test the cases below. They come from [edge-cases.md → 2](resources/edge-cases.md#2-server-and-docker-1-2-3).
- [ ] Use `t.TempDir()` for the database file. Read the migrations with `os.DirFS("../migrations/sqlite")`.

| Helper | Case | Result |
|---|---|---|
| `Migrate` | Run it twice | No error |
| `Open` | `PRAGMA foreign_keys` | `1` |
| `Open` | Two goroutines write at the same time | No `database is locked` |

#### Done when
These checks come from [edge-cases.md → 2](resources/edge-cases.md#2-server-and-docker-1-2-3).
- [ ] Run `docker compose down -v`, then `./scripts/docker.sh`. `docker logs backend` shows no error.
- [ ] Run `docker exec -it backend sqlite3 /data/social-network.db`, then `.tables`. You see 13 tables and `schema_migrations`.
- [ ] In the same `sqlite3`, run `SELECT version, dirty FROM schema_migrations;`. You see `4|0`.
- [ ] Run `docker compose restart backend`. `docker logs backend` shows no error. The version is still `4`.
- [ ] Run `docker compose stop`. `docker ps -a` shows `backend` as `Exited (0)`.
- [ ] In `backend/`, start `go run .` in two terminals. The second one stops with a log line about the port.
- [ ] In `backend/`, run `DATA_DIR=/proc/test go run .`. The server stops with a clear log line.
- [ ] After a local run, `git status` shows no `.db` file and no `data/` folder.
- [ ] **Bonus, if done:** in `backend/`, `go test ./internal/db/...` passes.

### #3 — [base] HTTP and images

The Go server gets its shared helpers and its image files. Every later issue builds on them.
- Every error is JSON, in the shape of [PRD 3.3](PRD.md#33-errors).
- A login is a row in `sessions`, behind the `sn_session` cookie.
- Images are files in `<DATA_DIR>/uploads`. The database keeps only the file name.
- Every route is in one `routes.go`, with one marked spot per later issue.

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/3`
- [ ] Commit each new file on its own, e.g. `feat(http): add http.go`. Use `test(http):` for the bonus test. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `backend/internal/app/http.go`
- [ ] Add `writeJSON(w, status, v)`. Optional template (private repo): [httpx.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/core/httpx.go).
- [ ] Add `writeError(w, status, message, fields)`. Use the flat shape of [PRD 3.3](PRD.md#33-errors).
- [ ] Leave out `fields` when it is empty. On a `500`, send "Something went wrong." and log the details.
- [ ] Add `readJSON(w, r, dst) bool`. When it returns `false`, it has already written the error.
- [ ] Answer `413` over 1 MB, and `400` for an empty or bad body. Ignore unknown fields.
- [ ] Add `readPage(w, r, defaultLimit) (before, limit int64, ok bool)` for `?before=<id>&limit=<n>`.
- [ ] Give `before = 0` when it is missing. It means: start from the newest.
- [ ] Answer `400` when a value is not a positive whole number. Cut `limit` to 50.
- [ ] Add `dbError(w, err)`: `404` for `sql.ErrNoRows`, `409` for a `UNIQUE` failure, `500` for the rest. Optional template (private repo): [errors.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/core/errors.go).
- [ ] Match the errors with `errors.Is`, so wrapped errors match too.
- [ ] Add `recoverPanic(next)`. A panic answers `500` and logs the stack.
- [ ] Add `notFound`: `404` JSON for an unknown `/api` path, `405` JSON for a wrong method. Optional template (private repo): `apiFallback` in [server.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/server/server.go).
- [ ] Add `sessionCreate(w, r, userID)`. It saves a `sessions` row and sets the `sn_session` cookie. Optional template (private repo): [session.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/core/session.go). The `sessions` table comes with #2.
- [ ] Make the token with `uuid.NewString()` of [google/uuid](https://pkg.go.dev/github.com/google/uuid). [gofrs/uuid](https://pkg.go.dev/github.com/gofrs/uuid/v5) works too. The row and the cookie last 7 days.
- [ ] Set the cookie `HttpOnly`, `SameSite=Lax` and `Path=/`. Not `Secure`: the app runs on plain HTTP. See [MDN cookies](https://developer.mozilla.org/en-US/docs/Web/HTTP/Cookies) and [OWASP sessions](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html).
- [ ] Delete the expired sessions, and this browser's old one, on each login. Keep the user's other sessions.
- [ ] A user can have many sessions, one per browser. See [PRD Q3](PRD.md#10-decisions-and-open-questions).
- [ ] Keep at most 10 sessions per user. On a login, delete the oldest ones above 10.
- [ ] Add `sessionDelete(w, r)`. It deletes the row and clears the cookie.
- [ ] Add `requireLogin(next)`. No session, or an expired one, answers `401`.
- [ ] Put the user id in the request context. Read it with `sessionUserID(r)`.
- [ ] Commit the `go.mod` and `go.sum` changes with this file.

***

##### `backend/internal/app/images.go`
- [ ] Add `readForm(w, r) bool` for multipart bodies. Over 11 MB, it answers `413`.
- [ ] Add `imageSave(w, r, field) (name string, ok bool)`. A field with no file gives an empty name. Optional template (private repo): [media.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/media/media.go).
- [ ] Accept only JPEG, PNG and GIF, by the file content, never the name. Else answer `415`. Optional template (private repo): [image_validation.go](https://platform.zone01.gr/git/kchatzian/forum/src/branch/forum-optionals/internal/app/image_validation.go).
- [ ] Answer `413` when the file is over 10 MB.
- [ ] Name the file `uuid.NewString()` plus its extension. Save it in `<DATA_DIR>/uploads`, and return only the name.
- [ ] Add `imageDelete(name)`. A file that is already missing is not an error.
- [ ] Add `imageServe` for `GET /api/images/{name}`. Optional template (private repo): [media.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/media/media.go).
- [ ] Answer `404` for a missing file, or a name the server never makes. A `../` name never reaches the disk.
- [ ] Send the right `Content-Type`, and `X-Content-Type-Options: nosniff`.

***

##### `backend/internal/app/routes.go`, `backend/server.go`
- [ ] Add the package variables `db *sql.DB` and `dataDir string`. `Start(database, dir)` sets them once.
- [ ] Add `Routes() http.Handler`: one [`http.ServeMux`](https://pkg.go.dev/net/http#ServeMux) with [routing patterns](https://go.dev/blog/routing-enhancements), wrapped in `recoverPanic`. Optional template (private repo): [server.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/server/server.go).
- [ ] Move `GET /api/health` from `server.go` into `Routes`. Add `GET /api/images/{name}`, behind `requireLogin`.
- [ ] Send every other `/api/` path to `notFound`.
- [ ] Add one marked spot per later issue: `// #6 rules-realtime`, `// #7 auth`, `// #8 profile-followers`, `// #9 posts`, `// #10 groups`, `// #11 chat`, `// #12 notifications`.
- [ ] Write a comment above them: each issue adds its routes under its own line only.
- [ ] After #2 is in `dev`, rebase on it. If `go.mod` or `go.sum` conflict, keep both sides and run `go mod tidy`.
- [ ] Then, in `server.go`, call `app.Start(db, dataDir)`, and serve `app.Routes()` on `PORT`.

***

##### Bonus, not required: tests (`backend/internal/app/http_test.go`)
Skip this block if you want. Leave its boxes empty, and leave "Bonus done" empty in your PR.
- [ ] Test the cases below with [`httptest`](https://pkg.go.dev/net/http/httptest). They come from [edge-cases.md → 2](resources/edge-cases.md#2-server-and-docker-1-2-3).
- [ ] Use `t.TempDir()` as `DATA_DIR`.

| Helper | Case | Result |
|---|---|---|
| `readJSON` | Empty body, bad JSON | `400` |
| `readJSON` | Body over 1 MB | `413` |
| `readJSON` | Unknown field | Ignored |
| `readPage` | `limit=0`, `limit=-5`, `limit=abc`, `before=abc` | `400` |
| `readPage` | `limit=1000` | `50` |
| `recoverPanic` | The handler panics | `500` and "Something went wrong." |
| `Routes` | Unknown `/api` path | `404` JSON |
| `Routes` | `DELETE /api/health` | `405` JSON |
| `imageSave` | A text file named `test.png` | `415` |
| `imageSave` | A file over 10 MB | `413` |
| `imageSave` | Two uploads with the same file name | Two different names |
| `imageServe` | `../../etc/passwd` | `404` |

#### Done when
These checks come from [edge-cases.md → 2](resources/edge-cases.md#2-server-and-docker-1-2-3).
- [ ] Run `docker compose down -v`, then `./scripts/docker.sh`. `docker logs backend` shows no error.
- [ ] Run `curl -i http://localhost:3000/api/health`. You see `200`.
- [ ] Run `curl -i http://localhost:3000/api/nothing`. You see `404` and a JSON `error`.
- [ ] Run `curl -i -X DELETE http://localhost:3000/api/health`. You see `405` and a JSON `error`.
- [ ] Run `curl -i http://localhost:3000/api/images/test.png`. You see `401` and a JSON `error`.
- [ ] **Bonus, if done:** in `backend/`, `go test ./internal/app/...` passes.

### #4 — [base] Frontend base

The Vue app gets its base: settings, the API helper, the store, the routes and the layout.
- `npm run dev` opens the app at `http://localhost:5173`, in a dark theme.
- The dev server forwards `/api` and `/ws` to Go, as Caddy does in Docker.
- `api.js` calls the server and handles every error in one place.
- Every page shares one layout: a header and a side menu (the drawer).
- URLs have no `#`: the router uses history mode.

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/4`
- [ ] Commit each file on its own, e.g. `feat(api): add api.js`. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `frontend/quasar.config.js`
- [ ] Copy our settings from [plan.md → Τα αρχεία του Docker](resources/plan.md#τα-αρχεία-του-docker): port, proxy, history mode, dark theme, plugins. See [quasar.config](https://quasar.dev/quasar-cli-vite/quasar-config-file), [Vite proxy](https://vite.dev/config/server-options) and [dark mode](https://quasar.dev/quasar-plugins/dark).
- [ ] Check that the plugins [Notify](https://quasar.dev/quasar-plugins/notify) and [Dialog](https://quasar.dev/quasar-plugins/dialog) are on. Every later page uses them.
- [ ] Never add `changeOrigin` to the `/ws` proxy. The origin check of #6 would refuse the socket.

***

##### `frontend/src/api.js`
- [ ] Add `api.get`, `api.post`, `api.put` and `api.del`, with the cookie. Optional template (private repo): [api.js](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/web/js/core/api.js).
- [ ] Send a `FormData` body as it is, and any other body as JSON.
- [ ] Never throw. Return `{ ok, status, data, message, fields }`, so pages need no `try`.
- [ ] On `401`, reload the app at `/login`, unless it is already there. The reload clears every store.
- [ ] Show every other error with [`Notify`](https://quasar.dev/quasar-plugins/notify), except form errors with `fields`.
- [ ] Show "Cannot reach the server." when the network fails.
- [ ] Add `wsConnect`, `wsClose`, `wsOn(type, fn)` and `wsSend(type, data)`. Optional template (private repo): [ws.js](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/web/js/core/ws.js). See [MDN WebSocket](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket).
- [ ] Make `wsOn` return a function that removes the listener. Pages call it in `onUnmounted`.
- [ ] Reconnect with backoff. On close code `4001`, reload the app at `/login` instead.
- [ ] Show every WebSocket `error` message with `Notify`.

***

##### `frontend/src/stores/session.js`
- [ ] Add the [Pinia](https://pinia.vuejs.org/core-concepts/) store `useSessionStore`, with `user` (`null` when logged out), `unreadChats` and `unreadNotifications`.
- [ ] Add nothing else. #7 adds `load` and `logout`.

***

##### `frontend/src/router/routes.js`, `frontend/src/layouts/MainLayout.vue`
- [ ] Keep `IndexPage` at `/` inside `MainLayout`, and `ErrorNotFound` as the last route. #9 replaces `IndexPage`. See [Vue Router](https://router.vuejs.org/guide/).
- [ ] Add one marked spot per later issue in `routes.js`: `// #7 auth`, `// #8 profile-followers`, `// #9 posts`, `// #10 groups`, `// #11 chat`.
- [ ] Put `// #7 auth` outside `MainLayout`. The login page has no header.
- [ ] Write a comment above the spots: each issue adds its routes under its own line only.
- [ ] Make `MainLayout` a [`QLayout`](https://quasar.dev/layout/layout) with a header and a drawer. Delete `EssentialLink.vue`. Guide: [Vue 3](https://vuejs.org/guide/introduction.html).
- [ ] Add a menu button and the title "Social Network" to the header. The button opens the drawer.
- [ ] Add drawer links: Feed (`/`), Groups (`/groups`), Chat (`/chat`), and My profile (`/profile/<id>`) when logged in.
- [ ] Add one marked spot per later issue in `MainLayout`:
  - header: `<!-- #7 auth: logout -->`, `<!-- #11 chat: badge -->` (a [`QBadge`](https://quasar.dev/vue-components/badge)), `<!-- #12 notifications: bell -->` (a [`QMenu`](https://quasar.dev/vue-components/menu));
  - drawer: `<!-- #8 profile-followers: people -->`.

#### Done when
- [ ] Run `go run .` in `backend/` and `npm run dev` in `frontend/`. Open `http://localhost:5173`.
- [ ] You see a dark page with the header. The menu button opens the drawer links.
- [ ] Run `curl -i http://localhost:5173/api/health`. You see `200` and `{"status":"ok"}`.
- [ ] Open `http://localhost:5173/xyz`. You see the not-found page. The URL has no `#`.
- [ ] Run `./scripts/docker.sh`. Open `http://localhost:3000/profile/1` and refresh. The Vue app opens.

---

## M2 — Accounts and data

Register and login work, also with GitHub. Demo data loads. The hub and the rules exist.

| # | Issue | Slug | Labels | Needs | Days |
|---|---|---|---|---|---|
| 5 | Demo seed | `seed` | `backend` · `bonus` | #2 | 1.5 |
| 6 | Rules and realtime | `rules-realtime` | `backend` · `bonus` | #2, #3 | 2 |
| 7 | Auth | `auth` | `backend` · `frontend` · `bonus` | #2, #3, #4 | 3 |

6.5 person-days. M2 ends about day 6.5.

Audit parts: authentication (#7), the seed migration bonus (#5), the GitHub login bonus (#7).

### #5 — [accounts] Demo seed

Every member and the auditor get the same demo data after a clean start.
- Three users: `helen@test.com` (public), `kostas@test.com` and `lefteris@test.com` (private).
- All three have the password `password123`.
- The data covers every audit check that needs no change first.
- **Bonus:** the audit asks for a migration that fills the database.

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/5`
- [ ] Commit both files together, e.g. `feat(seed): add migration 000005`. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `backend/internal/db/migrations/sqlite/000005_seed_data.up.sql`, `.down.sql`
- [ ] Add the rows of the table below. Optional template (private repo): [dev.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/server/dev.go). Use plain [SQL of SQLite](https://www.sqlite.org/lang.html).
- [ ] Read why each row exists in [plan.md → Demo λογαριασμοί](resources/plan.md#demo-λογαριασμοί).
- [ ] Use fixed ids for the users, groups, events and named posts. Later issues refer to them.
- [ ] Give all three users this bcrypt hash of `password123`:
  `$2b$10$0CO7enn7cfsqcRTUKAeBnecZ5GMbR2XoHKETXGPyVX9eE3cikjspO`
- [ ] Add more rows than one page holds: 20 posts, 10 messages, 10 comments. Then the paging of `readPage` (#3) can be seen.
- [ ] Make those extra rows with [`WITH RECURSIVE`](https://www.sqlite.org/lang_with.html), not with 25 `INSERT` lines. It only creates rows.
- [ ] Read how #2 opens the database and runs migrations: [database/sql](https://pkg.go.dev/database/sql), [mattn/go-sqlite3](https://github.com/mattn/go-sqlite3), [golang-migrate](https://github.com/golang-migrate/migrate), its [sqlite3 driver](https://github.com/golang-migrate/migrate/tree/master/database/sqlite3), the [iofs](https://github.com/golang-migrate/migrate/tree/master/source/iofs) source and [`go:embed`](https://pkg.go.dev/embed).
- [ ] Add no images: a migration cannot create files. Add no join request: the auditor makes one live.
- [ ] Delete the three users in the `.down.sql`. The cascade removes the rest.

| Table | Rows |
|---|---|
| `users` | `1` helen (`is_public = 1`), `2` kostas (`0`), `3` lefteris (`0`). Every required column, a nickname and an about me. |
| `follows` | helen → kostas and kostas → helen, `accepted`. kostas → lefteris, `pending`. Nothing between helen and lefteris, either way. |
| `groups`, `group_members` | `1` "Go study": creator helen, members helen, kostas and lefteris. `2` "Vue study": creator kostas, member kostas, helen `invited`. |
| `events`, `event_responses` | `1` in "Go study", one week ahead. helen is going, kostas is not going, lefteris has no answer. |
| `posts`, `post_viewers` | `1` public, by helen. `2` almost private, by kostas. `3` private, by helen, for kostas. `4` in "Go study", by lefteris. `5` in "Vue study", by kostas. Group posts are `public`. Then 25 more public posts by helen. |
| `comments` | One on each named post. Then 14 more on post `1`, for the comment pages of #9 (bonus). |
| `messages` | 15 between helen and kostas. 3 in the "Go study" chat. |
| `notifications` | `follow_request` to lefteris, from kostas, `ref_id = 0`. `group_invite` to helen, from kostas, `ref_id = 2`. `group_event` to kostas and to lefteris, from helen, `ref_id = 1`. |

#### Done when
- [ ] Run `docker compose down -v`, then `./scripts/docker.sh`.
- [ ] Run `docker exec -it backend sqlite3 /data/social-network.db`, then `SELECT version, dirty FROM schema_migrations;`. You see `5|0`.
- [ ] Run `SELECT id, email, is_public FROM users;`. You see helen `1`, kostas `0` and lefteris `0`, with ids 1, 2 and 3.
- [ ] Run `SELECT COUNT(*) FROM posts;`. You see `30`.
- [ ] Run `SELECT COUNT(*) FROM comments WHERE post_id = 1;`. You see `15`.
- [ ] Run `SELECT COUNT(*) FROM follows WHERE follower_id IN (1, 3) AND followed_id IN (1, 3);`. You see `0`.
- [ ] Run `docker compose restart backend`. The version is still `5`. No row is there twice.

### #6 — [accounts] Rules and realtime

The server gets the "who sees what" rules and the WebSocket hub. Later issues call them.
- `rules.go` holds every visibility check, once. The Vue pages never decide.
- An uploaded image opens only for people who may see it.
- `ws.go` keeps every open tab of every user.
- Any issue can send a message to one user, or to a list of users.
- `notify()` saves a notification and sends it live.

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/6`
- [ ] Commit each new file on its own, e.g. `feat(rules): add rules.go`. Use `test(rules):` for the bonus test. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `backend/internal/app/rules.go`, `backend/internal/app/images.go` (only `imageServe`), `backend/internal/app/http_test.go` (only the image tests)
- [ ] Add `isFollower(followerID, userID int64) bool`. Only an `accepted` follow counts.
- [ ] Add `canSeeProfile(viewerID, userID int64) bool`: the owner, anyone for a public profile, or a follower.
- [ ] Add `isMember(userID, groupID int64) bool`. Only the status `member` counts.
- [ ] Add `canMessage(a, b int64) bool`: two different users, and one follows the other.
- [ ] Add the SQL text `visiblePost`, for a post `p` outside a group. The viewer sees it when:
  - the viewer is the author;
  - or the post is `public`;
  - or it is `almost_private`, and the viewer follows the author;
  - or it is `private`, the viewer follows the author, and the viewer is in `post_viewers`.
- [ ] Write a comment: callers pass the viewer id for each `?` in `visiblePost`.
- [ ] Add `canSeePost(viewerID, postID int64) bool`. A group post needs `isMember`. Any other post uses `visiblePost`.
- [ ] Add `canSeeImage(viewerID int64, name string) bool`. It finds who uses the file name:
  - a user avatar: `true` for every viewer;
  - a post image: `canSeePost` of that post;
  - a comment image: `canSeePost` of the post of the comment;
  - no row: `false`.
- [ ] Call `canSeeImage` in `imageServe`, before the file is sent. `false`: `404`.
- [ ] Return `false` on a database error, and log it.
- [ ] In `http_test.go`, make each test image the image of a public post. `canSeeImage` needs that row.

***

##### `backend/internal/app/ws.go`, `backend/internal/app/routes.go` (only the #6 spot)
- [ ] Add `wsServe` for `GET /ws`, behind `requireLogin`. No session: `401`, before the upgrade. Optional template (private repo): [hub.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/hub/hub.go). See [gorilla/websocket](https://pkg.go.dev/github.com/gorilla/websocket) and its [chat example](https://github.com/gorilla/websocket/tree/main/examples/chat).
- [ ] Keep gorilla's default `CheckOrigin`. From #16, `originAllowed` also allows `APP_ORIGINS`. Never accept every origin. See [OWASP WebSocket](https://cheatsheetseries.owasp.org/cheatsheets/WebSocket_Security_Cheat_Sheet.html).
- [ ] Keep every tab of every user in a package map, with a mutex.
- [ ] Keep the `sn_session` token of each tab with it. `wsCloseSession` needs it.
- [ ] Give each tab one reader and one writer. Only the writer writes to the socket.
- [ ] Send a ping every 50 seconds. A tab that sends no pong or message for 60 seconds is closed.
- [ ] Close a tab whose send buffer is full. A slow tab never blocks the others.
- [ ] Call `SetReadLimit` with 16 KB on each tab. A longer message closes the tab. gorilla sets no limit by default.
- [ ] Read each message as `{"type": "...", "data": {...}}`. Optional template (private repo): [realtime.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/core/realtime.go).
- [ ] Add `wsHandle(type, fn)`: `fn` gets the user id and the raw `data`. Later issues call it from an `init()` in their own file.
- [ ] Answer bad JSON or an unknown `type` with an `error` message. Keep the connection.
- [ ] Send the error of a handler to its tab, as an `error` message too.
- [ ] Add `wsSendUser(userID, type, data)` and `wsSendUsers(userIDs, type, data)`. They reach every tab of each user.
- [ ] Add `wsCloseUser(userID)`. It closes every tab of the user with code `4001`. #8 calls it.
- [ ] Add `wsCloseSession(token)`. It closes every tab of that session with code `4001`. #7 and #8 call it.
- [ ] Add `notify(userID int64, typ string, fromID, refID int64)`. It saves a notification and sends it as `notification.new`.
- [ ] Skip `notify` when `userID` equals `fromID`. Delete an older identical row first: one open item per pair.
- [ ] Use `0` as `refID` when there is nothing to point to.
- [ ] Add `notifyRemove(userID int64, typ string, fromID, refID int64)`. A `fromID` of `0` matches every sender.
- [ ] Commit `go.mod` and `go.sum` with `ws.go`.

***

##### Bonus, not required: tests (`backend/internal/app/rules_test.go`)
Skip this block if you want. Leave its boxes empty, and leave "Bonus done" empty in your PR.
- [ ] Test each rule with the cases below.
- [ ] Open a test database with `sqlite.Open` in `t.TempDir()`. Apply the migrations from `os.DirFS("../db/migrations/sqlite")`.
- [ ] Insert your own users, follows, posts and groups. Use emails the seed of #5 does not use.

| Rule | Case | Result |
|---|---|---|
| `isFollower` | An `accepted` follow | `true` |
| `isFollower` | A `pending` follow | `false` |
| `canSeeProfile` | Your own private profile | `true` |
| `canSeeProfile` | A public profile, not a follower | `true` |
| `canSeeProfile` | A private profile, not a follower | `false` |
| `canSeeProfile` | A private profile, a follower | `true` |
| `isMember` | Status `invited` or `requested` | `false` |
| `isMember` | Status `member` | `true` |
| `canMessage` | Only one of the two follows the other | `true` |
| `canMessage` | Only a `pending` follow, or the same user twice | `false` |
| `canSeePost` | A `public` post of a private user, not a follower | `true` |
| `canSeePost` | An `almost_private` post, not a follower | `false` |
| `canSeePost` | An `almost_private` post, a follower | `true` |
| `canSeePost` | A `private` post, a follower who is not chosen | `false` |
| `canSeePost` | A `private` post, a chosen follower | `true` |
| `canSeePost` | A `private` post, chosen but no longer a follower | `false` |
| `canSeePost` | Your own `private` post | `true` |
| `canSeePost` | A group post, not a member | `false` |
| `canSeePost` | A post id that does not exist | `false` |
| `canSeeImage` | The avatar of a private user, not a follower | `true` |
| `canSeeImage` | A `private` post image, a chosen follower | `true` |
| `canSeeImage` | A `private` post image, a follower who is not chosen | `false` |
| `canSeeImage` | A comment image on a post the viewer cannot see | `false` |
| `canSeeImage` | A name no row uses | `false` |

#### Done when
Live delivery needs a login, so #11 and #12 test it with two browsers.
- [ ] Run `curl -i http://localhost:3000/ws`. You see `401`.
- [ ] Search the code for `CheckOrigin`. No function sets it to always `true`.
- [ ] Search the code for `SetReadLimit`. It is set to 16 KB for each tab.
- [ ] Search the code for `canSeeImage`. `imageServe` calls it.
- [ ] **Bonus, if done:** in `backend/`, `go test ./internal/app/...` passes.

### #7 — [accounts] Auth

Users register, log in and log out. A login stays until logout, in every browser.
- Register asks for every subject field. Avatar, nickname and about me are optional.
- At register, the user also chooses a public or a private profile.
- Login uses the email and the password.
- A Logout button is in the header, on every page.
- Logged-out users can open only `/login` and `/register`.
- **Bonus, not required:** login with GitHub. A new GitHub user fills in the register form first.

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/7`
- [ ] Commit each new file on its own, e.g. `feat(auth): add auth.go`. Shared files go in the commit they connect to. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `backend/internal/app/auth.go`, `backend/internal/app/routes.go` (only the #7 spot)
- [ ] Add `type user struct` with JSON tags: `id`, every register field except the password, and `is_public`. #8 reuses it.
- [ ] Add `POST /api/register`, as a multipart form read with `readForm`. Optional template (private repo): [handlers.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/identity/handlers.go).
- [ ] Check every field with [edge-cases.md → Limits we assume](resources/edge-cases.md#limits-we-assume). Answer `400` with `fields`. Optional template (private repo): [validate.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/identity/validate.go).
- [ ] Save the email in lower case. Make `is_public` required.
- [ ] Save the avatar with `imageSave`. If the insert fails, delete the file again.
- [ ] Hash the password with [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt). Optional template (private repo): [store.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/identity/store.go).
- [ ] Answer `409` with `fields.email` when the email is taken.
- [ ] Log the new user in at once with `sessionCreate`. Answer `201` with the user. See [OWASP sessions](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html).
- [ ] Add `POST /api/login`, with `email` and `password` in JSON.
- [ ] Answer `401` "Wrong email or password." for a wrong password and for an unknown email.
- [ ] Run one bcrypt compare for an unknown email too. Both cases then take the same time.
- [ ] Add `POST /api/logout`. Answer `200`, also without a session.
- [ ] On logout, read the `sn_session` token first. Call `sessionDelete`, then `wsCloseSession` with that token. Every tab of that browser opens `/login`.
- [ ] Add `GET /api/me` behind `requireLogin`. Answer the logged-in user.
- [ ] Add the four routes under the `// #7 auth` spot. Commit `go.mod` and `go.sum` with `auth.go`.

***

##### `frontend/src/pages/AuthPage.vue`, `frontend/src/router/routes.js` (only the #7 spot)
- [ ] Show the login form on `/login` and the register form on `/register`. Link each to the other. Optional template (private repo): [login.js](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/web/js/identity/login.js), [register.js](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/web/js/identity/register.js). Guide: [Vue 3](https://vuejs.org/guide/introduction.html).
- [ ] Build both with [`QForm`](https://quasar.dev/vue-components/form) and [`QInput`](https://quasar.dev/vue-components/input). Send the register form as `FormData`.
- [ ] Ask for every register field. Pick the date of birth with `type="date"`.
- [ ] Take the avatar with [`QFile`](https://quasar.dev/vue-components/file): JPEG, PNG or GIF only. #8 shows it with [`QAvatar`](https://quasar.dev/vue-components/avatar).
- [ ] Ask Public or Private with a [`QOptionGroup`](https://quasar.dev/vue-components/option-group) of radios. Select none at first.
- [ ] Show each `fields` message under its box. Show a login `401` above the button. [`Notify`](https://quasar.dev/quasar-plugins/notify) in `api.js` shows the rest.
- [ ] Turn off the submit button while the request runs.
- [ ] After a login or a register, call `session.load()`, then open `/`.
- [ ] Add `/login` and `/register` under the `// #7 auth` spot, outside `MainLayout`.

***

##### `frontend/src/stores/session.js`, `frontend/src/router/index.js`, `frontend/src/layouts/MainLayout.vue` (only the #7 spot), `frontend/src/api.js` (only `loginPageOpen`)
- [ ] Add `loaded`, `load()` and `logout()` to the store.
- [ ] Make `load()` call `GET /api/me`, set `user` and `loaded`, and call `wsConnect()` when logged in.
- [ ] Make `logout()` call `POST /api/logout` and `wsClose()`, then reload the app at `/login`.
- [ ] Add a `beforeEach` guard to `index.js`. See [navigation guards](https://router.vuejs.org/guide/advanced/navigation-guards.html) and [stores outside components](https://pinia.vuejs.org/core-concepts/outside-component-usage.html).
- [ ] Call `session.load()` once in the guard, while `loaded` is `false`.
- [ ] Send a logged-out user to `/login`, except from `/login` and `/register`.
- [ ] Send a logged-in user from `/login` or `/register` to `/`.
- [ ] Add a Logout button to the header spot of `MainLayout`. It calls `session.logout()`.
- [ ] In `api.js`, make `loginPageOpen` accept `/register` too. A `401` there is expected.

***

##### Bonus, not required: GitHub login (`backend/internal/app/auth.go`, `backend/internal/db/migrations/sqlite/000006_github_id.up.sql`, `000006_github_id.down.sql`, `.env.example`, `compose.yaml`, `backend/Dockerfile`, `frontend/src/pages/AuthPage.vue`)
Skip this block if you want. Leave its boxes empty, and leave "Bonus done" empty in your PR.
- [ ] Read `GITHUB_CLIENT_ID` and `GITHUB_CLIENT_SECRET` from the env. Optional template (private repo): [oauth_flow.go](https://platform.zone01.gr/git/kchatzian/forum/src/branch/forum-optionals/internal/app/oauth_flow.go). See [GitHub OAuth apps](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/authorizing-oauth-apps). [Google](https://developers.google.com/identity/protocols/oauth2/web-server) works too, but one provider is enough.
- [ ] Add `GET /api/auth/github`. Without the two values, answer `404` "GitHub login is not set up."
- [ ] Send the user to GitHub with a random `state`, kept in a short `HttpOnly` [cookie](https://developer.mozilla.org/en-US/docs/Web/HTTP/Cookies). Make it with [google/uuid](https://pkg.go.dev/github.com/google/uuid) or [gofrs/uuid](https://pkg.go.dev/github.com/gofrs/uuid/v5).
- [ ] Build the callback URL from `r.Host`: `http://<host>/api/auth/github/callback`.
- [ ] Add `GET /api/auth/github/callback`. A missing or wrong `state` gives `400`, and no session. Optional template (private repo): [oauth_handlers.go](https://platform.zone01.gr/git/kchatzian/forum/src/branch/forum-optionals/internal/app/oauth_handlers.go).
- [ ] Take the primary verified email from GitHub. Optional template (private repo): [oauth_provider.go](https://platform.zone01.gr/git/kchatzian/forum/src/branch/forum-optionals/internal/app/oauth_provider.go).
- [ ] Redirect to `/login?error=github` when the user cancels, and `/login?error=email` without a verified email.
- [ ] Add the migration `000006_github_id`: a column `github_id INTEGER` in `users`, with a `UNIQUE` index. The down file removes both.
- [ ] Take the user `id` from `GET /user` too. Link an account by this `id`, never by the email. See [GitHub best practices](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/best-practices-for-creating-an-oauth-app#use-the-durable-unique-id-to-store-the-user). If the call fails, redirect to `/login?error=github`.
- [ ] A known `github_id`: log in at once, then redirect to `/`.
- [ ] Otherwise, keep the `id` and the email in memory for 10 minutes, behind the `HttpOnly` cookie `sn_oauth`. Optional template (private repo): [oauth_store.go](https://platform.zone01.gr/git/kchatzian/forum/src/branch/forum-optionals/internal/app/oauth_store.go).
- [ ] An email that already has an account: never log in at once. Redirect to `/login?error=link&email=<email>`. See [Pre-hijacked accounts](https://arxiv.org/abs/2205.10174), "Classic-Federated Merge".
- [ ] A new email: redirect to `/register?email=<email>`.
- [ ] In `POST /api/register`, save the `github_id` only when the form email equals the email of `sn_oauth`. Otherwise it is a plain register.
- [ ] In `POST /api/login`, after a correct password, save the `github_id` when the email equals the email of `sn_oauth`.
- [ ] Forget the entry and clear `sn_oauth` after every register and every correct login.
- [ ] Add `GITHUB_CLIENT_ID=` and `GITHUB_CLIENT_SECRET=` to `.env.example`, both empty.
- [ ] Add a comment to `.env.example`: copy it to `.env`. Give the callback URL `http://localhost:3000/api/auth/github/callback`.
- [ ] Pass both values to `backend` in `compose.yaml`, as `GITHUB_CLIENT_ID: ${GITHUB_CLIENT_ID:-}`. Do the same for the secret.
- [ ] Leave out `env_file`. Compose reads `.env` on its own.
- [ ] Add `ca-certificates` to the backend image in `backend/Dockerfile`. The calls to GitHub use HTTPS.
- [ ] Add a "Login with GitHub" button to `AuthPage`. It opens `/api/auth/github`.
- [ ] Show `?error=github`, `?error=email` and `?error=link` as a short message. For `link`: "This email already has an account. Log in with your password once to connect GitHub."
- [ ] On `/register`, fill the email from `?email=`, and lock that box. On `/login`, fill the email from `?email=`.
- [ ] Optional: fill first name, last name and nickname from the GitHub profile. The user can change them.

#### Done when
- [ ] Open `http://localhost:3000`. You land on `/login`.
- [ ] Register a new user with every field and an avatar. You land on `/`, logged in.
- [ ] Log out. Register again with the same email. You see a message under the email box.
- [ ] Register with an empty first name. You see a message under that box.
- [ ] Log in as `helen@test.com` with a wrong password, then as `nobody@test.com`. Both show the same message.
- [ ] Log in as `helen@test.com` / `password123`. You land on `/`.
- [ ] In a second browser, log in as `kostas@test.com` / `password123`. Refresh both. Each keeps its user.
- [ ] Log out in one browser. Refresh the other. It is still logged in.
- [ ] Open the app in two tabs of one browser. Log out in one tab. The other tab opens `/login` at once.
- [ ] Run `curl -i http://localhost:3000/api/me`. You see `401`.
- [ ] **Bonus, if done:** fill `.env` from `.env.example`, and run `./scripts/docker.sh`. Click "Login with GitHub".
- [ ] **Bonus, if done:** a new GitHub email opens the register form, with the email filled. After the register, log out. "Login with GitHub" logs in at once.
- [ ] **Bonus, if done:** register your GitHub email with a password first. Log out. Click "Login with GitHub". You land on `/login` with the link message. Log in with the password, then log out. "Login with GitHub" now logs in at once.

---

## M3 — Social network

Every feature of the subject works, with edit and delete.

| # | Issue | Slug | Labels | Needs | Days |
|---|---|---|---|---|---|
| 8 | Profile and followers | `profile-followers` | `backend` · `frontend` · `bonus` | #6, #7 | 5 |
| 9 | Posts and comments | `posts` | `backend` · `frontend` · `bonus` | #6, #7 | 4.5 |
| 10 | Groups and events | `groups` | `backend` · `frontend` | #6, #7 | 5 |
| 11 | Chat | `chat` | `backend` · `frontend` · `bonus` | #6, #7 | 4.5 |
| 12 | Notifications | `notifications` | `backend` · `frontend` | #8, #10 | 2 |

21 person-days. M3 ends about day 13.5.

Parts that wait for another issue: #9 after #8; #10 after #8 and #9; #11 after #10.

Audit parts:
- followers and profile (#8, #9);
- posts (#9);
- groups and events (#10);
- chat (#11);
- notifications (#12);
- the popup and extra notification bonuses (#8).

Every Done when of M3 starts from a clean seed: `docker compose down -v`, then `./scripts/docker.sh`.

### #8 — [social] Profile and followers

Users open profiles, follow each other, and manage their own account.
- A profile shows every register field except the password, and the followers and following lists.
- A private profile shows all this only to its followers. Others see the name, avatar and a follow button.
- Following a public user is instant. Following a private user sends a request.
- The user answers a request on the profile of the sender. #12 adds the bell.
- The owner switches public and private, and edits the details.
- The owner can also change the password, or delete the account.
- **Bonus, not required:** "Are you sure?" popups, and a "X accepted your follow request" notification.

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/8`
- [ ] Commit each new file on its own, e.g. `feat(users): add users.go`. Shared files go in the commit they connect to. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `backend/internal/app/users.go`, `backend/internal/app/images.go` (only `imageCleanup`)
- [ ] Add `GET /api/users`: every user, with `id`, names, nickname and avatar. No email.
- [ ] Add `GET /api/users/{id}`: `400` for a bad id, `404` for no user. Optional template (private repo): [profile.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/profile/profile.go).
- [ ] Always send `id`, names, nickname, avatar, `is_public` and `can_see`. Send the rest only when `canSeeProfile` is true.
- [ ] Add `i_follow` and `follows_me` to that answer: `none`, `pending` or `accepted`.
- [ ] On your own profile, also send `created_groups`: the titles of the groups you created.
- [ ] Add `PUT /api/me/privacy` with `is_public`. Pending requests stay pending.
- [ ] Add `PUT /api/me`: a multipart form with every register field except the password and `is_public`. `PUT /api/me/privacy` sets `is_public`. Reuse the checks of `auth.go`.
- [ ] Answer `409` with `fields.email` for a taken email. Save a new avatar, then run `imageCleanup`.
- [ ] Add `PUT /api/me/password` with `current_password` and `new_password`.
- [ ] Answer `400` on `current_password` when it is wrong. Check `new_password` as the register does.
- [ ] After a good change, delete the user's other sessions. Call `wsCloseSession` for each. Keep this session. See [ASVS V3.3.3](https://github.com/OWASP/ASVS/blob/v4.0.3/4.0/en/0x12-V3-Session-management.md).
- [ ] Add `DELETE /api/me` with `password`. A wrong password gives `400`, and nothing is deleted.
- [ ] Delete the user row. The cascade removes everything the user made, and the groups the user created.
- [ ] Then run `imageCleanup` and `wsCloseUser`, and clear the cookie.
- [ ] Add `imageCleanup()` to `images.go`. It deletes every upload that no row uses. #9 and #10 call it too.
- [ ] Skip uploads younger than one minute. A new upload may not have its row yet.

***

##### `backend/internal/app/follow.go`, `backend/internal/app/routes.go` (only the #8 spot)
- [ ] Add `POST /api/users/{id}/follow`. Yourself: `400`. No such user: `404`. A row already exists: `409`.
- [ ] Save `accepted` for a public user. For a private user, save `pending` and call `notify(id, "follow_request", me, 0)`.
- [ ] Add `DELETE /api/users/{id}/follow` for a pending or accepted row. No row: `404`.
- [ ] When that row was pending, call `notifyRemove(id, "follow_request", me, 0)`.
- [ ] Add `POST /api/follow-requests/{userId}/accept` and `…/decline`. Only a pending request to you counts, else `404`.
- [ ] On accept, set `accepted`. On decline, delete the row. Both call `notifyRemove(me, "follow_request", userId, 0)`.
- [ ] Add `GET /api/users/{id}/followers` and `GET /api/users/{id}/following`. Only `accepted` rows count.
- [ ] Answer `404` for both lists when `canSeeProfile` is false.
- [ ] Add the 12 routes of `users.go` and `follow.go` under the `// #8 profile-followers` spot.

***

##### `frontend/src/pages/ProfilePage.vue`, `frontend/src/router/routes.js`, `frontend/src/layouts/MainLayout.vue` (only the #8 spots)
- [ ] Load `GET /api/users/{id}`, and load again when the `id` changes. Optional template (private repo): [index.js](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/web/js/profile/index.js). Guides: [Vue 3](https://vuejs.org/guide/introduction.html), [Pinia](https://pinia.vuejs.org/core-concepts/).
- [ ] Show the avatar with [`QAvatar`](https://quasar.dev/vue-components/avatar), the names and the nickname. Show the rest when `can_see` is true.
- [ ] Show one follow button: Follow, Requested (a click cancels), or Unfollow.
- [ ] Show Accept and Decline when `follows_me` is `pending`.
- [ ] Show [`QTabs`](https://quasar.dev/vue-components/tabs) when `can_see` is true: Followers and Following, each a [`QList`](https://quasar.dev/vue-components/list-and-list-items) of profile links.
- [ ] Add a spot for #9 in the tabs: `<!-- #9 posts: tab -->`.
- [ ] On your own profile, add a [`QToggle`](https://quasar.dev/vue-components/toggle) for public and private.
- [ ] Add Edit: a [`QDialog`](https://quasar.dev/vue-components/dialog) with the register fields, without the password and `is_public`.
- [ ] Add Change password: the current password and the new one. Show `fields` under the boxes. [`Notify`](https://quasar.dev/quasar-plugins/notify) in `api.js` shows the rest.
- [ ] Add Delete account. Ask for the password, and name the `created_groups` that go too.
- [ ] Open `/login` after the delete.
- [ ] Add `/profile/:id` under the `// #8` spot of `routes.js`, inside `MainLayout`.
- [ ] List every user of `GET /api/users` in the drawer spot of `MainLayout`. Each item opens the profile.

***

##### Bonus, not required: confirm popups and `follow_accepted` (`backend/internal/app/follow.go`, `frontend/src/pages/ProfilePage.vue`)
Skip this block if you want. Leave its boxes empty, and leave "Bonus done" empty in your PR.
- [ ] On accept, also call `notify(userId, "follow_accepted", me, 0)`.
- [ ] Ask "Are you sure?" before Unfollow and before the privacy switch, with [`Dialog`](https://quasar.dev/quasar-plugins/dialog).

#### Done when
- [ ] Log in as `helen@test.com` / `password123`. Open `/profile/1`. You see every register field except the password.
- [ ] On `/profile/1`, the Followers and Following tabs show kostas.
- [ ] Open `/profile/2`: kostas, private, followed by helen. You see the full profile.
- [ ] Open `/profile/3`: lefteris, private, not followed. You see only the name, the avatar and Follow.
- [ ] In a second browser, log in as `lefteris@test.com` / `password123`. Open `/profile/1`. You see the full public profile.
- [ ] As lefteris, click Follow on `/profile/1`. It shows Unfollow at once, because helen is public.
- [ ] As lefteris, click Unfollow. It shows Follow again.
- [ ] As lefteris, open `/profile/2`. kostas asked to follow you. Click Accept.
- [ ] Log in as `kostas@test.com` / `password123` in the first browser. Open `/profile/3`. You see the full profile now.
- [ ] As kostas, switch to public on `/profile/2`, then back to private.
- [ ] Edit your nickname. It shows at once. Try the email of another user. You see a message under the email box.
- [ ] Change the password with a wrong current password. You see a message under that box.
- [ ] Register a new user. Log in as it in a second browser. In the first, change the password. The second opens `/login` at once. The first stays logged in.
- [ ] Register a new user, then delete that account with its password. You land on `/login`. Its login fails now.
- [ ] **Bonus, if done:** Unfollow and the privacy switch ask "Are you sure?" first.
- [ ] **Bonus, if done:** after the Accept, `SELECT type FROM notifications WHERE user_id = 2;` shows `follow_accepted`.

### #9 — [social] Posts and comments

Users write posts and comments, with an image or a GIF. The author chooses who sees each post.
- Three privacy levels: public, almost private (followers) and private (chosen followers).
- The feed loads 20 posts at a time.
- Comments can have an image or a GIF too.
- Authors edit and delete their own posts and comments.
- A profile shows the posts of its user.
- **Bonus, not required:** comments load 10 at a time.

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/9`
- [ ] Commit each new file on its own, e.g. `feat(posts): add posts.go`. Shared files go in the commit they connect to. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `backend/internal/app/posts.go`, `backend/internal/app/routes.go` (only the #9 spot)
- [ ] Load posts with their author in one query: `id`, names, nickname, avatar. Optional template (private repo): [store.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/forum/store.go).
- [ ] Add `GET /api/feed` with `readPage(w, r, 20)`: the posts outside groups, with `visiblePost`, newest first.
- [ ] Add `POST /api/posts`: a multipart form with `body`, `privacy`, `viewers` and `image`. Optional template (private repo): [handlers.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/forum/handlers.go), [image_handlers.go](https://platform.zone01.gr/git/kchatzian/forum/src/branch/forum-optionals/internal/app/image_handlers.go).
- [ ] Answer `400` when a post has no text and no image. Check the text with [Limits we assume](resources/edge-cases.md#limits-we-assume).
- [ ] Accept only `public`, `almost_private` and `private` as `privacy`. Anything else: `400`.
- [ ] Make `private` need at least one viewer. Each viewer must be an accepted follower, else `400` on `viewers`.
- [ ] Add `GET /api/users/{id}/posts` with `readPage`. `canSeeProfile` false: `404`.
- [ ] Add `GET` and `POST /api/groups/{id}/posts`. Not a member: `404`. Save group posts as `public`.
- [ ] Add `GET /api/posts/{id}/comments`: every comment, oldest first. `canSeePost` false: `404`.
- [ ] Add `POST /api/posts/{id}/comments` with `body` and `image`. Use the checks of a post.
- [ ] Add `PUT /api/posts/{id}`: the author changes `body`, `privacy` and `viewers`. The image stays.
- [ ] Answer `404` when you cannot see it, `403` when you are not the author. Save `edited_at` only on a change.
- [ ] Add `DELETE /api/posts/{id}` for the author, then run `imageCleanup`. The cascade removes comments and viewers.
- [ ] Add `PUT` and `DELETE /api/comments/{id}` for the author, with the same rules.
- [ ] Add the 11 routes under the `// #9 posts` spot.

***

##### `backend/internal/app/images.go` (only `imageSave`), `backend/internal/db/migrations/sqlite/000007_index_images.up.sql`, `000007_index_images.down.sql`
- [ ] In `imageSave`, put each `400`, `413` and `415` message in `fields[<field>]` too. The form shows it under the file box.
- [ ] Add the migration `000007_index_images`: one index on `users.avatar`, `posts.image` and `comments.image` each. `canSeeImage` looks up these columns. See [CREATE INDEX](https://www.sqlite.org/lang_createindex.html).
- [ ] Make the down file drop the three indexes.

***

##### `frontend/src/components/PostCard.vue`, `frontend/src/components/PostForm.vue`, `frontend/src/components/UserAvatar.vue`, `frontend/src/components/PeopleList.vue`
- [ ] Add `UserAvatar.vue`: a `QAvatar` with the image, or the initials. Use it in `PostCard.vue`, `PeopleList.vue`, `MainLayout.vue` and `ProfilePage.vue`. It replaces `avatarURL` and `initials`.
- [ ] Show a post in a [`QCard`](https://quasar.dev/vue-components/card): [`QAvatar`](https://quasar.dev/vue-components/avatar), name, time, text and image. Guides: [Vue 3](https://vuejs.org/guide/introduction.html), [Pinia](https://pinia.vuejs.org/core-concepts/).
- [ ] Make the name a link to the profile. Show "edited" when `edited_at` is set.
- [ ] Keep line breaks, and break long words. Show a grey box when the image does not load.
- [ ] Add Edit and Delete to your own post, in a [`QMenu`](https://quasar.dev/vue-components/menu).
- [ ] Ask "Are you sure?" before Delete, with [`Dialog`](https://quasar.dev/quasar-plugins/dialog). Then emit `deleted`.
- [ ] Add a Comments button. It loads the comments under the post.
- [ ] Add a comment form: a text and an image with [`QFile`](https://quasar.dev/vue-components/file). Add Edit and Delete to your own comments.
- [ ] Build `PostForm` with [`QForm`](https://quasar.dev/vue-components/form) and [`QInput`](https://quasar.dev/vue-components/input): a text, an image with `QFile`, and a privacy [`QSelect`](https://quasar.dev/vue-components/select).
- [ ] Take a `groupId` prop. With it, hide the privacy box and post to the group.
- [ ] Turn off the button while sending. Show `fields` under the boxes. [`Notify`](https://quasar.dev/quasar-plugins/notify) in `api.js` shows the rest.
- [ ] Emit `created` with the new post, then clear the form.
- [ ] After #8: for Private, add a `multiple` `QSelect` of your followers, from `GET /api/users/{me}/followers`.

***

##### `frontend/src/pages/FeedPage.vue`, `frontend/src/router/routes.js`, `frontend/src/pages/ErrorNotFound.vue`, `frontend/src/pages/ProfilePage.vue` (only the #9 spots)
- [ ] Show `PostForm` at the top of `FeedPage`. Put a new post at the top of the list.
- [ ] Load the feed with [`QInfiniteScroll`](https://quasar.dev/vue-components/infinite-scroll): 20 at a time, `before` = the last id. Optional template (private repo): [feed.js](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/web/js/forum/feed.js).
- [ ] Stop loading when a page comes back empty. Show "Nothing here yet." for an empty feed.
- [ ] Show each post with `PostCard`. Remove a card on `deleted`.
- [ ] Replace `IndexPage` with `FeedPage` at `/`. Delete `IndexPage.vue`, `SecondPage.vue`, the `second` route and `stores/example-store.js`.
- [ ] In `ErrorNotFound.vue`, replace `bg-blue` with `bg-dark`. See [Material: dark theme](https://m2.material.io/design/color/dark-theme.html).
- [ ] Make its button `outline` with `color="primary"`, and remove `text-color`. See [`QBtn`](https://quasar.dev/vue-components/button).
- [ ] After #8: add a Posts tab at the `<!-- #9 posts: tab -->` spot of `ProfilePage`, with `QInfiniteScroll` and `PostCard`.

***

##### Bonus, not required: comments 10 at a time (`backend/internal/app/posts.go`, `frontend/src/components/PostCard.vue`)
Skip this block if you want. Leave its boxes empty, and leave "Bonus done" empty in your PR.
- [ ] Page `GET /api/posts/{id}/comments` with `readPage(w, r, 10)`, newest first, as the feed does.
- [ ] Show the newest 10 comments. Add a "More comments" button that loads the next 10.
- [ ] Hide the button when a page comes back with fewer than 10.

#### Done when
- [ ] Log in as `helen@test.com` / `password123`. Scroll the feed. 20 posts load, then the rest. No post shows twice.
- [ ] Write a public post with a GIF. In a second browser, log in as `lefteris@test.com` / `password123`. The post is in the feed.
- [ ] As helen, you see the almost private post of kostas. As lefteris, you do not.
- [ ] As helen, write a private post for kostas only. Log in as `kostas@test.com` / `password123`: it shows. As lefteris: it does not.
- [ ] Comment on a post with a PNG. The comment shows the image.
- [ ] As helen, write a private post with a PNG, for kostas. Copy the image address. Open it as lefteris, in a second browser. You see `404`.
- [ ] Upload a `.txt` file renamed to `.png`. You see an error under the file box.
- [ ] Run `docker exec backend sqlite3 /data/social-network.db .indexes`. You see the three new indexes.
- [ ] Edit your post. It shows "edited". Delete it after "Are you sure?". It goes away.
- [ ] Open `/profile/1`. The Posts tab shows the posts of helen.
- [ ] Write `<script>alert(1)</script>` in a post. It shows as text.
- [ ] Open `/xyz`. You see a dark not-found page with an outline "Go Home" button.
- [ ] **Bonus, if done:** open the comments of the oldest post of helen. 10 show. "More comments" loads 5 more.

### #10 — [social] Groups and events

Users create groups, invite and join, and plan events.
- A page lists every group. Any user can ask to join.
- Members invite their followers. The creator accepts or declines each join request.
- Only members see the posts, events, members and chat of a group.
- An event has a title, a description, and a day and time.
- Members answer each event with Going or Not going.
- The creator deletes the group. The other members can leave it.

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/10`
- [ ] Commit each new file on its own, e.g. `feat(groups): add groups.go`. Shared files go in the commit they connect to. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `backend/internal/app/groups.go`, `backend/internal/app/routes.go` (only the #10 spot)
- [ ] Add `GET /api/groups`: every group, with the creator, the member count and `my_status`.
- [ ] Use these `my_status` values: `none`, `invited`, `requested` or `member`.
- [ ] Add `POST /api/groups` with `title` and `description`. Check them with [Limits we assume](resources/edge-cases.md#limits-we-assume).
- [ ] Save the group and its creator as `member` in one [transaction](https://go.dev/doc/database/execute-transactions).
- [ ] Add `GET /api/groups/{id}`: title, description, creator, `my_status`. Members also get `members`.
- [ ] Send the creator `requests` too: the users who asked to join.
- [ ] Add `POST /api/groups/{id}/invite` with `user_id`. Not a member: `404`. Not your follower: `403`.
- [ ] Answer `409` when the user is already a member, invited or requested.
- [ ] Save `invited`, then call `notify(user_id, "group_invite", me, id)`.
- [ ] Add `POST /api/groups/{id}/invitation/accept` and `…/decline`. No invitation: `404`.
- [ ] Set `member` on accept, delete the row on decline. Both call `notifyRemove(me, "group_invite", 0, id)`.
- [ ] Add `POST /api/groups/{id}/join`. Already a member or requested: `409`. Already invited: accept the invitation.
- [ ] Else save `requested`, then call `notify(<creator>, "group_request", me, id)`.
- [ ] Add `POST /api/groups/{id}/requests/{userId}/accept` and `…/decline`. Not the creator: `403`. No request: `404`.
- [ ] Set `member` or delete the row. Both call `notifyRemove(me, "group_request", userId, id)`.
- [ ] Add `GET /api/groups/{id}/events`: each event with both counts and `my_response`. Not a member: `404`.
- [ ] Add `POST /api/groups/{id}/events` with `title`, `description` and `starts_at`, in UTC (RFC 3339).
- [ ] Call `notify(<member>, "group_event", me, <event id>)` for every other member.
- [ ] Add `PUT /api/events/{id}/response` with `going` or `not_going`. A second answer replaces the first ([UPSERT](https://www.sqlite.org/lang_upsert.html)).
- [ ] Add `DELETE /api/groups/{id}`. A member who is not the creator gets `403`.
- [ ] Delete the notifications of the group and its events, then the group, in one transaction.
- [ ] Run `imageCleanup` after the delete. The cascade removes the rest.
- [ ] Add `POST /api/groups/{id}/leave`. The creator gets `403` "Delete the group instead.".
- [ ] Delete the membership and the user's event answers. Posts, comments and messages stay.
- [ ] Add the 14 routes under the `// #10 groups` spot.

***

##### `frontend/src/pages/GroupsPage.vue`, `frontend/src/pages/GroupPage.vue`, `frontend/src/router/routes.js` (only the #10 spot)
- [ ] List every group on `GroupsPage`: title, description and creator. Guides: [Vue 3](https://vuejs.org/guide/introduction.html), [Pinia](https://pinia.vuejs.org/core-concepts/).
- [ ] Show one action per group: Request to join, Requested, Accept and Decline, or Open.
- [ ] Add Create group: a [`QDialog`](https://quasar.dev/vue-components/dialog) with a title and a description. Then open the new group. [`Notify`](https://quasar.dev/quasar-plugins/notify) in `api.js` shows any error.
- [ ] Load `GET /api/groups/{id}` on `GroupPage`. A non-member sees the title, the description and the action.
- [ ] For members, show [`QTabs`](https://quasar.dev/vue-components/tabs): Events and Members. Add a spot for #11: `<!-- #11 chat: tab -->`.
- [ ] List the events in local time, with both counts. Answer with [`QBtnToggle`](https://quasar.dev/vue-components/button-toggle): Going or Not going.
- [ ] Add Create event, with a day in [`QDate`](https://quasar.dev/vue-components/date) and a time in [`QTime`](https://quasar.dev/vue-components/time).
- [ ] List the members as profile links. The creator also sees the join requests, with Accept and Decline.
- [ ] Add Delete group for the creator, and Leave group for the others.
- [ ] Ask "Are you sure?" first, with [`Dialog`](https://quasar.dev/quasar-plugins/dialog). Then open `/groups`.
- [ ] After #8: add Invite to the Members tab, a [`QSelect`](https://quasar.dev/vue-components/select) of your followers.
- [ ] After #9: add a Posts tab, with `PostForm` (`groupId`) and `PostList` (`/api/groups/{id}/posts`).
- [ ] Add `/groups` and `/groups/:id` under the `// #10 groups` spot, inside `MainLayout`.

#### Done when
- [ ] Log in as `helen@test.com` / `password123`. Open Groups. "Vue study" shows Accept and Decline.
- [ ] Accept. Open "Vue study". You see its post and its members.
- [ ] In a second browser, log in as `lefteris@test.com` / `password123`. Follow helen on `/profile/1`.
- [ ] In a third browser, log in as `kostas@test.com` / `password123`. Create "Test group". Invite helen.
- [ ] As helen, accept on Groups. In "Test group", invite lefteris. helen is a member, not the creator.
- [ ] As lefteris, accept the invitation to "Test group".
- [ ] As lefteris, click Request to join on "Vue study". As kostas, accept it in the Members tab.
- [ ] As helen, create an event in "Go study" for tomorrow. As kostas, you see it. Choose Going.
- [ ] As kostas, choose Not going. The counts change. No answer is there twice.
- [ ] As helen, write a post in "Go study". As kostas, comment on it.
- [ ] As lefteris, leave "Go study" after "Are you sure?". `/groups/1` now shows only the title, the description and Request to join.
- [ ] As kostas, open "Test group". You see Delete group, not Leave group. Delete it after "Are you sure?".
- [ ] "Test group" is gone for helen and lefteris too.

### #11 — [social] Chat

Users send messages to each other in real time.
- Private chat: only when one user follows the other.
- Group chat: one room per group, for members only.
- A badge shows the unread messages.
- **Bonus, not required:** users edit and delete their own messages. "is typing…" shows in private chats.

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/11`
- [ ] Commit each new file on its own, e.g. `feat(chat): add chat.go`. Shared files go in the commit they connect to. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `backend/internal/app/chat.go`, `backend/internal/app/routes.go` (only the #11 spot)
- [ ] Register `chat.send` with `wsHandle`, in an `init()`. See [gorilla/websocket](https://pkg.go.dev/github.com/gorilla/websocket) and its [chat example](https://github.com/gorilla/websocket/tree/main/examples/chat).
- [ ] Check the text with [Limits we assume](resources/edge-cases.md#limits-we-assume). Return an error for yourself, or when `canMessage` is false.
- [ ] Save a private message first, then send `chat.message` to every tab of both users. Optional template (private repo): [store.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/chat/store.go), [chat.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/chat/chat.go).
- [ ] For a `group_id`, check `isMember`, save, then send `chat.message` to every member.
- [ ] Add `GET /api/chats`: every user you can message, and every group you are in. Optional template (private repo): [contacts.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/presence/contacts.go).
- [ ] Give each chat its last message time and unread count. Put the newest first, empty chats last.
- [ ] Count as unread the messages after `last_read_id` in `chat_reads`, sent by someone else.
- [ ] Add `GET /api/chats/users/{id}/messages` and `GET /api/chats/groups/{id}/messages` with `readPage(w, r, 10)`. Optional template (private repo): [handlers.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/chat/handlers.go).
- [ ] Keep old private messages readable after an unfollow. A non-member of a group gets `404`.
- [ ] Add `POST /api/chats/users/{id}/read` and `POST /api/chats/groups/{id}/read`. Save the newest message as `last_read_id`.
- [ ] Send `chat.read` to every tab of this user, with `peer_id` or `group_id`.
- [ ] Add the 5 routes under the `// #11 chat` spot.

***

##### `frontend/src/api.js`, `frontend/src/components/ChatBox.vue`, `frontend/src/pages/ChatPage.vue`, `frontend/src/router/routes.js`, `frontend/src/layouts/MainLayout.vue`, `frontend/src/pages/GroupPage.vue` (only the #11 spots)
- [ ] Take a `peerId` or a `groupId` prop in `ChatBox`, and load that history. Guides: [Vue 3](https://vuejs.org/guide/introduction.html), [Pinia](https://pinia.vuejs.org/core-concepts/).
- [ ] Show the messages with [`QChatMessage`](https://quasar.dev/vue-components/chat). Your own go on the right. Optional template (private repo): [index.js](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/web/js/chat/index.js).
- [ ] Load older messages on scroll up with [`QInfiniteScroll`](https://quasar.dev/vue-components/infinite-scroll) and `reverse`. Keep the scroll position.
- [ ] Rely on `QInfiniteScroll` to space out the loads. It needs no throttle of its own.
- [ ] Send with `wsSend('chat.send', ...)`. Add each `chat.message` of this chat. See [MDN WebSocket](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket). An `error` message shows with [`Notify`](https://quasar.dev/quasar-plugins/notify), from `api.js`.
- [ ] Add an emoji button: a [`QMenu`](https://quasar.dev/vue-components/menu) with a list of emojis. A click adds the emoji to the text.
- [ ] Mark the chat read when it opens, and on each new message while open.
- [ ] Remove every `wsOn` listener and timer in `onUnmounted`.
- [ ] In `api.js`, emit a local `socket.open` event on each socket open. `ChatBox`, `ChatPage` and `MainLayout` load their data again on it.
- [ ] List `GET /api/chats` on `ChatPage`, each with its unread count in a [`QBadge`](https://quasar.dev/vue-components/badge). A click opens its `ChatBox`.
- [ ] Load the list again on `chat.message` and `chat.read`.
- [ ] Add `/chat` under the `// #11 chat` spot, inside `MainLayout`.
- [ ] Add the chat badge to the header of the [`QLayout`](https://quasar.dev/layout/layout) in `MainLayout`: the total unread, in `session.unreadChats`.
- [ ] Keep the chat badge apart from the bell. Update it on `chat.message` and `chat.read`.
- [ ] After #10: add a Chat tab at the `<!-- #11 chat: tab -->` spot, with a `ChatBox` for the group.

***

##### Bonus, not required: edit, delete and "is typing…" (`backend/internal/app/chat.go`, `backend/internal/app/routes.go`, `frontend/src/components/ChatBox.vue`, `frontend/src/pages/ChatPage.vue`, `frontend/src/layouts/MainLayout.vue`)
Skip this block if you want. Leave its boxes empty, and leave "Bonus done" empty in your PR.
- [ ] Add `PUT` and `DELETE /api/messages/{id}` for the sender. Others in the chat get `403`. A missing message, or one you cannot see, gets `404`.
- [ ] Save `edited_at` on edit. Send `chat.updated` or `chat.deleted` to everyone in the chat.
- [ ] Add both routes under the `// #11 chat` spot.
- [ ] Register `typing` with `wsHandle`. Ignore it when `canMessage` is false. Save nothing. Optional template (private repo): [typing.go](https://platform.zone01.gr/git/hmim/real-time-forum-typing-in-progress/src/branch/main/internal/typing/typing.go).
- [ ] Send `typing` to the other user, with `from`, `nickname` and `active`. Use the first name when there is no nickname.
- [ ] Send `typing` from a private `ChatBox` at most every 2 seconds. Use `throttle` from [Quasar utils](https://quasar.dev/quasar-utils/other-utils). Optional template (private repo): [index.js](https://platform.zone01.gr/git/hmim/real-time-forum-typing-in-progress/src/branch/main/web/js/typing/index.js).
- [ ] Send `active: false` 1.5 seconds after the last key. Use `debounce` from the same utils.
- [ ] Add Edit and Delete to your own messages, in a `QMenu`. Ask "Are you sure?" with [`Dialog`](https://quasar.dev/quasar-plugins/dialog).
- [ ] Show "edited". Change or remove a message on `chat.updated` and `chat.deleted`.
- [ ] Load the chat badge and the chat list again on `chat.deleted`.
- [ ] Show "<user> is typing…" under the messages. Hide it after 5 seconds. Optional template (private repo): [typing.css](https://platform.zone01.gr/git/hmim/real-time-forum-typing-in-progress/src/branch/main/web/css/typing.css).

#### Done when
- [ ] Delete `backend/data/` for a clean seed. Start `go run -race .` in `backend/` and `npm run dev` in `frontend/`.
- [ ] Open two browsers on `http://localhost:5173`. Log in as `helen@test.com` / `password123` and as `kostas@test.com` / `password123`.
- [ ] As helen, open Chat, then the chat with kostas. Scroll up. Older messages load, 10 at a time.
- [ ] Send a message. It shows in the other browser at once.
- [ ] As helen, open Chat. lefteris is not in the list: they do not follow each other.
- [ ] Open a third browser as `lefteris@test.com` / `password123`. Open "Go study", Chat tab, in all three. Send a message. All three see it at once.
- [ ] Send an emoji. It shows in the other browsers.
- [ ] Log in as `kostas@test.com` in two tabs. From helen's browser, send kostas a message. The chat badge goes up in both tabs.
- [ ] Open the chat in one tab of kostas. The badge goes to 0 in both tabs.
- [ ] After all the checks, the backend log shows no `DATA RACE`.
- [ ] **Bonus, if done:** edit one of your messages. The other browser shows the new text and "edited".
- [ ] **Bonus, if done:** delete it after "Are you sure?". It goes away in the other browser.
- [ ] **Bonus, if done:** as kostas, type in the chat with helen. helen sees "typing…". It goes away when kostas stops.

### #12 — [social] Notifications

Users see their notifications on every page, apart from the chat messages.
- A bell in the header shows the unread count.
- New notifications arrive live.
- Follow requests, group invitations and join requests have Accept and Decline in the bell.
- Opening the bell marks every notification read, in every tab.

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/12`
- [ ] Commit each new file on its own, e.g. `feat(notifications): add notifications.go`. Shared files go in the commit they connect to. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `backend/internal/app/notifications.go`, `backend/internal/app/routes.go` (only the #12 spot)
- [ ] Add `GET /api/notifications` with `readPage(w, r, 20)`, newest first.
- [ ] Send with each item what the bell shows: the sender's name and avatar, and the group or event title.
- [ ] Add `POST /api/notifications/read`. It marks all of yours read, and answers `200` even when there are none.
- [ ] Then send `notifications.read` to every tab of the user, with `wsSendUser`. See [PRD 3.4](PRD.md#34-websocket).
- [ ] Add both routes under the `// #12 notifications` spot.

***

##### `backend/internal/app/groups.go` (only `groupsLeave`)
- [ ] In the leave transaction, delete your `group_event` notifications of that group. The bell never opens a group you left.
- [ ] After the commit, send `notifications.changed` to every tab of the user, with `wsSendUser`. The bell count updates at once.

***

##### `backend/internal/app/ws.go` (only `notifyRemove`)
- [ ] When `notifyRemove` deletes a row, send `notifications.changed` to every tab of that user. See [PRD 3.4](PRD.md#34-websocket).

***

##### `frontend/src/layouts/MainLayout.vue` (only the #12 spot)
- [ ] Add a bell with a [`QBadge`](https://quasar.dev/vue-components/badge) for the unread count to the [`QLayout`](https://quasar.dev/layout/layout) header. Guides: [Vue 3](https://vuejs.org/guide/introduction.html), [Pinia](https://pinia.vuejs.org/core-concepts/).
- [ ] Keep the bell apart from the chat badge. Keep its count in `session.unreadNotifications`.
- [ ] Load `GET /api/notifications` when the layout opens.
- [ ] Open a [`QMenu`](https://quasar.dev/vue-components/menu) with a [`QList`](https://quasar.dev/vue-components/list-and-list-items) of the notifications on click.
- [ ] Write one line per type:
  - `follow_request`: "<name> wants to follow you", with Accept and Decline.
  - `follow_accepted` (bonus of #8): "<name> accepted your follow request". A click opens the profile.
  - `group_invite`: "<name> invited you to <group>", with Accept and Decline.
  - `group_request`: "<name> wants to join <group>", with Accept and Decline.
  - `group_event`: "New event <event> in <group>". A click opens the group.
- [ ] Make Accept and Decline call the routes of #8 and #10. Then reload the list.
- [ ] Load the list again on a `404` too. `api.js` already shows the message with [`Notify`](https://quasar.dev/quasar-plugins/notify).
- [ ] Add a "Load more" button at the end. It loads the next 20.
- [ ] Call `POST /api/notifications/read` when the menu opens.
- [ ] Load the list again on `notification.new` and `notifications.changed`. Set the count to 0 on `notifications.read`.

#### Done when
- [ ] Log in as `lefteris@test.com` / `password123`. The bell shows 2: a follow request from kostas, and a new event.
- [ ] Open Feed, Groups, a group, Chat and a profile. The bell is on every page.
- [ ] In a second browser, log in as `kostas@test.com` / `password123`.
- [ ] As lefteris, accept the request of kostas in the bell. The item goes away.
- [ ] As lefteris, click Request to join on "Vue study". As kostas, the bell shows it at once. Accept it there.
- [ ] Log in as `helen@test.com` / `password123`. The bell shows the invitation to "Vue study". Accept it there.
- [ ] As helen, create an event in "Go study". kostas and lefteris get a bell item at once. helen does not.
- [ ] As lefteris, leave "Go study". The new event item of that group goes away from his bell, and the count goes down at once.
- [ ] Open kostas in two tabs. Open the bell in one. The count goes to 0 in both.
- [ ] Send kostas a chat message. The chat badge goes up. The bell does not.
- [ ] **#8 bonus, if done:** kostas sees "lefteris accepted your follow request" at once.

---

## M4 — Release

The audit passes on a lab PC. Version v1.0.0 is on Gitea.

| # | Issue | Slug | Labels | Needs | Days |
|---|---|---|---|---|---|
| 13 | Release | `release` | `docs` | #1–#12 | 2 |
| 14 | Security check | `security` | `backend` · `frontend` · `bonus` | #7, #8 | 1.5 |
| 15 | Group accepted notifications | `group-accepted` | `backend` · `frontend` · `bonus` | #12 | 1 |

4.5 person-days. M4 ends about day 15.5. #14 and #15 are bonus: #13 does not wait for them.

Audit parts: every question, again, on a lab PC. #14 is no audit part: it is our own extra. #15 adds to the audit bonus question on other notifications.

### #13 — [release] Release

The whole audit passes on a lab PC, and version v1.0.0 is on Gitea.
- The README audit steps work on a lab PC, with rootless Podman.
- Every audit question and every extra passes, with the three demo accounts.
- The team gets two boards: the Audit Board and the Xtras Board.
- `dev` goes into `main`, and `main` becomes the default branch.

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/13`
- [ ] Commit each file on its own, e.g. `docs(boards): add audit-board.html`. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `README.md`
- [ ] On a lab PC, clone `dev`. Run every audit step of the README, in order.
- [ ] Correct every command that differs on the lab PC. Keep the format that `README.md` has now. Optional template (private repo): [README.md](https://platform.zone01.gr/git/hmim/graphql/src/branch/main/README.md).
- [ ] Check the [Dockerfile](https://docs.docker.com/reference/dockerfile/), [Compose](https://docs.docker.com/compose/) and [podman compose](https://docs.podman.io/en/latest/markdown/podman-compose.1.html) docs when a step fails.

***

##### `docs/audit-walkthrough.md`
- [ ] Rewrite it for three browsers: helen, kostas and lefteris. Optional template (private repo): [audit-walkthrough.md](https://platform.zone01.gr/git/hmim/graphql/src/branch/main/docs/audit-walkthrough.md).
- [ ] Keep every question of [audit.md](resources/audit.md), in its order. Use the names the running app shows.
- [ ] Start from a clean seed: `docker compose down -v`, then `./scripts/docker.sh`.
- [ ] Register one new account, only for the register check.
- [ ] ST2 and B1 match the code: every migration file, and the GitHub flow of #7. A new email opens the register form. A known email links after one password login.

***

##### `docs/boards/audit-board.html`, `docs/boards/xtras-board.html`
- [ ] Make each board one standalone HTML file, with its CSS and JavaScript inside. Load nothing from the network.
- [ ] Write the instructions in Greek. Follow the board rules in the #13 row of [plan.md → Τα 15 issues](resources/plan.md#τα-15-issues).
- [ ] Copy every question of [audit.md](resources/audit.md) into the Audit Board, in English, word for word.
- [ ] Add every requirement of [intra.md](resources/intra.md) that no question covers.
- [ ] Put our extras in the Xtras Board: edit and delete, leaving a group, unread counts and errors.
- [ ] Add each bonus that was done: GitHub login, popups, comment pages, message edit and delete, typing.
- [ ] Add every ★ row of [edge-cases.md](resources/edge-cases.md) to the Xtras Board.
- [ ] Write the steps under each item: links, commands and logins to copy.
- [ ] Use only the three demo accounts, and one new account for the register check.
- [ ] Add a checkbox to each item. Keep the ticks in `localStorage`.
- [ ] Write each step while you run it on a lab PC. Every name then matches the app.

***

##### Board links (`README.md`, `docs/PRD.md`)
- [ ] Publish each board as a claude.ai artifact, with a share link. hmim does this step.
- [ ] In `README.md`, under "Audit on a lab PC", replace the `audit-walkthrough.md` link with both links.
- [ ] Check that the Documentation table of `README.md` opens both offline files.
- [ ] Add both links to `docs/PRD.md`: the table at the top, and acceptance checks 4 and 8.

***

##### On Gitea (only hmim)
- [ ] Merge this branch into `dev`, fast-forward only.
- [ ] Merge `dev` into `main`, fast-forward only.
- [ ] Set `main` as the default branch. Auditors clone the default branch.
- [ ] Create the release `v1.0.0` on `main`. Write its notes in the Gitea form. Optional template (private repo): [v1.0.0.md](https://platform.zone01.gr/git/hmim/graphql/src/branch/main/docs/releases/v1.0.0.md).

#### Done when
These checks come from [PRD 6 Acceptance](PRD.md#6-acceptance).
- [ ] On a lab PC, clone `main`. Run `./scripts/docker.sh`. Both containers start.
- [ ] `docker ps -a --size` shows `backend` and `frontend`, both with a size above zero.
- [ ] Open `http://localhost:3000`. The app opens.
- [ ] In `sqlite3`, `.tables` shows every table. `SELECT version, dirty FROM schema_migrations;` shows the number of the newest file in `backend/internal/db/migrations/sqlite`, and `0`.
- [ ] Every question of the Audit Board passes, with three browsers and the demo accounts.
- [ ] Every audit bonus we built can be shown.
- [ ] Every step of the Xtras Board passes.
- [ ] In `backend/`, `go test ./...`, `gofmt -l .` and `go vet ./...` pass.
- [ ] In `backend/`, run `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`. [govulncheck](https://go.dev/doc/tutorial/govulncheck) finds no vulnerability.
- [ ] In `frontend/`, run `npm audit --omit=dev`. [npm audit](https://docs.npmjs.com/cli/commands/npm-audit) finds no high or critical issue.
- [ ] The README and the docs match the finished project.
- [ ] The release `v1.0.0` is on Gitea, and `main` is the default branch.

### #14 — [release] Security check

We test the app against the [OWASP Top 10:2025](https://top10.owasp.org/2025/), and close the gaps we find.
- **Why:** the audit checks only a few security points: login, sessions, private profiles and chat. The app holds private posts, chats and profiles. We test it ourselves.
- **Most risks are already handled** in #1–#13. The table "Already covered" says where.
- **#1–#12 are merged now.** Only the `govulncheck` and `npm audit` row waits for #13.
- This issue proves each row with one check. It also closes five gaps: slow clients, missing security headers, endless wrong logins, missing log lines and floods of WebSocket messages.
- **Bonus, not required.** #13 does not wait for it. Finish it before #13 if you can.

#### Why many sessions need care
A user can have many sessions ([PRD Q3](PRD.md#10-decisions-and-open-questions)). Each browser keeps its own login for 7 days. This brings three risks:
- A stolen cookie works until it expires, or until the user logs out in that browser.
- A script can log in again and again, and fill the `sessions` table.
- A WebSocket tab stays open after its session ends, and keeps receiving messages.

| Risk | What we do | Issue |
|---|---|---|
| A stolen cookie | The cookie is `HttpOnly`. Each login makes a new random token. The session ends after 7 days, or at logout. | #3, #7 |
| A stolen cookie, after the owner changes the password | The password change ends the other sessions. | #8 |
| Too many sessions | At most 10 per user. The oldest ends first. | #3 |
| A tab that outlives its session | Logout closes the tabs of that session. A password change closes the tabs of the other sessions. A new login, the 11th login and the expiry close the tabs of the session that ends. | #6, #7, #8, #14 |
| A deleted account | `wsCloseUser` closes every tab of the user. | #6, #8 |

One risk stays. The app runs on plain HTTP, so the cookie has no `Secure` flag. Someone on the same network can read it. We accept this for the audit. On HTTPS, add `Secure`.

A second risk stays. A GitHub register is left open in a shared browser. Within 10 minutes, someone else registers there with that GitHub email. The new account then links to that GitHub. We accept this: it needs the same browser and that email.

#### Already covered
Each row is a risk and the issue that handles it. The category is the closest match in OWASP Top 10:2025.

| OWASP 2025 | Risk | What we do | Issue |
|---|---|---|---|
| A01 Broken Access Control | A user opens a private post or profile by its id | Every rule is in SQL: `visiblePost`, `canSeeProfile`, `isMember`. The Vue pages never decide. | #6, #8, #9, #10 |
| A01 Broken Access Control | A user writes to someone they may not, or fakes the sender | `canMessage` and `isMember` run on the server. The sender is the logged-in user, never a field of the message. | #6, #11 |
| A01 Broken Access Control | A user reads, edits or deletes a message that is not theirs | A private chat is read by the pair of sender and recipient in SQL. A group chat needs `isMember`. A hidden message gives `404`. Only the sender edits or deletes, else `403`. | #11 |
| A01 Broken Access Control | A user reads or marks the notifications of another user | The user comes only from the session. No user id is in the URL. | #12 |
| A01 Broken Access Control | Another website opens our WebSocket | The login is checked before the upgrade. `CheckOrigin` allows the same host and, from #16, `APP_ORIGINS`. | #6, #16 |
| A02 Security Misconfiguration | The backend runs as root, or serves the database | The backend runs as user `10001`. The database is in `/data`, away from the web files. Only Caddy has a published port. | #1, #2 |
| A02 Security Misconfiguration | The database or the uploads reach git | `.gitignore` covers `/backend/data/` and `uploads/`. | #1 |
| A03 Software Supply Chain Failures | A bad package runs code at install, or has a known hole | `npm ci --ignore-scripts`. `go.sum` and `package-lock.json` pin the versions. `govulncheck` and `npm audit` run in #13. | #1, #13 |
| A04 Cryptographic Failures | A weak password hash, or a guessable token | bcrypt for passwords. `uuid.NewString()` for tokens. | #3, #7 |
| A05 Injection | SQL injection | Every value is a `?` in SQL. | every backend issue |
| A05 Injection | A script in a post, name or message (XSS) | `{{ }}` in Vue, never `v-html`. #9 tests it with a `<script>` post. | #9 |
| A06 Insecure Design | A fake image, a huge file or a huge body | The file type comes from its content. Random UUID name. `nosniff`. A login to read it. 10 MB image, 1 MB JSON. | #3 |
| A06 Insecure Design | A huge WebSocket message | `SetReadLimit` of 16 KB on each tab. | #6 |
| A07 Authentication Failures | Find out which emails exist | One message for a wrong password and an unknown email. One bcrypt compare in both cases. | #7 |
| A07 Authentication Failures | A session that stays after logout or expiry | `sessionDelete` removes the row. `requireLogin` refuses an expired row. | #3, #7 |
| A10 Mishandling of Exceptional Conditions | A panic or a database error shows details, or lets a request through | `recoverPanic`. "Something went wrong." The rules return `false` on a database error. | #3, #6 |

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/14`
- [ ] Commit each file on its own, e.g. `fix(server): set ReadHeaderTimeout`. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `backend/server.go`
- [ ] Set `ReadHeaderTimeout` to 10 seconds on the `http.Server`. A client that sends its headers slowly is cut off. See [http.Server](https://pkg.go.dev/net/http#Server).

***

##### `frontend/Caddyfile`
- [ ] Add a [`header`](https://caddyserver.com/docs/caddyfile/directives/header) block for every answer: `X-Content-Type-Options nosniff`, `X-Frame-Options DENY` and `Referrer-Policy same-origin`.
- [ ] Add a `Content-Security-Policy` that allows only our own files. Build the app and open every page. Fix each error that the browser console shows.
- [ ] Optional: run Caddy as a user that is not root. Skip it if it breaks the run on a lab PC.

***

##### `backend/internal/app/auth.go`, `backend/internal/app/ws.go`, `backend/internal/app/http.go` (only `sessionCreate`), `docs/PRD.md`, `docs/resources/edge-cases.md`
- [ ] Limit the failed logins: 5 for one email from one address in 15 minutes. Then answer `429` with a `Retry-After` header. Keep the count in memory, with a mutex. See the [OWASP Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html).
- [ ] Take the address from `X-Forwarded-For`. Caddy sets it. `r.RemoteAddr` is the address of Caddy, the same for every user. A header that the client sends must not change the result.
- [ ] Add `429` to the table of [PRD 3.3](PRD.md#33-errors).
- [ ] Log one line for each failed login: the time, the address and the email. Never the password. See the [OWASP Logging Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html).
- [ ] In `sessionCreate`, call `wsCloseSession` for each session it deletes: the old one of this browser and the oldest ones. Call it after the commit.
- [ ] In the writer of `wsServe`, check the session at each ping. When it has expired, close the socket with code `4001`.
- [ ] Limit each tab to 20 messages in 10 seconds. Drop each extra message and send the error "Too many messages." to that tab. Keep the count on the `wsClient`. See the [OWASP WebSocket Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/WebSocket_Security_Cheat_Sheet.html).
- [ ] Add one ★ row to [edge-cases.md](resources/edge-cases.md) for the `429`, one for the headers and one for the message limit. #13 copies every ★ row to the Xtras Board.

#### Done when
Start from a clean seed: `docker compose down -v`, then `./scripts/docker.sh`.
- [ ] `docker logs backend` shows no error.
- [ ] Run `docker exec backend id -u`. You see `10001`.
- [ ] With only the containers running, run `curl -i http://localhost:8080/api/health`. It fails. Only Caddy has a port.
- [ ] Run `curl -I http://localhost:3000/`. You see `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy` and `Content-Security-Policy`.
- [ ] Log in as helen at `http://localhost:3000`. Open Feed, Groups, a group, Chat, the emoji menu of a chat, the notification bell and a profile. The console shows no CSP error.
- [ ] In DevTools, Network, WS: the chat socket shows `101`. Our own origin passes the check through Caddy.
- [ ] In DevTools, Application, Cookies: `sn_session` shows `HttpOnly` and `SameSite` `Lax`.
- [ ] Copy the `sn_session` value. Run `curl -i -H "Cookie: sn_session=<value>" -H "Origin: http://evil.example" -H "Connection: Upgrade" -H "Upgrade: websocket" -H "Sec-WebSocket-Version: 13" -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" http://localhost:3000/ws`. You see `403`.
- [ ] In the console of the open app, run `const w = new WebSocket('ws://localhost:3000/ws'); w.onclose = e => console.log(e.code); w.onopen = () => w.send('x'.repeat(20000))`. You see `1009`.
- [ ] Log in as lefteris. Call `GET /api/posts/3/comments` and `GET /api/users/2/posts` with his cookie. Both give `404`.
- [ ] As lefteris, call `GET /api/chats/groups/2/messages` and `PUT /api/messages/1` with `{"content":"x"}`. Both give `404`: he is not in group 2, and message 1 is between helen and kostas.
- [ ] Run `for i in $(seq 11); do curl -s -o /dev/null -X POST http://localhost:3000/api/login -H 'Content-Type: application/json' -d '{"email":"helen@test.com","password":"password123"}'; done`. Then run `docker exec backend sqlite3 /data/social-network.db "SELECT COUNT(*) FROM sessions WHERE user_id = 1;"`. You see `10`. The open tab of helen opens `/login` at once.
- [ ] Log in as helen in the browser again. Run `docker exec backend sqlite3 /data/social-network.db "UPDATE sessions SET expires_at = '2000-01-01 00:00:00' WHERE user_id = 1;"`. Within one minute, the tab opens `/login` without a refresh.
- [ ] Log in as helen again. In the console, run `const t = new WebSocket('ws://localhost:3000/ws'); t.onmessage = e => console.log(e.data); t.onopen = () => { for (let i = 0; i < 25; i++) t.send(JSON.stringify({ type: 'typing', data: { to: 2, active: true } })) }`. You see "Too many messages." 5 times. The socket stays open.
- [ ] Run `for i in $(seq 6); do curl -s -o /dev/null -w '%{http_code}\n' -X POST http://localhost:3000/api/login -H 'Content-Type: application/json' -d '{"email":"kostas@test.com","password":"wrong"}'; done`. You see `401` five times, then `429`. Run `docker compose restart backend` after it.
- [ ] Run the same loop again, with `-H 'X-Forwarded-For: 1.2.3.4'` added. The sixth answer is still `429`. Run `docker compose restart backend` after it.
- [ ] `docker logs backend` shows one line for each wrong login and for the refused WebSocket. No line has a password.
- [ ] Run the `govulncheck` and `npm audit` checks of #13 now. Fix each finding, or write in the PR why not.

#### Sources
- [OWASP Top 10:2025](https://top10.owasp.org/2025/): the risk names in the tables. It also lists an unsafe file upload under [A06 Insecure Design](https://top10.owasp.org/2025/A06_2025-Insecure_Design/).
- [OWASP ASVS 4.0.3, V3 Session management](https://github.com/OWASP/ASVS/blob/v4.0.3/4.0/en/0x12-V3-Session-management.md): V3.3.3 asks to offer an end to the other sessions after a password change. We always end them.
- [Caddy `reverse_proxy`](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy): Caddy passes the `Host` header on unchanged and sets `X-Forwarded-For`. The origin check and the login limit rely on this.
- OWASP cheat sheets: [Authentication](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html), [Logging](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html), [Session Management](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html) and [WebSocket Security](https://cheatsheetseries.owasp.org/cheatsheets/WebSocket_Security_Cheat_Sheet.html).

### #15 — [release] Group accepted notifications

Users learn when their group invitation or join request is accepted, like `follow_accepted` of #8.
- The members who invited you see "<name> accepted your invitation to <group>".
- The user who asked to join sees "<name> accepted your request to join <group>".
- A click opens the group. A decline sends nothing, as with follow requests.
- **Bonus, not required.** #13 does not wait for it. It adds to the audit bonus question "+Is there other notification apart from the ones explicit on the subject?".

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/15`
- [ ] Commit each new file on its own, e.g. `feat(notifications): add 000008_group_accepted_notifications`. Shared files go in the commit they connect to. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `backend/internal/db/migrations/sqlite/000008_group_accepted_notifications.up.sql`, `.down.sql`
- [ ] Add `group_invite_accepted` and `group_request_accepted` to the `CHECK` on `notifications.type`.
- [ ] SQLite cannot change a `CHECK`. Create a new table, copy the rows, drop the old table, and rename the new one. See [SQLite ALTER TABLE, "Making Other Kinds Of Table Schema Changes"](https://www.sqlite.org/lang_altertable.html#otheralter).
- [ ] Keep every column, default and foreign key of `000002` as it is.
- [ ] In the down file, delete the rows of the two new types first. Then build the old table again.

***

##### `backend/internal/app/groups.go` (only `groupsInvitation`, `groupsRequest`, `groupsDelete` and `groupsLeave`)
- [ ] In `groupsInvitation`, on accept: read the senders of your `group_invite` items of that group, before `notifyRemove`. Any member can invite, so there can be more than one.
- [ ] Call `notify(<sender>, "group_invite_accepted", me, groupID)` for each sender.
- [ ] In `groupsRequest`, on accept: call `notify(userID, "group_request_accepted", me, groupID)`.
- [ ] In `groupsDelete`, delete the items of the two new types of that group too.
- [ ] In `groupsLeave`, delete your items of the two new types of that group too. The bell never opens a group you left.

***

##### `backend/internal/app/notifications.go`
- [ ] Join the group for the two new types too, as for `group_invite` and `group_request`.

***

##### `frontend/src/layouts/MainLayout.vue` (only the bell)
- [ ] Write one line per new type. A click opens the group.
  - `group_invite_accepted`: "<name> accepted your invitation to <group>".
  - `group_request_accepted`: "<name> accepted your request to join <group>".

#### Done when
Start from a clean seed: `docker compose down -v`, then `./scripts/docker.sh`.
- [ ] Run `docker exec backend sqlite3 /data/social-network.db "SELECT version, dirty FROM schema_migrations;"`. You see `8|0`.
- [ ] Log in as `kostas@test.com` / `password123`. In a second browser, log in as `helen@test.com` / `password123`.
- [ ] As helen, accept the invitation to "Vue study" in the bell. kostas sees "helen accepted your invitation to Vue study" at once. A click opens the group.
- [ ] In a third browser, log in as `lefteris@test.com` / `password123`. Click Request to join on "Vue study". As kostas, accept it. lefteris sees "kostas accepted your request to join Vue study" at once.
- [ ] As lefteris, leave "Vue study". His accepted item goes away from his bell at once.
- [ ] As kostas, delete "Vue study". His accepted item goes away from his bell.
- [ ] In `backend/`, `go test ./...` passes.

---

## M5 — Desktop support

The server side of the desktop app. Not part of the audit: the audit uses only the website.

| # | Issue | Slug | Labels | Needs | Days |
|---|---|---|---|---|---|
| 16 | Desktop access | `desktop-access` | `backend` · `bonus` · `desktop support` | #6, #7, #8 | 1.5 |
| 17 | Presence | `presence` | `backend` · `bonus` · `desktop support` | #6, #8 | 1 |

2.5 person-days. M5 ends about day 18. #13 does not wait for M5.

Audit parts: none. The desktop app lives in its own repo, `social-network-cross-platform-appimage`. Its PRD rows D01, D02, D04, D11 and D15 explain the choices. The website works as before.

### #16 — [desktop] Desktop access

The desktop app logs in, calls the API and opens `/ws`, like the website.
- The app keeps the session token. It sends it as `Authorization: Bearer <token>`.
- The pages of the app come from the origin `app://social-network`.
- **Bonus, not required.** Not part of the audit. #13 does not wait for it.
- This issue adds CORS (Cross-Origin Resource Sharing) code for an allow list. It is the only exception to "no CORS code" of the PRD.

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/16`
- [ ] Commit each new file on its own, e.g. `feat(desktop-access): add origins.go`. Shared files go in the commit they connect to. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `backend/internal/app/http.go` (only the session code)
- [ ] Add `sessionToken(r)`. It returns the value of the cookie `sn_session`.
- [ ] Without the cookie, it returns the token of `Authorization: Bearer <token>`.
- [ ] An empty value counts as no token. Then it returns `""`.
- [ ] `requireLogin`, `sessionCreate` and `sessionDelete` call `sessionToken`. They never read the cookie themselves.
- [ ] A wrong or expired Bearer token gives `401` "Login required.", as the cookie does.

***

##### `backend/internal/app/auth.go`, `users.go`, `ws.go` (only `authLogout`, `usersPassword`, `wsServe`)
- [ ] `authLogout`, `usersPassword` and `wsServe` call `sessionToken` too.
- [ ] Before, `usersPassword` gave `401` to a request with only the Bearer header.
- [ ] `usersDelete` needs no change. It reads the user from the context.
- [ ] Run `grep -n "r.Cookie(sessionCookieName)" backend/internal/app/*.go`. You see only `sessionToken`.

***

##### `backend/internal/app/origins.go` (new)
- [ ] Read `APP_ORIGINS` once, at start. It is a comma list. Trim the spaces.
- [ ] Empty or not set: the list is `app://social-network`. A set value replaces this default.
- [ ] Add `originAllowed(r)`. It is true in 3 cases:
  - the request has no `Origin` header;
  - the host of `Origin` equals `r.Host` (the website, through Caddy);
  - `Origin` is in the list.
- [ ] Add `withCORS(next)`. It wraps the whole mux, so it runs before `requireLogin` and before the method match.
  - Origin not allowed: `403` JSON "Origin not allowed.", for every route.
  - Origin in the list: set `Access-Control-Allow-Origin: <origin>` and `Vary: Origin` on every answer.
  - `OPTIONS` with an origin in the list: `204`, no body.
  - The `204` also sets `Access-Control-Allow-Methods: GET, POST, PUT, DELETE`.
  - The `204` also sets `Access-Control-Allow-Headers: Authorization, Content-Type`.
- [ ] Never answer `Access-Control-Allow-Origin: *`.
- [ ] Never set `Access-Control-Allow-Credentials`. The app sends the Bearer header, not the cookie.

***

##### `backend/internal/app/ws.go` (only `wsUpgrader`), `routes.go`
- [ ] Set `CheckOrigin` of `wsUpgrader` to `originAllowed`. Never a function that always returns `true`.
- [ ] Update the comment above `wsUpgrader`: same host, or an origin in `APP_ORIGINS`.
- [ ] `Routes()` returns `recoverPanic(withCORS(mux))`.

***

##### `compose.yaml`, `.env.example`
- [ ] In `compose.yaml`, the `backend` environment gets `APP_ORIGINS: ${APP_ORIGINS:-}`.
- [ ] In `.env.example`, add `APP_ORIGINS=` with a comment.
- [ ] The comment says: empty means `app://social-network`. In development, use `app://social-network,http://localhost:5173`.

***

##### `docs/resources/edge-cases.md`
- [ ] Rows "Connect from another origin" and "The WebSocket from another site": same host or `APP_ORIGINS`.
- [ ] Add rows for a wrong Bearer token (`401`) and an `OPTIONS` from another origin (`403`).

***

##### Tests (`backend/internal/app/origins_test.go`)

| Case | Result |
|---|---|
| `GET /api/me` with a valid Bearer token | `200` |
| `GET /api/me` with a wrong or expired Bearer token | `401` |
| A cookie and a Bearer header | The cookie wins |
| `OPTIONS /api/me` with `Origin: app://social-network` | `204` and the 3 `Access-Control-Allow-*` headers |
| `OPTIONS /api/me` with `Origin: http://evil.example` | `403` |
| `GET /api/health` with `Origin` of the same host | `200`, no `Access-Control-Allow-Origin` |
| `APP_ORIGINS=" a://x , b://y "` | Both are allowed. `app://social-network` is not. |

#### Done when
Start with `./scripts/docker.sh`. Log in on the website. In DevTools, copy the `sn_session` value.
- [ ] `curl -i -H "Authorization: Bearer <value>" http://localhost:3000/api/me` gives `200`.
- [ ] The same call with a wrong token gives `401`.
- [ ] `curl -i -X OPTIONS -H "Origin: app://social-network" http://localhost:3000/api/me` gives `204` and `Access-Control-Allow-Origin: app://social-network`.
- [ ] The same call with `Origin: http://evil.example` gives `403`.
- [ ] Change the password with only the Bearer header: `200`.
- [ ] `curl -i -X POST -H "Authorization: Bearer <value>" http://localhost:3000/api/logout` gives `200`. Then the `/api/me` call with that token gives `401`.
- [ ] The WebSocket check of #14 with `Origin: http://evil.example` still gives `403`.
- [ ] Put `APP_ORIGINS=http://localhost:5173` in `.env` and restart. `OPTIONS` with that origin gives `204`. With `app://social-network` it gives `403`.
- [ ] The website works as before: login, GitHub login, feed, chat, the bell and logout.
- [ ] In `backend/`, `go test ./...` passes.

### #17 — [desktop] Presence

The hub tells each user who is online, among the users they may message.
- The rule is `canMessage`: an accepted follow, either way. One way is enough.
- The desktop app shows it. The website ignores these events: `dispatchLocal` in `src/api.js` runs only registered handlers.
- **Bonus, not required.** Not part of the audit. #13 does not wait for it.

| Event | Data | To whom | When |
|---|---|---|---|
| `presence.list` | `{"user_ids": [2, 5]}` | The new tab only | On connect |
| `presence.online` | `{"user_id": 2}` | Every tab of each online user with `canMessage` | The first tab of user 2 opens |
| `presence.offline` | `{"user_id": 2}` | Every tab of each online user with `canMessage` | The last tab of user 2 closes |
| `presence.list` | as above | Every tab of both users | A follow becomes `accepted`, or an `accepted` follow is removed |

#### To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/17`
- [ ] Commit each new file on its own, e.g. `feat(presence): add presence.go`. Shared files go in the commit they connect to. Format: [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

***

##### `backend/internal/app/presence.go` (new), `ws.go` (only `wsServe` and `remove`)
- [ ] Add `presenceOnline()`: the ids of the users with at least one open tab.
- [ ] Add `presencePeers(userID)`: the online users with `canMessage(userID, id)`.
- [ ] Never call `canMessage` while you hold `wsMu`. It reads the database.
- [ ] Lock `presenceMu` around each presence step: a tab opens, a tab closes, `presenceRefresh`. Lock it before `wsMu`.
- [ ] In `wsServe`, under `wsMu`: note whether this is the first tab of the user.
- [ ] After the unlock, send `presence.list` to the new tab. An empty list is `[]`, never `null`.
- [ ] For the first tab, also send `presence.online` to `presencePeers(userID)`.
- [ ] In `remove`, under `wsMu`: note whether this was the last tab. After the unlock, send `presence.offline` to `presencePeers(userID)`.
- [ ] Add `presenceRefresh(a, b)`. It sends a new `presence.list` to every tab of `a` and of `b`.

***

##### `backend/internal/app/follow.go` (only `followCreate`, `followRequest`, `followDelete`)
- [ ] `followCreate`: when the status is `accepted` (a public profile), call `presenceRefresh(me, userID)`.
- [ ] `followRequest`: on accept, call `presenceRefresh(me, userID)`. A decline changes nothing.
- [ ] `followDelete`: when the deleted row was `accepted`, call `presenceRefresh(me, userID)`. A pending row changes nothing.
- [ ] Call it after the commit, never inside the transaction.

***

##### `backend/internal/app/users.go` (only `usersDelete`)
- [ ] The delete removes the follows. After it, `presencePeers` finds nobody.
- [ ] So call `presencePeers(me)` before the `DELETE`.
- [ ] After `wsCloseUser`, send `presence.offline` to those users.

***

##### Tests (`backend/internal/app/presence_test.go`)

| Case | Result |
|---|---|
| A follows B. B connects | A gets `presence.online` with B. B gets `presence.list` with A. |
| B opens a second tab | A gets nothing new |
| B closes one of two tabs | A gets nothing |
| B closes the last tab | A gets `presence.offline` with B |
| C has no follow with B. B connects | C gets nothing about B |
| A has a pending follow to B | Neither sees the other |
| A unfollows B | Both get a new `presence.list` without the other |
| B deletes the account | A gets `presence.offline` with B |

#### Done when
Start from a clean seed: `docker compose down -v`, then `./scripts/docker.sh`.
The seed has helen (id 1) and kostas (id 2) following each other. kostas has a pending follow to lefteris (id 3). helen and lefteris have no follow.
Watch the messages in DevTools, Network, WS, Messages.
- [ ] Log in as `helen@test.com` / `password123`. In a second browser, log in as `kostas@test.com`. helen gets `presence.online` with id 2. The `presence.list` of kostas holds 1.
- [ ] In a third browser, log in as `lefteris@test.com`. His `presence.list` is `[]`. helen and kostas get nothing about him: the follow is only pending.
- [ ] As lefteris, accept the follow request of kostas in the bell. kostas and lefteris both get a `presence.list` with the other. helen gets nothing.
- [ ] lefteris opens a second tab: kostas gets nothing new.
- [ ] lefteris closes both tabs: kostas gets `presence.offline` with id 3 after the last one. helen gets nothing.
- [ ] lefteris opens a tab again: its `presence.list` holds 2.
- [ ] As kostas, unfollow lefteris. Both get a new `presence.list` without the other.
- [ ] As kostas, follow lefteris again. As lefteris, accept. Both get a `presence.list` with the other.
- [ ] As lefteris, delete the account. kostas gets `presence.offline` with id 3. helen gets nothing.
- [ ] Reset the demo data: `docker compose down -v`, then `./scripts/docker.sh`.
- [ ] The website works as before.
- [ ] In `backend/`, `go test ./...` passes.
