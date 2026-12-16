# Product Requirements — social-network

What we build, what it must do to pass the audit, and what we do not build.

> **In short**
>
> - A small Facebook: profiles, followers, posts, groups, events, notifications and chat.
> - Go, SQLite and WebSockets on the server. Vue 3 and Quasar 2 in the browser.
> - Done = the whole audit passes on a lab PC, from a fresh clone, with Docker.

| | |
|---|---|
| **Project** | 01-edu `social-network` (mandatory): [`intra.md`](resources/intra.md) |
| **Audit** | [`audit.md`](resources/audit.md). Team boards, made in #13 as standalone HTML with shared online links: [**Audit Board**](https://claude.ai/artifact/9iBuwaKouwA8rkxN7Enu55) (every audit question) and [**Xtras Board**](https://claude.ai/artifact/2naZd5wY2jAVzcc8B1dvQK) (our extras and the ★ edge cases). The offline files are in `docs/boards/`. |
| **Plan** | [`plan.md`](resources/plan.md), in Greek, with file tree and issues |
| **Team** | `hmim` (lead and review), `kchatzian`, `ksokos`, `ltzokas` |
| **Stack** | Go 1.22+ · SQLite (`mattn/go-sqlite3`) · golang-migrate · `gorilla/websocket` · bcrypt · Vue 3 · Quasar 2 · Pinia · Caddy · Docker |
| **Status** | Tracked in the Gitea issues and milestones|


---

## 1. Problem

We need a social network that a person can use in the browser.

- Users **register and log in** first.
- Users **follow** each other. A private profile needs an accepted request.
- Users write **posts and comments**, with images. Each post has a privacy level.
- Users join **groups** and answer to **events**.
- Users **chat** in real time, one to one and in group rooms.
- Users get **notifications** on every page.
- Users **edit and delete** their own posts, comments and account. Messages too, as a bonus.
- The app runs as **two Docker containers**: backend and frontend.

## 2. Users

| User | Wants to |
|---|---|
| **Guest** | Register. Log in. |
| **Member** | Follow people. Post and comment. Join and leave groups. Chat. Read notifications. Choose a public or private profile. Edit and delete their own posts, comments and account, and their messages as a bonus. |
| **Auditor** | Clone the repo. Run one script. Open two or three browsers. Walk through the audit. |

The auditor is a real user. Most requirements below are things the auditor checks.

---

## 3. System contract

### 3.1 Running it

