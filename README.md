# social-network

![Status](https://img.shields.io/badge/Status-in_development-orange?&style=for-the-badge&logo=gitea&logoColor=white)
![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?&style=for-the-badge&logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-golang--migrate-003B57?&style=for-the-badge&logo=sqlite&logoColor=white)
![Vue](https://img.shields.io/badge/Vue-3-4FC08D?&style=for-the-badge&logo=vuedotjs&logoColor=white)
![Quasar](https://img.shields.io/badge/Quasar-2-1976D2?&style=for-the-badge&logo=quasar&logoColor=white)
![Caddy](https://img.shields.io/badge/Caddy-2-1F88C0?&style=for-the-badge&logo=caddy&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose_%7C_Podman-2496ED?&style=for-the-badge&logo=docker&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green?&style=for-the-badge&logo=opensourceinitiative&logoColor=white)

[![01](https://img.shields.io/badge/zone01-Athens-916ADE?&labelColor=181717&style=for-the-badge&logo=data:image/svg%2Bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIyNCIgaGVpZ2h0PSIyNCIgdmlld0JveD0iMCAwIDI0IDI0IiBmaWxsPSJub25lIiBzdHJva2U9IndoaXRlIiBzdHJva2Utd2lkdGg9IjIiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCIgc3Ryb2tlLWxpbmVqb2luPSJyb3VuZCI+PHBhdGggZD0iTTEyIDJMMiA3bDEwIDUgMTAtNS0xMC01eiIvPjxwYXRoIGQ9Ik0yIDE3bDEwIDUgMTAtNU0yIDEybDEwIDUgMTAtNSIvPjwvc3ZnPg==)](https://github.com/01-edu/public/tree/master/subjects/social-network)

A small Facebook for the Zone01 project [`social-network`](https://github.com/01-edu/public/tree/master/subjects/social-network): profiles, followers, posts, groups, events, notifications and chat.

> **In short**
> - **Status:** in development. The commands below work from issue #1 on. The demo logins work from #4 on.
> - Start: `./scripts/docker.sh`, then open `http://localhost:3000`.
> - Progress: the [milestones on Gitea](https://platform.zone01.gr/git/hmim/social-network/milestones). The work order is in [MILESTONES.md](docs/MILESTONES.md).

## Overview

| Area | What users do |
|---|---|
| Profiles | Register, log in, and choose a public or a private profile. |
| Followers | Follow people. A private profile needs an accepted request. |
| Posts | Write posts and comments with an image or a GIF. Each post has a privacy level. |
| Groups | Create and join groups. Plan events and answer Going or Not going. |
| Chat | Send private and group messages in real time, with emojis. |
| Notifications | See requests, invitations and new events on every page. |
| Bonus | GitHub login, a build script and a demo seed. |

## Stack

| Part | Technology |
|---|---|
| Backend | Go (`net/http`), SQLite with golang-migrate, gorilla/websocket, bcrypt |
| Frontend | Vue 3, Quasar 2 with Vite, Vue Router, Pinia |
| Web server | Caddy, inside the `frontend` container |
| Run | Docker Compose. On lab PCs, rootless Podman. |

> **What is Caddy?**
> A small web server, written in Go. In the `frontend` container it does three things:
> - It serves the built Vue files.
> - It forwards `/api` and `/ws` to the Go server in `backend`.
> - A refresh on a page such as `/profile/1` opens the Vue app again.

## Installation

Install these once. Lab PCs have them already. Caddy and the `sqlite3` tool run only inside Docker.

- **Go 1.22 or newer:** [go.dev/doc/install](https://go.dev/doc/install).
- **gcc**, for SQLite in Go: `sudo apt install build-essential`. On Windows, use WSL.
- **Node.js 22 or 24 (LTS):** [nodejs.org/en/download](https://nodejs.org/en/download).
- **Docker with Compose:** [docs.docker.com/get-started/get-docker](https://docs.docker.com/get-started/get-docker/).
- **Quasar MCP** for your AI tool, after `npm install` in `frontend/`: `claude mcp add quasar -- npx -y --fetch-retries=0 @quasar/mcp@latest --project frontend`. Other tools: [AI agents](https://quasar.dev/start/ai-agents).

## Get started

```bash
git clone https://platform.zone01.gr/git/hmim/social-network.git
cd social-network
./scripts/docker.sh           # http://localhost:3000
```

Without Docker, in two terminals:

```bash
cd backend && go run .                         # API on http://localhost:8080
cd frontend && npm install && npm run dev      # http://localhost:5173
```

## Audit on a lab PC

On a lab PC, `docker` is rootless Podman, with no `sudo`.

1. Clone the repo and start both containers:
   ```bash
   git clone https://platform.zone01.gr/git/hmim/social-network.git
   cd social-network
   ./scripts/docker.sh
   ```
2. Check both `backend` and `frontend` containers size `> 0`.
   ```bash
   docker ps -a --size
   ```
3. Open the database:
   ```bash
   docker exec -it backend sqlite3 /data/social-network.db
   ```
4. List the tables and the migration version.   
You see `5|0`. `.quit` closes the database.
   ```sql
   .tables
   SELECT version, dirty FROM schema_migrations;
   ```
5. Open the app at <http://localhost:3000>, and log in with the [demo accounts](#demo-accounts).

6. Stop the app. The data stays.
   ```bash
   docker compose down
   ```
7. Start clean for a new audit. The migrations and the seed run again.
   ```bash
   docker compose down -v && ./scripts/docker.sh
   ```

Every audit question, step by step: [audit-walkthrough.md](docs/audit-walkthrough.md).

## Demo accounts

From issue #4 on. All three have the password `password123`.

| Email | Profile |
|---|---|
| `helen@test.com` | public |
| `kostas@test.com` | private |
| `lefteris@test.com` | private |

## Git workflow

One issue, one branch: `git switch dev && git pull && git switch -c <username>/<n>`. Open a pull request to `dev`, with `Closes #<n>`. Only `hmim` merges, fast-forward only.

## Documentation

| File | What it has |
|---|---|
| [PRD.md](docs/PRD.md) | What we build, the routes and the rules |
| [MILESTONES.md](docs/MILESTONES.md) | The 4 milestones and the 12 issues |
| [audit-walkthrough.md](docs/audit-walkthrough.md) | Every audit question, step by step (draft) |
| [audit-board.html](docs/boards/audit-board.html) | The offline Audit Board |
| [xtras-board.html](docs/boards/xtras-board.html) | The offline Xtras Board |
| [resources/](docs/resources/) | Background: the plan in Greek, the subject, the good-practices, the errors and edge cases, the audit and the lab PC |

## Team

[`hmim`](https://platform.zone01.gr/git/hmim) (lead and reviewer), [`kchatzian`](https://platform.zone01.gr/git/kchatzian), [`ksokos`](https://platform.zone01.gr/git/ksokos), [`ltzokas`](https://platform.zone01.gr/git/ltzokas).

## License

[MIT](LICENSE)  
This project is part of the Zone01 Athens curriculum.
