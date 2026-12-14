# Good practices

Official guides for each part of our stack, in the order of the «Stack» table in [plan.md](plan.md). Each note says why the page matters for this project.

## 01 Edu

- [Good practices](https://public.01-edu.org/subjects/good-practices/): the subject says our code must respect this page. Read it first.

## Go

### Language and style

- [Effective Go](https://go.dev/doc/effective_go): idiomatic Go: naming, errors, interfaces, goroutines.
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments): the usual review comments. PR reviews follow it.
- [Go Test Comments](https://go.dev/wiki/TestComments): the same, for tests.
- [Go Doc Comments](https://go.dev/doc/comment): how to write the comment above a function or type.
- [Organizing a Go module](https://go.dev/doc/modules/layout): server layout with `internal/`, as in our `internal/app`.
- [gofmt](https://pkg.go.dev/cmd/gofmt) and [go vet](https://pkg.go.dev/cmd/vet): both must pass before every PR.

### HTTP, errors and concurrency

- [Routing Enhancements for Go 1.22](https://go.dev/blog/routing-enhancements): method and `{id}` patterns in `net/http`, e.g. `GET /api/posts/{id}`. This is why we need no router package.
- [net/http package](https://pkg.go.dev/net/http): `http.MaxBytesReader` for size limits, `http.DetectContentType` for images, `http.Cookie` for sessions.
- [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors): wrap with `%w`, check with `errors.Is` and `errors.As`, e.g. `sql.ErrNoRows`.
- [Go Concurrency Patterns: Context](https://go.dev/blog/context): pass `r.Context()` down, so work stops when the browser leaves. Optional, not used: our SQLite queries are short, and WebSocket handlers have no request.
- [Data Race Detector](https://go.dev/doc/articles/race_detector): run `go run -race .` when testing chat and notifications. The WebSocket hub is shared between goroutines.

### Database access with database/sql

- [Accessing relational databases](https://go.dev/doc/database/): the official guide to `database/sql`.
- [Avoiding SQL injection risk](https://go.dev/doc/database/sql-injection): `?` placeholders only, never strings glued together.
- [Managing connections](https://go.dev/doc/database/manage-connections): one `*sql.DB` for the whole app, and closing `rows`.
- [Executing transactions](https://go.dev/doc/database/execute-transactions): for writes that must succeed together, e.g. create a group and add its creator as a member.
- [Canceling in-progress operations](https://go.dev/doc/database/cancel-operations): `QueryContext` and `ExecContext` with the request context. Optional, not used.

### Security and dependencies

- [Security Best Practices for Go Developers](https://go.dev/doc/security/best-practices): vulnerability checks, fuzzing and the race detector.
- [Find and fix vulnerable dependencies with govulncheck](https://go.dev/doc/tutorial/govulncheck): checks the packages in `go.mod`.

## SQLite and go-sqlite3

- [Quirks, Caveats, and Gotchas In SQLite](https://www.sqlite.org/quirks.html): short list of what surprises people, e.g. loose types and foreign keys off by default.
- [SQLite Foreign Key Support](https://www.sqlite.org/foreignkeys.html): foreign keys are off on every new connection. go-sqlite3 turns them on with `_foreign_keys=1` in the DSN.
- [Datatypes In SQLite](https://www.sqlite.org/datatype3.html) and [STRICT Tables](https://www.sqlite.org/stricttables.html): how SQLite stores types, and how `STRICT` rejects wrong ones.
- [Write-Ahead Logging](https://www.sqlite.org/wal.html): readers do not block the writer. With go-sqlite3: `_journal_mode=WAL` and `_busy_timeout` in the DSN.
- [CREATE INDEX](https://www.sqlite.org/lang_createindex.html) and [Query Planning](https://www.sqlite.org/queryplanner.html): index the columns in `WHERE` and `JOIN`, e.g. followers and messages.
- [Defense Against The Dark Arts](https://www.sqlite.org/security.html): SQLite's own security advice.
- [mattn/go-sqlite3](https://github.com/mattn/go-sqlite3): all DSN options, and why the build needs CGO.

## golang-migrate

- [Getting started](https://github.com/golang-migrate/migrate/blob/master/GETTING_STARTED.md): numbered `up` and `down` files.
- [Migrations](https://github.com/golang-migrate/migrate/blob/master/MIGRATIONS.md): file names, reversible `down` files, atomic migrations.
- [FAQ](https://github.com/golang-migrate/migrate/blob/master/FAQ.md): what a "dirty" database means and how to fix it.
- [iofs source](https://github.com/golang-migrate/migrate/tree/master/source/iofs): reading migrations from `go:embed`.
- [sqlite3 driver](https://github.com/golang-migrate/migrate/tree/master/database/sqlite3): the driver we use, and its URL options.

## bcrypt and uuid

- [bcrypt package](https://pkg.go.dev/golang.org/x/crypto/bcrypt): `bcrypt.DefaultCost` or higher. Passwords over 72 bytes return `ErrPasswordTooLong`.
- [google/uuid](https://pkg.go.dev/github.com/google/uuid) or [gofrs/uuid](https://pkg.go.dev/github.com/gofrs/uuid/v5): random (version 4) ids for sessions.

## gorilla/websocket

- [websocket package](https://pkg.go.dev/github.com/gorilla/websocket): read "Concurrency" (one reader and one writer per connection at a time) and "Origin Considerations" (keep the same-host check; #16 adds `APP_ORIGINS` through `originAllowed`, never a function that always returns `true`).
- [Chat example](https://github.com/gorilla/websocket/tree/main/examples/chat): the official hub. One goroutine reads and one writes per client, with ping, pong and deadlines.

## JavaScript and the web (MDN)

- [Guidelines for writing JavaScript code examples](https://developer.mozilla.org/en-US/docs/MDN/Writing_guidelines/Code_style_guide/JavaScript): MDN's own JS style. JavaScript has no official style guide, so this is the closest.
- [Using the Fetch API](https://developer.mozilla.org/en-US/docs/Web/API/Fetch_API/Using_Fetch): check `response.ok`, send JSON, handle errors.
- [Writing WebSocket client applications](https://developer.mozilla.org/en-US/docs/Web/API/WebSockets_API/Writing_WebSocket_client_applications): open, send, receive and close in the browser.
- [Using HTTP cookies](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Cookies): `HttpOnly`, `SameSite` and `Secure` for the session cookie.
- [HTTP request methods](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Methods) and [HTTP response status codes](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status): the right method and code for each endpoint.
- [Security on the web](https://developer.mozilla.org/en-US/docs/Web/Security) and [Accessibility](https://developer.mozilla.org/en-US/docs/Web/Accessibility): the basics, for any web page.

## Vue 3

- [Style Guide](https://vuejs.org/style-guide/): the Vue 3 rules. Priority A and B first: multi-word component names, `:key` with `v-for`, no `v-if` and `v-for` on the same element, detailed props.
- [Security](https://vuejs.org/guide/best-practices/security.html): user text goes in `{{ }}`, never in `v-html`.
- [Performance](https://vuejs.org/guide/best-practices/performance.html), [Accessibility](https://vuejs.org/guide/best-practices/accessibility.html) and [Production Deployment](https://vuejs.org/guide/best-practices/production-deployment.html): the other official best-practice pages.
- [`<script setup>`](https://vuejs.org/api/sfc-script-setup.html): the Composition API style for single-file components.
- [Composables](https://vuejs.org/guide/reusability/composables.html): share logic as `useSomething()` functions.
- [Props](https://vuejs.org/guide/components/props.html#one-way-data-flow): one-way data flow. A child emits an event, the parent changes the data.
- [Lifecycle Hooks](https://vuejs.org/guide/essentials/lifecycle.html): remove WebSocket listeners and timers in `onUnmounted`.
- [State Management](https://vuejs.org/guide/scaling-up/state-management.html): when state belongs in Pinia and when it stays in a component.
- [Tooling](https://vuejs.org/guide/scaling-up/tooling.html): the official VS Code extension, linting and formatting.
- [eslint-plugin-vue](https://eslint.vuejs.org/): the lint rules behind the style guide.

## Vue Router

- [Different History modes](https://router.vuejs.org/guide/essentials/history-mode.html): HTML5 history needs a fallback to `index.html` on the server. Ours is `try_files` in the `Caddyfile`.
- [Navigation Guards](https://router.vuejs.org/guide/advanced/navigation-guards.html): send logged-out users to the login page.
- [Lazy Loading Routes](https://router.vuejs.org/guide/advanced/lazy-loading.html): load each page only when it opens.
- [Data Fetching](https://router.vuejs.org/guide/advanced/data-fetching.html): fetch before or after the page opens.

## Pinia

- [Defining a Store](https://pinia.vuejs.org/core-concepts/): setup stores, and `storeToRefs` when destructuring.
- [Using a store outside of a component](https://pinia.vuejs.org/core-concepts/outside-component-usage.html): in router guards and boot files.
- [Composing Stores](https://pinia.vuejs.org/cookbook/composing-stores.html): one store using another, without loops.

## Quasar 2

- [Directory Structure](https://quasar.dev/quasar-cli-vite/directory-structure): where each file goes in a Quasar CLI project.
- [Configuring quasar.config file](https://quasar.dev/quasar-cli-vite/quasar-config-file): plugins, dark mode, dev server.
- [Boot files](https://quasar.dev/quasar-cli-vite/boot-files): code that runs before the app starts.
- [Page Routing with Vue Router](https://quasar.dev/quasar-cli-vite/page-routing-with-vue-router) and [Routing with Layouts and Pages](https://quasar.dev/layout/routing-with-layouts-and-pages): layouts, pages and `src/router/routes.js`.
- [State management with Pinia](https://quasar.dev/quasar-cli-vite/state-management-with-pinia): stores in a Quasar project.
- [Fetching Data](https://quasar.dev/quasar-cli-vite/fetching-data): API calls from a Quasar app.
- [API Proxying for Dev](https://quasar.dev/quasar-cli-vite/api-proxying): sends `/api` and `/ws` to Go during `npm run dev`.
- [The import.meta.env and dotenv files support](https://quasar.dev/quasar-cli-vite/handling-import-meta-env): what may and may not go into frontend env values. Secrets stay in the backend.
- [Lazy Loading / Code Splitting](https://quasar.dev/quasar-cli-vite/lazy-loading): smaller build.
- [Lint and Format Code](https://quasar.dev/quasar-cli-vite/lint-and-format-code): ESLint and Prettier in a Quasar project.
- [Deploying a SPA](https://quasar.dev/quasar-cli-vite/developing-spa/deploying): serving `dist/spa`, with the history-mode fallback.
- [Security DO's and DON'Ts](https://quasar.dev/security/dos-and-donts): Quasar's own security list.
- [Color Palette](https://quasar.dev/style/color-palette) and [Dark Plugin](https://quasar.dev/quasar-plugins/dark): brand colors such as `--q-primary`, and the dark theme.
- The colours of the dark theme live in `frontend/src/css/app.css`. Pages use `text-negative`, `text-primary` and `bg-positive` as they are.
- Dialogs close with Esc. Use `no-backdrop-dismiss`, not `persistent`. Source: [WAI-ARIA Dialog (Modal) Pattern](https://www.w3.org/WAI/ARIA/apg/patterns/dialog-modal/#keyboardinteraction).
- [AI Agents](https://quasar.dev/start/ai-agents): the Quasar MCP, so AI answers are for Quasar 2.

## Vite and npm

- [Handling Vite](https://quasar.dev/quasar-cli-vite/handling-vite): how `quasar.config.js` passes options to Vite.
- [Vite Server Options](https://vite.dev/config/server-options) and [Vite Performance](https://vite.dev/guide/performance): `server.proxy` and a fast dev server.
- [npm ci](https://docs.npmjs.com/cli/commands/npm-ci): clean, repeatable install from `package-lock.json`. Use it in the Dockerfile.
- [package-lock.json](https://docs.npmjs.com/cli/configuring-npm/package-lock-json): why it is committed.
- [npm audit](https://docs.npmjs.com/cli/commands/npm-audit): checks dependencies for known vulnerabilities.

## Docker, Compose and Podman

- [Building best practices](https://docs.docker.com/build/building/best-practices/): small base images, pinned tags, cache-friendly order, one job per container.
- [Multi-stage builds](https://docs.docker.com/build/building/multi-stage/): build stage, then a small run stage, as in both our Dockerfiles.
- [Build context](https://docs.docker.com/build/concepts/context/): `.dockerignore` keeps `node_modules`, the local database and uploads out of the image.
- [Compose file reference](https://docs.docker.com/reference/compose-file/): `services`, `volumes`, `container_name`, `depends_on`.
- [Volumes](https://docs.docker.com/engine/storage/volumes/): the named volume keeps the database and images between restarts.
- [Docker and Node.js best practices](https://github.com/nodejs/docker-node/blob/main/docs/BestPractices.md): from the team behind the official `node` image.
- [Rootless Podman tutorial](https://github.com/podman-container-tools/podman/blob/main/docs/tutorials/rootless_tutorial.md): what changes without root on the lab PCs, e.g. no ports below 1024.

## Caddy

- [Caddyfile Concepts](https://caddyserver.com/docs/caddyfile/concepts): how a `Caddyfile` is read.
- [Common Caddyfile Patterns](https://caddyserver.com/docs/caddyfile/patterns): see "Single-page apps (SPAs)", the pattern our `Caddyfile` uses.
- [reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy): `/api/*` and `/ws` to the backend. WebSockets pass through with no extra setup.
- [header](https://caddyserver.com/docs/caddyfile/directives/header): security headers, e.g. `X-Content-Type-Options nosniff`.
- [encode](https://caddyserver.com/docs/caddyfile/directives/encode): gzip or zstd for the built files.
- [Keep Caddy Running](https://caddyserver.com/docs/running): the Docker Compose section.

## Security (OWASP Cheat Sheets)

- [Session Management](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html): random ids, cookie flags, expiry, delete on logout.
- [Password Storage](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html): bcrypt cost and the 72-byte limit.
- [Authentication](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html): one generic message for a wrong email or a wrong password.
- [SQL Injection Prevention](https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html): placeholders only.
- [Cross Site Scripting Prevention](https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html): why `v-html` is dangerous.
- [Cross-Site Request Forgery Prevention](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html): `SameSite` cookies and checking `Origin`.
- [File Upload](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html): check the content, not the extension. Size limit. The server picks the file name.
- [WebSocket Security](https://cheatsheetseries.owasp.org/cheatsheets/WebSocket_Security_Cheat_Sheet.html): check `Origin` and the session on connect, validate every message.
- [REST Security](https://cheatsheetseries.owasp.org/cheatsheets/REST_Security_Cheat_Sheet.html): access checks on every endpoint, correct status codes.
- [Docker Security](https://cheatsheetseries.owasp.org/cheatsheets/Docker_Security_Cheat_Sheet.html): no secrets in images, non-root users.

## OAuth with GitHub or Google (bonus, #7)

`golang.org/x/oauth2` is not in the subject's allowed packages, so we write the flow with `net/http`.

- [Authorizing OAuth apps](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/authorizing-oauth-apps) and [Best practices for creating an OAuth app](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/best-practices-for-creating-an-oauth-app): GitHub's web application flow.
- [Using OAuth 2.0 for Web Server Applications](https://developers.google.com/identity/protocols/oauth2/web-server) and [OAuth best practices](https://developers.google.com/identity/protocols/oauth2/resources/best-practices): Google's flow.
- [OAuth2 Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/OAuth2_Cheat_Sheet.html): the `state` parameter against CSRF, client secret only in the backend.

## Git and Gitea

- [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/): our commit messages, e.g. `feat(posts): add PostCard.vue`.
- [Git Branching: Rebasing](https://git-scm.com/book/en/v2/Git-Branching-Rebasing): update your branch with rebase, never with `git merge origin/dev`.
- [gitignore](https://git-scm.com/docs/gitignore): how the patterns in `.gitignore` work.
- [Pull Request](https://docs.gitea.com/usage/pull-request), [Protected branches](https://docs.gitea.com/usage/access-control/protected-branches) and [Automatically Linked References](https://docs.gitea.com/usage/automatically-linked-references): PRs, the rules on `main` and `dev`, and `Closes #9`.