| Item | Value |
|---|---|
| Needs | Docker with Compose. On a lab PC, `docker` is rootless Podman. |
| Start | `./scripts/docker.sh` |
| URL | http://localhost:3000 |
| Stop | `docker compose down`. Add `-v` to delete the database. |
| Dev, no Docker | `cd backend && go run .` and `cd frontend && npm install && npm run dev`. Open http://localhost:5173. |
| Database | `/data/social-network.db` in a named volume. Images in `/data/uploads`. |
| Settings | `PORT` (default 8080) and `DATA_DIR`. `DATA_DIR` is `data` with `go run .`, and `/data` in Docker. `APP_ORIGINS`: the origins of the desktop app, a comma list, default `app://social-network` (#16). |
| Demo users | `helen@test.com`, `kostas@test.com`, `lefteris@test.com`. Password `password123`. |
| Secrets | In `.env` for the OAuth login. Copy `.env.example`. Never commit `.env`. |
| Checks | `gofmt -l .`, `go vet ./...` and `go test ./...` |

Only the Caddy container opens a port (3000). The Go server and the database stay inside.

### 3.2 HTTP routes

All routes start with `/api` and use JSON. Image forms use `multipart/form-data`.
Every route except register, login, health and the OAuth routes needs a login. If not, the answer is `401`.
The login is the cookie `sn_session`. The desktop app sends the same token as `Authorization: Bearer <token>` (#16).
A request with an `Origin` outside the same host and outside `APP_ORIGINS` gets `403` (#16).
Errors have a correct status code and a JSON body. See 3.3.
Long lists load in pages: `?before=<id>&limit=<n>`. The feed loads 20 posts at a time. Chat history loads 10 messages at a time.

| Method | Path | Purpose | Issue |
|---|---|---|---|
| GET | `/api/health` | The server is alive | #1 |
| GET | `/api/images/{name}` | Show an uploaded image | #3 |
| POST | `/api/register` | Create an account | #7 |
| POST | `/api/login` | Log in with email and password | #7 |
| POST | `/api/logout` | End this session | #7 |
| GET | `/api/me` | The logged-in user | #7 |
| GET | `/api/auth/{github or google}` | Start the OAuth login (bonus), and its callback | #7 |
| GET | `/api/users` | The list of users | #8 |
| GET | `/api/users/{id}` | A profile | #8 |
| PUT | `/api/me/privacy` | Make my profile public or private | #8 |
| PUT | `/api/me` | Edit my account details | #8 |
| PUT | `/api/me/password` | Change my password. Needs the current one. | #8 |
| DELETE | `/api/me` | Delete my account. Needs the password. | #8 |
| POST, DELETE | `/api/users/{id}/follow` | Follow, or unfollow | #8 |
| POST | `/api/follow-requests/{userId}/accept` or `/decline` | Answer a follow request | #8 |
| GET | `/api/users/{id}/followers`, `/following` | The two lists | #8 |
| GET | `/api/feed` | The feed | #9 |
| POST | `/api/posts` | Create a post | #9 |
| GET | `/api/users/{id}/posts` | The posts of one user | #9 |
| GET, POST | `/api/groups/{id}/posts` | The posts of a group | #9 |
| GET, POST | `/api/posts/{id}/comments` | Read or add comments | #9 |
| PUT, DELETE | `/api/posts/{id}` | Edit or delete my post | #9 |
| PUT, DELETE | `/api/comments/{id}` | Edit or delete my comment | #9 |
| GET, POST | `/api/groups` | Browse all groups, or create one | #10 |
| GET | `/api/groups/{id}` | One group | #10 |
| POST | `/api/groups/{id}/invite` | Invite a user | #10 |
| POST | `/api/groups/{id}/invitation/accept` or `/decline` | Answer an invitation | #10 |
| POST | `/api/groups/{id}/join` | Ask to join | #10 |
| POST | `/api/groups/{id}/requests/{userId}/accept` or `/decline` | The creator answers a request | #10 |
| GET, POST | `/api/groups/{id}/events` | Read or create events | #10 |
| PUT | `/api/events/{id}/response` | Going or not going | #10 |
| DELETE | `/api/groups/{id}` | The creator deletes the group and everything in it | #10 |
| POST | `/api/groups/{id}/leave` | A member leaves. The creator cannot (`403`): the creator deletes the group instead. | #10 |
| GET | `/api/chats` | The chat list, newest first, with the unread count of each chat | #11 |
| GET | `/api/chats/users/{id}/messages` | Old private messages | #11 |
| GET | `/api/chats/groups/{id}/messages` | Old group messages | #11 |
| POST | `/api/chats/users/{id}/read`, `/api/chats/groups/{id}/read` | Mark a chat as read | #11 |
| PUT, DELETE | `/api/messages/{id}` | Edit or delete my message, private or group (bonus) | #11 |
| GET | `/api/notifications` | My notifications | #12 |
| POST | `/api/notifications/read` | Mark them as read | #12 |
| OPTIONS | every `/api` path | CORS preflight of the desktop app. `204` for an origin in `APP_ORIGINS`, else `403`. | #16 |

Each issue makes its own endpoints final. The review checks them.

Edit and delete rules:

- Only the owner can do it: the author of a post or comment, the sender of a message, the owner of an account.
- Error `403` if you can see it but it is not yours. Error `404` if it does not exist or you cannot see it.
- An edit saves `edited_at`. The page shows "edited".
- Deleting a post also deletes its comments, its image files and its notifications.
- Deleting an account deletes everything the user made, and the groups the user created. This needs no extra code: `groups.creator_id` has `ON DELETE CASCADE`. The confirm popup names those groups.
- Deleting a group (creator only) deletes its members, posts, comments, events, messages, notifications and image files. Leaving a group (any other member) deletes only the membership and that user's event answers. Posts, comments and messages stay.
- Every delete asks "Are you sure?" first.

### 3.3 Errors

Every error is JSON:

```json
{"error": "Check the form.", "fields": {"email": "Already used."}}
```

- `error` is a short message for the user. It is always there.
- `fields` is optional. It names the wrong form fields. Only `400`, `409`, `413` and `415` use it.

| Status | When |
|---|---|
| `400` | Bad input. `fields` says which. A wrong current password on a password change is also `400`, on the field `current_password`. |
| `401` | Not logged in. Also a wrong or expired Bearer token. Also a wrong email or password at login, with one message for both. |
| `403` | You can see it, but it is not yours. Also an `Origin` outside the same host and outside `APP_ORIGINS` (#16). |
| `404` | It does not exist, or you cannot see it. Also an unknown `/api` path. |
| `405` | Wrong method for this path. |
| `409` | It already exists, such as an email in use. |
| `413` | The body or the file is too big. Limits: 1 MB of JSON, 10 MB for an image. |
| `415` | The image is not JPEG, PNG or GIF. |
| `429` | Too many login attempts. After five failed attempts for the same normalized email and client IP within a 15-minute window, the next attempt is refused with a `Retry-After` header. Concurrent attempts or limiter capacity can also cause a temporary `429`. |
| `500` | A bug on the server. The user sees "Something went wrong." The details go only to the log. |

Shared helpers in `internal/app/http.go` (#3):

| Helper | Job |
|---|---|
| `writeJSON` | Send a JSON answer. |
| `writeError` | Send an error in the shape above. |
| `requireLogin` | Check the session. Answer `401` if there is none. |
| `recoverPanic` | Catch a Go panic. Answer `500` with the safe message. |
| `notFound` | Answer an unknown `/api` path with a JSON `404`. |

In the browser (`frontend/src/api.js`, #4):

- A `401` clears the session and opens the login page. The login form itself shows its `401` as a message.
- Form errors from `fields` appear under the matching box.
- Other errors appear as a `Notify` message.
- If an action over the WebSocket fails, the server sends an `error` message. The page shows it with `Notify`.

### 3.4 WebSocket

One connection per browser tab, at `/ws`. The server checks the login when the tab connects.
It also checks the origin: the same host, or an origin in `APP_ORIGINS` (#16).
Every message is `{"type": "...", "data": {...}}`.

| Type | Direction | Data | Issue |
|---|---|---|---|
| `error` | server → browser | `message` | #6 |
| `notification.new` | server → browser | the new notification | #6 |
| `notifications.read` | server → browser | none: every notification of the user is read | #12 |
| `notifications.changed` | server → browser | none: some notifications of the user were deleted. The bell loads again. | #12 |
| `chat.send` | browser → server | `to` or `group_id`, `content` | #11 |
| `chat.message` | server → browser | the saved message | #11 |
| `chat.updated` | server → browser | the message after an edit (bonus) | #11 |
| `chat.deleted` | server → browser | the message `id` and its chat (bonus) | #11 |
| `chat.read` | server → browser | the chat that was read: `peer_id` or `group_id` | #11 |
| `typing` | browser → server | `to`, `active` | #11 |
| `typing` | server → browser | `from`, `nickname`, `active` | #11 |
| `presence.list` | server → app | `user_ids`: the online users with `canMessage` | #17 |
| `presence.online` | server → app | `user_id`: the first tab of that user opened | #17 |
| `presence.offline` | server → app | `user_id`: the last tab of that user closed | #17 |

`chat.read` goes only to the reader's own tabs. It clears the unread count in each one.

The presence events go only to users with `canMessage`: an accepted follow, either way. A new tab gets `presence.list`. Both users get it again when a follow is accepted or removed. The website ignores the presence events. The desktop app uses them.

`socket.open` is not a server message. `api.js` emits it in the browser on each socket open.

### 3.5 Who sees what

The Go server checks every row. The Vue pages do not decide. All checks live in `rules.go`.
A follower is a request that was **accepted**. A pending request does not count.

| What | Who sees it |
|---|---|
| Public profile | Every logged-in user |
| Private profile | The owner and the followers. Others see only name, avatar and a follow button. |
| Public post | Every logged-in user |
| Almost private post | The author and the followers |
| Private post | The author and the followers the author chose |
| Comments | Everyone who sees the post |
| Post and comment images | Everyone who sees the post |
| Avatars | Every logged-in user |
| Posts, comments, events and chat of a group | Members only |
| List of all groups | Every logged-in user |
| Private message | Allowed if one user follows the other |
| Edit or delete | Only the owner: post or comment author, message sender, account owner |
| Delete a group | Only the creator |

### 3.6 Data

SQLite, one file. The tables come from 4 migrations. A fifth migration adds the demo data (bonus). A sixth adds `users.github_id` for the GitHub login (bonus).
Migrations are inside the binary (`go:embed`) and run at every start. We never edit a migration that is in `dev`. We add a new one.

| Migration | Tables | Main fields |
|---|---|---|
| `000001_create_accounts_tables` | `users` | `email` (unique), `password_hash` (bcrypt), `first_name`, `last_name`, `date_of_birth`, `avatar`, `nickname`, `about_me`, `is_public` |
| | `sessions` | `token` (cookie value), `user_id`, `expires_at`. Many per user, at most 10. |
| `000002_create_social_tables` | `follows` | `follower_id`, `followed_id`, `status` (`pending` or `accepted`) |
| | `notifications` | `user_id`, `type`, `from_user_id`, `ref_id`, `read` |
| | `posts` | `author_id`, `body`, `image`, `privacy`, `group_id` (optional), `edited_at` |
| | `post_viewers` | `post_id`, `user_id`. Who sees a private post. |
| | `comments` | `post_id`, `author_id`, `body`, `image`, `edited_at` |
| `000003_create_groups_tables` | `groups` | `creator_id`, `title`, `description` |
| | `group_members` | `group_id`, `user_id`, `status` (`invited`, `requested` or `member`) |
| | `events` | `group_id`, `title`, `description`, `starts_at` |
| | `event_responses` | `event_id`, `user_id`, `response` (`going` or `not_going`) |
| `000004_create_chat_tables` | `messages` | `sender_id`, `recipient_id` or `group_id`, `body`, `edited_at` |
| | `chat_reads` | `user_id`, `peer_id` or `group_id`, `last_read_id`. One row per user per chat. |
| `000005_seed_data` (bonus) | none | The demo users and their data |
| `000006_github_id` (bonus) | `users` | `github_id`: the GitHub user id, unique, empty without a GitHub login |

Rules:

- `email` is unique. Nickname, avatar and about me are optional.
- `is_public` has no default. The user chooses public or private at register.
- An OAuth account has every register field too. A new OAuth user fills the missing ones in a form first.
- `privacy` is `public`, `almost_private` or `private`.
- Images are JPEG, PNG or GIF. The type comes from the file content. The server makes the file name.
- Images are files in `/data/uploads`. The database keeps only the file name.
- Unread messages in a chat are the messages after `last_read_id` that someone else sent.
- Every query uses `?` placeholders.
- Foreign keys use `ON DELETE CASCADE`. Deleting a post or a user also deletes what depends on it. Go deletes the image files.

---

## 4. Requirements

Most requirements come from the subject ([`intra.md`](resources/intra.md)) and the audit ([`audit.md`](resources/audit.md)). The full list is on the [Audit Board](https://claude.ai/artifact/9iBuwaKouwA8rkxN7Enu55): every audit question and every subject requirement. #13 creates it, and the Xtras Board, for the team. This is the short version.

| Area | What it covers | Source | Issue |
|---|---|---|---|
| Base | Allowed packages only. Server, App and Database kept apart. SQLite with migrations. Vue 3 with Quasar 2. Two Docker containers, with Caddy on port 3000. Runs on a lab PC. | Subject, audit | #1–#4 |
| Accounts | Register, log in with email, session cookie, logout on every page, bcrypt passwords. | Subject, audit | #7 |
| Followers and profile | Follow and unfollow. A request for private users. Accept or decline. A profile with details, posts, followers and following. Public or private. | Subject, audit | #8 |
| Posts | Posts and comments with an image or GIF. Three privacy levels. A feed that loads 20 at a time. Comments 10 at a time (bonus). | Subject, audit. The paging is ours. | #9 |
| Groups and events | Create, browse, invite, join request, group posts, events with going or not going. The creator deletes the group and cannot leave it. Other members can leave. | Subject, audit. Delete and leave are ours. | #10 |
| Chat | Private chat only if one follows the other. A chat room per group. Real time. Emojis. History 10 at a time. Unread count. | Subject, audit. The paging is ours. | #11 |
| Notifications | A bell on every page. Four kinds. Live. Mark as read. Accept or decline from the bell. | Subject, audit | #12 |
| Bonus | GitHub or Google login. Seed migration. Unfollow popup. Privacy popup. One extra notification. Build script. | Audit | #1, #5, #7, #8 |
| Edit and delete | Edit and delete your own posts, comments and account. Messages too, as a bonus. Only the owner can. | Ours | #8, #9, #11 |
| Typing sign | "typing…" in private chats. Not saved. Bonus, not required. | Ours | #11 |
| Quality | Errors as in 3.3. Safe code: `?` in SQL, no `v-html`, WebSocket origin check, no secret in git. `gofmt` and `go vet` pass. | Ours | all |

---

## 5. Non-goals

We do **not**:

- send e-mails or reset passwords
- use any CSS framework other than Quasar
- put images in the database

---

## 6. Acceptance

The project is done when this holds on a lab PC, from a fresh clone of `main`:

| # | Check |
|---|---|
| 1 | `./scripts/docker.sh` starts both containers. `docker ps -a --size` shows `backend` and `frontend`, both with a size above zero. |
| 2 | http://localhost:3000 opens the app. |
| 3 | `docker exec -it backend sqlite3 /data/social-network.db`, then `.tables`, shows every table. `SELECT version, dirty FROM schema_migrations;` shows the migrations. |
| 4 | Every functional audit question passes on the shared [**Audit Board**](https://claude.ai/artifact/9iBuwaKouwA8rkxN7Enu55), with three windows and the demo accounts. |
| 5 | Every bonus question can be shown. |
| 6 | `gofmt`, `go vet` and `go test` pass. |
| 7 | The README and these docs match the finished project. |
| 8 | Every step of the shared [**Xtras Board**](https://claude.ai/artifact/2naZd5wY2jAVzcc8B1dvQK) passes: edit and delete, delete and leave a group, typing, unread counts and the ★ edge cases. |

---

## 7. Architecture

The browser talks only to Caddy. Caddy serves the Vue files and forwards `/api` and `/ws` to Go. Go reads and writes SQLite.

```mermaid
flowchart LR
  B[Browser] -->|localhost:3000| C
  subgraph F[frontend container]
    C[Caddy: the Vue files]
  end
  subgraph K[backend container]
    G[Go :8080] --> D[(SQLite: /data/social-network.db)]
  end
  C -->|/api and /ws| G
  D --- V[(volume sn-data)]
```

Why this shape:

- The subject asks for two containers.
- One address means cookies and WebSockets work without CORS code for the website.
- Only the desktop app needs CORS, for the origins in `APP_ORIGINS` (#16).
- Caddy forwards WebSockets with no extra setup.

| Part | Where | Notes |
|---|---|---|
| Server | `backend/server.go` | Starts everything. Embeds the migrations. |
| App | `backend/internal/app/` | **One** Go package. One file per subject area. Tests in `http_test.go`, `rules_test.go`, `users_test.go` and `follow_test.go` (bonus). |
| Database | `backend/internal/db/` | SQLite connection and migrations. Tests in `sqlite_test.go` (bonus). |
| Frontend | `frontend/src/` | 6 pages, 5 components, 1 layout, 1 store. |

Full file tree: [`plan.md`](resources/plan.md).

---

## 8. Milestones

15 issues in 4 milestones. About 38.5 person-days. About 15.5 working days along the longest chain.

| # | Milestone | Issues | Done when | Person-days |
|---|---|---|---|---|
| M1 | Base | #1–#4 | The two containers run on a lab PC. Every table exists. The empty Quasar shell loads. | 6.5 |
| M2 | Accounts and data | #5–#7 | Register and login work, also with GitHub or Google. Demo data loads. The hub and the rules exist. | 6.5 |
| M3 | Social network | #8–#12 | Every feature of the subject works, with edit and delete. | 21 |
| M4 | Release | #13–#15 | The audit passes on a lab PC. Version v1.0.0 is on Gitea. | 4.5 |

How we work:

- Take the open issue with the lowest number whose **Needs** are in `dev`.
- One issue is Go and Vue together.
- Branch name: `<username>/<n>`. Open a pull request to `dev`.
- Only `hmim` reviews and merges. Merges are fast-forward only.
- One commit per new file. Message: `<type>(<scope>): add <file>`.

---

## 9. Risks

| Risk | Effect | What we do |
|---|---|---|
| Lab PC has no `sudo` and uses rootless Podman | Docker commands can fail | Ports from 1024 up, full image names, a named volume. #1 tests it on a lab PC. |
| `docker compose` through the Podman socket is untested | The start script may fail | #1 checks it. The script starts `podman.socket` first. |
| `go-sqlite3` needs a C compiler | The Go build fails | `gcc` is in the setup list. The Docker build uses CGO. |
| A user sees data they should not | The audit fails | All checks are in `rules.go` and run in Go. Test with two browsers. |
| Many issues change the same files | Merge conflicts | Shared files have one marked spot per issue. Each issue writes only in its own spot. |
| Two people write the same migration number | Broken database | #2 writes all tables. #5 writes the seed. |
| Only #1 is open for the first 1.5 days | Others wait | Open: see section 10. |

---

## 10. Decisions and open questions

Decided:

| # | Question | Decision |
|---|---|---|
| Q1 | Which frontend? | Vue 3 and Quasar 2. The team voted on Discord. |
| Q2 | Login with email or nickname? | Email only. |
| Q3 | Many sessions per user? | Yes. A user stays logged in in every browser until logout there. At most 10: the oldest ends first. |
| Q4 | Where are images kept? | As files in `/data/uploads`. The database keeps the name. |
| Q5 | How many Go packages? | One: `internal/app`. |
| Q6 | Where do bonus items go? | Inside the issue of the feature they extend. |
| Q7 | Who sees the email? | Only people who can see the profile. |
| Q8 | Is the typing sign built? | Yes, in #11. It is small and reuses an older project. |
| Q9 | What happens to a group when its creator deletes their account? | The group is deleted too, with everything in it. No extra code: `ON DELETE CASCADE`. The popup lists the groups. |
| Q10 | Can the creator leave the group? | No. The creator deletes it (`DELETE /api/groups/{id}`). Other members leave with `POST /api/groups/{id}/leave`. |
| Q11 | Do the audit steps and the edge cases share one board? | No. The **Audit Board** has the audit questions. The **Xtras Board** has our extras and the ★ edge cases. Both are standalone HTML with shared online links, made in #13. The full edge cases stay in `edge-cases.md`. |
| Q12 | Which accounts does the audit use? | Only the three demo accounts, with a seed made for it (see "Demo λογαριασμοί" in plan.md). One extra account is registered just for the register check. |
| Q13 | How do handlers reach the database? | Through the package variables `db` and `dataDir` in `internal/app`. `app.Start` sets them once. |
| Q14 | Which settings does the server read? | `PORT` (default 8080) and `DATA_DIR` (`data` with `go run .`, `/data` in Docker). |
| Q15 | Is a new profile public or private? | The user chooses at register. `is_public` has no default. |
| Q16 | GitHub and Google give no date of birth. How is an OAuth account made? | A new OAuth user fills the missing register fields, and a password, in a form first. Every required column stays `NOT NULL`. |
| Q17 | How are the shared helpers tested? | The subject asks for no tests, so every test file is a bonus: `internal/db/sqlite/sqlite_test.go` (#2), `internal/app/http_test.go` (#3), `internal/app/rules_test.go` (#6), `internal/app/users_test.go` and `internal/app/follow_test.go` (#8), `internal/app/posts_test.go` (#9), `internal/app/groups_test.go` (#10) and `internal/app/chat_test.go` (#11). `go test ./...` passes. |
| Q18 | How is a GitHub login linked to an account? | By the GitHub user `id`, saved in `users.github_id`. Never by the email ([GitHub best practices](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/best-practices-for-creating-an-oauth-app#use-the-durable-unique-id-to-store-the-user)). An email that already has an account is linked only after one login with its password. |

Still open:

- What do the others do while only #1 is open?
- Does `docker compose` work through the Podman socket? #1 finds out.
- Before the release, the default branch changes from `dev` to `main`.
- The size limits in 3.3 (1 MB JSON, 10 MB image) are first suggestions.
- The edit and delete days (+2 in total) are an estimate.
