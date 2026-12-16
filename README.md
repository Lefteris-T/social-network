# social-network

![Status](https://img.shields.io/badge/Status-v1.0.0-green?&style=for-the-badge&logo=gitea&logoColor=white)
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
> - **Status:** version v1.0.0. The demo logins work from the first start.
> - Start: `./scripts/docker.sh`, then open [http://localhost:3000](http://localhost:3000).
> - Progress: the [milestones on Gitea](https://platform.zone01.gr/git/hmim/social-network/milestones). The work order is in [MILESTONES.md](docs/MILESTONES.md).

### Stack

- **Backend:** Go (`net/http`), SQLite with golang-migrate, gorilla/websocket, bcrypt.
- **Frontend:** Vue 3, Quasar 2 with Vite, Vue Router, Pinia.
- **Web server:** Caddy, inside the `frontend` container.
- **Run:** Docker Compose. On lab PCs, rootless Podman.

**Caddy** is a small web server, written in Go. In the `frontend` container, it serves the built Vue files. It forwards `/api` and `/ws` to the Go server in `backend`. When you refresh a page such as `/profile/1`, it sends the Vue app again, not a 404.

## Installation

Install these once. Lab PCs have them already. Caddy and the `sqlite3` tool run only inside Docker.

Vue, Quasar, Vite, Pinia and Vue Router need no install of their own: `npm install` in `frontend/` gets them. The Go packages download on the first `go run .`.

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

> Every audit question, step by step: [Audit Board](https://claude.ai/artifact/9iBuwaKouwA8rkxN7Enu55). Our extras and the ★ edge cases: [Xtras Board](https://claude.ai/artifact/2naZd5wY2jAVzcc8B1dvQK).

On a lab PC, `docker` is rootless Podman, with no `sudo`.

1. Clone the repo and start both containers:
   ```bash
   git clone https://platform.zone01.gr/git/hmim/social-network.git
   cd social-network
   ./scripts/docker.sh     # http://localhost:3000
   
   # opens the demo database
   docker exec -it backend sqlite3 /data/social-network.db
   ```
2. Log in with the [demo accounts](#demo-accounts).
5. List the tables and the migration version.   
You see `8|0`. `.quit` closes the database.
   ```sql
   .tables
   SELECT version, dirty FROM schema_migrations;
   ```

---

#### Docker every day commands

```bash
# Each `docker compose` command, on Podman PC, first prints a Podman notice:
# `>>>> Executing external compose provider`.

systemctl --user start podman.socket  # enable podman

docker compose up --build -d           # build and start
docker compose up --build -d frontend  # rebuild one container
docker ps -a --size                    # status and container size
docker compose logs -f backend         # logs
docker compose down                    # stop, keep data
docker compose down -v                 # stop, delete data
```

## Audit commands

Extra commands for the questions in [audit.md](docs/resources/audit.md).
Each comment names the audit section and the question.

### Docker

```bash
# Docker: "two containers (backend and frontend)". Only this project:
docker compose ps

# Docker: "access the social network application through your web browser". Prints 200:
curl -s -o /dev/null -w '%{http_code}\n' http://localhost:3000

# Bonus: "a script to build the images and containers". Shows the two images:
docker images | grep social-network

# Database: "Is SQLite being used". Shows social-network.db:
docker exec backend ls -l /data

# Posts: "include an image (JPG or PNG) or a GIF". Lists the uploaded files:
docker exec backend ls /data/uploads
```

### SQLite

Open the database with `docker exec -it backend sqlite3 /data/social-network.db`. Then:

```sql
.headers on
.mode column

-- Database: "submit data to be added to it". The newest post is yours:
SELECT id, author_id, privacy, image FROM posts ORDER BY id DESC LIMIT 3;

-- Authentication: "Does the app implement sessions". One row per login:
SELECT user_id, expires_at FROM sessions;

-- Authentication: "Are the correct form elements being used in the registration".
-- The columns are the form fields:
.schema users

-- Authentication: "save the registered user to the database":
SELECT id, email, is_public FROM users;

-- Authentication: "Did the app detect if the email/user is already present". Every count is 1:
SELECT email, count(*) FROM users GROUP BY email;

-- Notifications: the follow request, the group invitation, the group entering request
-- and the event creation (follow_request, group_invite, group_request, group_event):
SELECT user_id, type, read FROM notifications ORDER BY id DESC LIMIT 4;

.quit
```

## Demo accounts

From #5 on. Password `password123` for all:  
`helen@test.com` (public), `kostas@test.com` and `lefteris@test.com` (private).

## Git workflow

1. One issue, one branch: `git switch dev && git pull && git switch -c <username>/<n>`. 
2. Make one commit per new file. A change to a shared file, such as `routes.go`, goes in the commit of the file it connects.
3. Commit format: `<type>(<scope>): add <file>`
4. Open a pull request to `dev`, with `Closes #<n>`.

## Documentation

[PRD](docs/PRD.md) · [Milestones](docs/MILESTONES.md) · [Audit Board](docs/boards/audit-board.html) · [Xtras Board](docs/boards/xtras-board.html)     
[resources/](docs/resources/): the plan in Greek, the subject, the audit and the lab PC.

## Team

[`hmim`](https://platform.zone01.gr/git/hmim) (lead) ·  [`kchatzian`](https://platform.zone01.gr/git/kchatzian) · [`ksokos`](https://platform.zone01.gr/git/ksokos) · [`ltzokas`](https://platform.zone01.gr/git/ltzokas) · [`asofia`](https://platform.zone01.gr/git/asofia)

## License

[MIT](LICENSE)  
This project is part of the Zone01 Athens curriculum.
