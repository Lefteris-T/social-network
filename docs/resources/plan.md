# Social Network: Σχέδιο υλοποίησης

2026-11-20 · hmim

Το κύριο σχέδιο του project. Περιέχει και ό,τι γράφει το `skeleton.md`, που είναι η αγγλική εκδοχή του.

## Τι φτιάχνουμε

Φτιάχνουμε το υποχρεωτικό project **social-network**: ένα μικρό Facebook με προφίλ, followers, posts, groups, events, ειδοποιήσεις και chat. Backend σε Go, frontend σε Vue, βάση SQLite, δύο Docker containers.

- Το optional **social-network-cross-platform-appimage** (Electron messenger) γίνεται αργότερα, σε δικό του repo και με δικό του σχέδιο.
- Βασικός κανόνας: ο πιο απλός κώδικας, όσο λιγότερα αρχεία γίνεται, και η πιο απλή διαδικασία στο Git.
- 12 μεγάλα issues σε 4 milestones, M1–M4, για περίπου 3 εβδομάδες. Κάθε bonus γίνεται μέσα στο issue του βασικού feature που επεκτείνει.
- Η ομάδα ψήφισε στο Discord frontend με Vue 3 και Quasar 2 (ενότητα «Stack»). Όλοι δουλεύουν σε όλα τα modules. Lead και reviewer είναι η `hmim` (ενότητα «Οργάνωση ομάδας»).

## Αποφάσεις με μια ματιά

- **Stack:** Go, SQLite και golang-migrate, με τα migrations μέσα στο binary (`go:embed`). Vue 3, Quasar 2 και Pinia σε απλή JavaScript. Caddy στο frontend container, gorilla/websocket. Δες «Stack».
- **Ελάχιστα αρχεία:** ένα Go package (`internal/app`), ένα αρχείο ανά ενότητα του subject, 6 σελίδες και 5 components. Δες «Δομή φακέλων».
- **15 issues σε 4 milestones**, περίπου 3 εβδομάδες. Παίρνεις το ανοιχτό issue με τον μικρότερο αριθμό που έχει όλα τα «Χρειάζεται» του στο `dev`. Δες «Milestones και issues».
- **Κάθε bonus μέσα σε βασικό issue:** seed στο #5, login με GitHub ή Google στο #7, popups και μία ειδοποίηση παραπάνω στο #8, `docker.sh` στο #1.
- **Προφίλ:** όλα τα στοιχεία του register εκτός από τον κωδικό, και το email, σε όσους βλέπουν το προφίλ. Ένας χρήστης μένει συνδεδεμένος σε πολλούς browsers μαζί, το πολύ 10.
- **Edit και delete:** ο συντάκτης αλλάζει ή σβήνει τα δικά του posts, comments και μηνύματα, και ο κάτοχος τον λογαριασμό του. Επιπλέον endpoints στα #8, #9, #10 και #11. Δες «Edit και delete».
- **Groups:** ο δημιουργός σβήνει το group, αλλά δεν αποχωρεί. Τα άλλα μέλη αποχωρούν. Δες «Edit και delete».
- **Αδιάβαστα στο chat:** πίνακας `chat_reads` και `chat.read` σε όλα τα tabs. Δες «Μηνύματα WebSocket».
- **Demo seed:** helen δημόσιο, kostas και lefteris ιδιωτικά· helen και lefteris χωρίς καμία σχέση, για τους ελέγχους «blocked». Δες «Demo λογαριασμοί».
- **Audit Board και Xtras Board:** αυτόνομα HTML με online link για την ομάδα, στα ελληνικά. Τα φτιάχνει το #13. Δες «Τα 15 issues».
- **Ομάδα:** όλοι δουλεύουν σε όλα τα modules. Lead και μόνη reviewer είναι η `hmim`. Δες «Οργάνωση ομάδας».
- **Git:** τα `main` και `dev` είναι προστατευμένα, με merge και commit μόνο από τη `hmim`. Οι άλλοι δουλεύουν σε branch `<username>/<n>` και ανοίγουν PR. Merge με fast-forward, χωρίς squash. Δες «Git workflow».
- **Issues:** στα αγγλικά, σύντομα και απλά, με To do ανά αρχείο, links σε templates και Quasar components πάνω στη γραμμή που τα χρειάζεται, και ένα commit ανά νέο αρχείο. Δες «Πώς γράφουμε ένα issue».
- **PC του lab:** το `docker` είναι rootless Podman, χωρίς `sudo`. Πόρτες από 1024 και πάνω, `container_name`, ολόκληρα ονόματα images, named volume. Δες «Στα PC του lab και στο audit».

## Stack

Η ομάδα δουλεύει με Go και SQLite στο backend και με Vue 3 και Quasar 2, σε απλή JavaScript, στο frontend. Όλα τα Go packages είναι από τη λίστα του subject, και το audit το ελέγχει.

| Κομμάτι | Επιλογή | Γιατί |
| --- | --- | --- |
| Backend | Go 1.22+, standard library (`net/http`) | Το ζητά το subject. Το `net/http` κάνει routing μόνο του, π.χ. `GET /api/posts/{id}`. |
| Βάση | SQLite με `mattn/go-sqlite3` | Το ζητά το subject. Ένα αρχείο, χωρίς server. |
| Migrations | golang-migrate, driver `database/sqlite3`, migrations μέσα στο binary με `go:embed` (πηγή `iofs`) | Το προτείνει πρώτο το subject και το παράδειγμά του έχει ακριβώς αυτή τη μορφή. Όχι ο driver `database/sqlite`: χρησιμοποιεί package εκτός λίστας. |
| Κωδικοί | `bcrypt` | Επιτρέπεται, και το ξέρουμε από το forum. |
| Sessions | Δικό μας κώδικας: cookie + πίνακας `sessions`, ids με `gofrs/uuid` ή `google/uuid` | Απλό, το έχουμε ξανακάνει στο forum και στο real-time-forum. |
| WebSocket | `gorilla/websocket` | Επιτρέπεται, το ξέρουμε από το real-time-forum. |
| Frontend | Vue 3 + Quasar 2 (Quasar CLI με Vite) + Vue Router + Pinia, σε JavaScript | Εξάσκηση πριν το mini-framework, και Electron mode για το optional (δες πιο κάτω). |
| UI kit | Quasar 2, ψηφίστηκε στο Discord | Έτοιμα components για όσα ελέγχει το audit, και Electron mode για το optional (δες «Τι παίρνουμε από το Quasar»). |
| Εμφάνιση | Απλό σκούρο θέμα: `dark: true` στο `quasar.config.js`, και τα χρώματα ως CSS μεταβλητές (`--q-primary` κ.λπ.) στο `src/css/app.css`. | Όλοι χρησιμοποιούν τις ίδιες μεταβλητές, άρα τα πάντα δείχνουν ίδια. |
| Frontend container | Caddy | Σερβίρει τα αρχεία του build και στέλνει τα `/api` και `/ws` στο backend. Ο browser βλέπει μία διεύθυνση, άρα cookies και WebSocket δουλεύουν χωρίς CORS. |
| Docker | Docker Compose, images `social-network-backend` και `social-network-frontend`, ένα volume. Στα PC του lab τρέχει με rootless Podman. | Το ζητά το subject. Το volume κρατάει τη βάση και τις εικόνες όταν ξαναξεκινάμε. |
| Κώδικας και εργασίες | Gitea στο platform.zone01.gr, milestones και labels | Το ξέρουμε ήδη, και εκεί γίνεται το audit. |

### Γιατί Vue και Quasar

- **Εξάσκηση για το mini-framework.** Εκεί φτιάχνουμε δικό μας DOM, routing, state και events. Στη Vue αυτά είναι τα Vue, Vue Router, Pinia και `@click`, άρα βλέπουμε πώς δουλεύει το καθένα πριν το φτιάξουμε μόνοι μας.
- **Μικρό βήμα από τη vanilla JS.** Τα templates είναι HTML και το `<style scoped>` είναι CSS.
- **Έτοιμα components.** Header με καμπανάκι, chat, ημερομηνίες, popups: ίδια εμφάνιση για τους έξι, χωρίς να σχεδιάσει κανείς components.
- **Ένας κώδικας, website και desktop.** Το Electron mode του Quasar φτιάχνει από τον ίδιο κώδικα και την εφαρμογή του optional (AppImage).
- **Το Quasar CLI τρέχει πάνω στο Vite, γρήγορο και απλό.** Στην ανάπτυξη στέλνει τα `/api` και `/ws` στο Go, όπως κάνει ο Caddy στο Docker.
- **Καλά docs.** Κάθε σελίδα του Quasar έχει εξήγηση, ζωντανό παράδειγμα και κώδικα. Καλό πρότυπο για τα docs του mini-framework.

### Τι παίρνουμε από το Quasar

Κάθε component έχει σελίδα με παράδειγμα και κώδικα. Τα plugins Notify και Dialog τα ενεργοποιούμε στο `framework.plugins` του `quasar.config.js`.

| Για | Quasar | Issue |
| --- | --- | --- |
| Header με καμπανάκι και chat | [QLayout](https://quasar.dev/layout/layout), [QBadge](https://quasar.dev/vue-components/badge), [QMenu](https://quasar.dev/vue-components/menu) | #4, #11, #12 |
| Φόρμες: register, login, post | [QForm](https://quasar.dev/vue-components/form), [QInput](https://quasar.dev/vue-components/input) | #7, #9 |
| Avatar και ανέβασμα εικόνας | [QAvatar](https://quasar.dev/vue-components/avatar), [QFile](https://quasar.dev/vue-components/file) | #7, #9 |
| Διακόπτης δημόσιο ή ιδιωτικό προφίλ | [QToggle](https://quasar.dev/vue-components/toggle) | #8 |
| Popup επιβεβαίωσης, μηνύματα λάθους | [Dialog](https://quasar.dev/quasar-plugins/dialog), [Notify](https://quasar.dev/quasar-plugins/notify) | όλα |
| Επιλογή followers σε private post | [QSelect](https://quasar.dev/vue-components/select) | #9 |
| Feed και ιστορικό chat σε κομμάτια | [QInfiniteScroll](https://quasar.dev/vue-components/infinite-scroll) | #9, #11 |
| Μέρα και ώρα event | [QDate](https://quasar.dev/vue-components/date), [QTime](https://quasar.dev/vue-components/time) | #10 |
| Bubbles στο chat | [QChatMessage](https://quasar.dev/vue-components/chat) | #11 |
| Emoji picker | Δεν υπάρχει έτοιμο. Δικό μας: [QMenu](https://quasar.dev/vue-components/menu) με μια λίστα emojis | #11 |

### Τι προσέχουμε

- Κάθε παράδειγμα, και κάθε απάντηση AI, πρέπει να είναι για Quasar 2 με Vue 3. Τα παλιά για Quasar v1 δεν δουλεύουν.
- Η εμφάνιση είναι Material Design. Αλλάζουμε μόνο τα χρώματα, στο `src/css/app.css`.
- Για το mini-framework κρατάμε τις ιδέες, όχι τον κώδικα: τα παραδείγματα του Quasar είναι `<q-btn>`, όχι σκέτο HTML.
- **Quasar MCP:** ρυθμίζουμε το `@quasar/mcp` στο AI εργαλείο μας, όπως λέει η σελίδα [AI agents](https://quasar.dev/start/ai-agents). Δεν εγκαθίσταται στο project: το ξεκινά το `npx`, και διαβάζει τις εκδόσεις του Quasar από το `node_modules`. Το Quasar project είναι στο `frontend/`, άρα από τη ρίζα του repo δίνουμε `--project frontend`. Για Claude Code: `claude mcp add quasar -- npx -y --fetch-retries=0 @quasar/mcp@latest --project frontend`. Για VS Code, Cursor και άλλα, το ίδιο σε JSON, όπως στη σελίδα. Πλήρη docs δίνει με Quasar UI v2.33+ και `@quasar/app-vite` v3.9+. Η ίδια οδηγία μπαίνει στο README (#1).

## Πώς συνδέονται τα κομμάτια

Ο browser μιλάει μόνο με τον Caddy στο frontend container. Ο Caddy δίνει τα αρχεία της Vue και στέλνει τα `/api` και `/ws` στο Go backend, που γράφει στη SQLite.

```mermaid
flowchart LR
  B[Browser] -->|localhost:3000| C
  subgraph F[frontend container]
    C[Caddy: τα αρχεία της Vue]
  end
  subgraph K[backend container]
    G[Go :8080] --> D[(SQLite: /data/social-network.db)]
  end
  C -->|/api και /ws| G
  D --- V[(volume sn-data)]
```

Μόνο ο Caddy έχει πόρτα προς τα έξω (3000). Το Go και η βάση δεν φαίνονται απευθείας από τον browser.

- **Γιατί δύο containers:** το ζητά το subject. Το audit ελέγχει με `docker ps -a` ότι υπάρχουν δύο containers και ότι δεν είναι άδεια.
- **Γιατί Caddy:** μετά το `npm run build` η Vue είναι απλά αρχεία (HTML, CSS, JS). Το Docker είναι μόνο το κουτί, και κάποιος server μέσα σε αυτό πρέπει να τα δίνει στον browser. Ο Caddy είναι αυτός ο server.
- **Μία διεύθυνση:** όλα περνούν από τον Caddy, άρα το cookie του login και το WebSocket δουλεύουν χωρίς κώδικα CORS στο Go για το website. Η desktop εφαρμογή περνά από τη λίστα `APP_ORIGINS` (#16).
- **Στην ανάπτυξη, χωρίς Docker:** τρέχουμε `go run .` και `npm run dev`. Ο dev server του Quasar κάνει την ίδια δουλειά με τον Caddy, με λίγες γραμμές στο `quasar.config.js`.

### Τι είναι ο Caddy και πώς τον στήνουμε

Ο [Caddy](https://caddyserver.com/docs/) είναι ένας web server γραμμένος σε Go. Δίνει στατικά αρχεία, περνά αιτήματα σε άλλον server (reverse proxy), και φτιάχνει μόνος του HTTPS όταν έχει domain. Ρυθμίζεται με ένα μικρό αρχείο, το `Caddyfile`. Τον προτείνει το subject.

Στο project μας κάνει τρία πράγματα, μέσα στο frontend container:

1. **Δίνει τη Vue:** τα αρχεία του `npm run build` (`dist/spa`), από τον φάκελο `/srv`.
2. **Περνά τα `/api/*` και `/ws` στο Go**, στο `backend:8080`. Το όνομα `backend` το βρίσκει το δίκτυο του Compose. Το WebSocket περνά χωρίς άλλη ρύθμιση ([reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy)).
3. **Κρατά τα routes της Vue:** με το `try_files`, ένα refresh στο `/profile/5` ανοίγει ξανά τη Vue, όχι 404.

Στήσιμο, μέρος του #1:

1. Γράφεις το `frontend/Caddyfile`, όπως στα «Τα αρχεία του Docker» παρακάτω.
2. Στο `frontend/Dockerfile`, το δεύτερο βήμα ξεκινά από `docker.io/library/caddy:2-alpine`. Αντιγράφει το `Caddyfile` στο `/etc/caddy/Caddyfile` και το `dist/spa` στο `/srv`. Το image διαβάζει αυτό το αρχείο μόνο του.
3. Στο `compose.yaml` βάζεις `ports: "3000:80"`: ο Caddy ακούει στην 80 μέσα στο container, και ο υπολογιστής στην 3000.
4. Ελέγχεις το `Caddyfile` χωρίς build, από τη ρίζα του repo:
   `docker run --rm -v "$PWD/frontend/Caddyfile:/etc/caddy/Caddyfile:ro" docker.io/library/caddy:2-alpine caddy validate --config /etc/caddy/Caddyfile`
5. Δοκιμάζεις: `./scripts/docker.sh`, μετά `curl -i http://localhost:3000/api/health`, που το απαντά το Go μέσα από τον Caddy. Στον browser, ένα refresh στο `http://localhost:3000/profile/1` ανοίγει τη Vue. Τα logs του: `docker logs frontend`.

Δεν εγκαθιστούμε Caddy στον υπολογιστή μας: υπάρχει μόνο μέσα στο image. Στην ανάπτυξη, τη δουλειά του την κάνει ο dev server του Quasar, με το proxy του `quasar.config.js`. Η διεύθυνση `:80`, χωρίς domain, σημαίνει απλό HTTP, χωρίς [αυτόματο HTTPS](https://caddyserver.com/docs/automatic-https). Γι' αυτό το cookie του login δεν έχει `Secure`.

### Τα αρχεία του Docker

`frontend/Dockerfile`: στο πρώτο βήμα η Vue γίνεται αρχεία, στο δεύτερο ο Caddy τα δίνει.

```dockerfile
FROM docker.io/library/node:24-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM docker.io/library/caddy:2-alpine
COPY Caddyfile /etc/caddy/Caddyfile
COPY --from=build /app/dist/spa /srv
```

`frontend/Caddyfile`:

```
:80 {
    @backend path /api/* /ws
    handle @backend {
        reverse_proxy backend:8080
    }
    handle {
        root * /srv
        try_files {path} /index.html
        file_server
    }
}
```

Η γραμμή `try_files` κάνει το refresh σε σελίδα όπως `/profile/5` να ανοίγει ξανά τη Vue, αντί για 404.

`frontend/quasar.config.js`, μόνο τα κομμάτια που αλλάζουμε: history mode, proxy για την ανάπτυξη, σκούρο θέμα και plugins. Χωρίς το history mode, τα URLs έχουν `#` και το `try_files` δεν χρειάζεται:

```js
build: {
  vueRouterMode: 'history',
},
devServer: {
  port: 5173,
  proxy: {
    '/api': 'http://localhost:8080',
    '/ws': { target: 'ws://localhost:8080', ws: true },
  },
},
framework: {
  config: { dark: true },
  plugins: ['Notify', 'Dialog'],
},
```

`compose.yaml`:

```yaml
services:
  backend:
    build: ./backend
    image: social-network-backend
    container_name: backend
    volumes:
      - sn-data:/data
  frontend:
    build: ./frontend
    image: social-network-frontend
    container_name: frontend
    ports:
      - "3000:80"
    depends_on:
      - backend
volumes:
  sn-data:
```

- **backend/Dockerfile:** όπως του forum. Build με CGO, γιατί το χρειάζεται το `mattn/go-sqlite3`, και τρέξιμο σε `debian:bookworm-slim` με `EXPOSE 8080`, με ολόκληρα ονόματα images (`docker.io/library/...`). Βάζουμε και το εργαλείο `sqlite3`, γιατί το audit ανοίγει τη βάση με `docker exec -it backend sqlite3 /data/social-network.db`. Τα migrations είναι μέσα στο binary, άρα δεν αντιγράφουμε τίποτα άλλο.
- **container_name:** `backend` και `frontend`, για να δουλεύουν οι εντολές του audit όπως είναι γραμμένες.
- **scripts/docker.sh (bonus):** τρέχει `docker compose up --build -d` και γράφει τη διεύθυνση. Σε PC με Podman ξεκινά πρώτα το `podman.socket`.
- **Πόρτες:** με Docker ανοίγουμε `http://localhost:3000`. Στην ανάπτυξη το Go ακούει στην 8080 και ο dev server του Quasar στην 5173, άρα δεν συγκρούονται. Το rootless Podman του lab δεν ανοίγει πόρτες κάτω από την 1024 στον υπολογιστή, γι' αυτό η 3000.

## Δομή φακέλων

Ένα repo με δύο φακέλους, `backend/` και `frontend/`, και όσο λιγότερα αρχεία γίνεται: ένα Go package για όλη τη λογική, ένα αρχείο ανά ενότητα του subject, και components μόνο για ό,τι χρησιμοποιούν δύο σελίδες. Το ίδιο δέντρο, στα αγγλικά, είναι στο `docs/resources/skeleton.md`.

```
social-network/
├── README.md                  εκκίνηση, βήματα audit (Docker και Podman), demo λογαριασμοί
├── compose.yaml               containers backend και frontend, πόρτα 3000, volume για το /data
├── .env.example               πρότυπο για τα μυστικά του OAuth (GitHub ή Google)
├── .gitignore                 ένα για όλο το repo (#1): .env, τοπική βάση, uploads, node_modules, dist
├── .gitea/                    templates για issue και PR
├── docs/
│   ├── MILESTONES.md          4 milestones, 15 issues· το διαβάζει το gitea-setup.sh
│   ├── PRD.md                 τι φτιάχνουμε και τι πρέπει να περνά το audit
│   ├── audit-walkthrough.md   κάθε ερώτηση του audit και κάθε απαίτηση του subject, βήμα βήμα (το ξαναγράφει το #13)
│   ├── boards/                Audit Board και Xtras Board, αυτόνομα HTML (#13)
│   └── resources/             subject, audit, edge cases, έρευνα του PC του lab, skeleton
├── scripts/
│   ├── docker.sh              build και εκκίνηση των δύο containers (bonus)
│   └── gitea-setup.sh         milestones, issues, merge styles, προστασία branches
├── backend/
│   ├── Dockerfile
│   ├── .dockerignore          τοπική βάση, uploads
│   ├── go.mod, go.sum
│   ├── server.go              Server: ξεκινά τα πάντα, go:embed των migrations
│   └── internal/
│       ├── db/                Database
│       │   ├── sqlite/sqlite.go
│       │   ├── sqlite/sqlite_test.go   tests για το sqlite.go και τα migrations (#2, bonus)
│       │   └── migrations/sqlite/
│       │       ├── 000001_create_accounts_tables   users, sessions
│       │       ├── 000002_create_social_tables     follows, notifications, posts, post_viewers, comments
│       │       ├── 000003_create_groups_tables     groups, group_members, events, event_responses
│       │       ├── 000004_create_chat_tables       messages, chat_reads
│       │       └── 000005_seed_data                demo: helen, kostas, lefteris (bonus)
│       └── app/               App: ΕΝΑ package, ένα αρχείο ανά ενότητα του subject
│           ├── routes.go      όλα τα routes, ένα κομμάτι ανά ενότητα
│           ├── rules.go       ποιος βλέπει τι: isFollower, canSeeProfile, canSeePost, canSeeImage, isMember, canMessage
│           ├── http.go        JSON, λάθη, sessions, έλεγχος login
│           ├── images.go      JPEG, PNG, GIF: ανέβασμα και σερβίρισμα
│           ├── http_test.go   tests για τα http.go και images.go (#3, bonus)
│           ├── rules_test.go  tests για το rules.go (#6, bonus)
│           ├── ws.go          WebSocket hub, notify()
│           ├── auth.go        register, login, logout, GitHub ή Google
│           ├── users.go       προφίλ, privacy, λίστα χρηστών, αλλαγή και διαγραφή λογαριασμού
│           ├── follow.go      follow, unfollow, αιτήματα, λίστες
│           ├── notifications.go
│           ├── posts.go       posts και comments: privacy, feed, posts χρήστη ή group, edit, delete
│           ├── groups.go      groups, προσκλήσεις, αιτήματα, μέλη, events
│           └── chat.go        ιδιωτικά και group μηνύματα, αδιάβαστα, typing, edit, delete
└── frontend/                  project του Quasar CLI
    ├── Dockerfile
    ├── .dockerignore          node_modules, dist
    ├── Caddyfile
    ├── quasar.config.js
    └── src/
        ├── api.js             fetch helper + WebSocket client
        ├── layouts/
        │   └── MainLayout.vue header: καμπανάκι με Accept/Decline, σημάδι chat, logout· drawer: links, χρήστες
        ├── router/
        │   └── routes.js
        ├── stores/
        │   └── session.js     Pinia: συνδεδεμένος χρήστης, αδιάβαστα
        ├── pages/
        │   ├── AuthPage.vue   login + register + GitHub ή Google
        │   ├── FeedPage.vue
        │   ├── ProfilePage.vue   στοιχεία, privacy, follow/unfollow, λίστες, posts
        │   ├── GroupsPage.vue
        │   ├── GroupPage.vue     posts, events, μέλη, προσκλήσεις, chat
        │   └── ChatPage.vue
        └── components/        μόνο ό,τι χρησιμοποιείται σε δύο σημεία
            ├── PostForm.vue   feed και groups
            ├── PostCard.vue   post με τα comments του· feed, προφίλ, groups
            ├── ChatBox.vue    ιδιωτικό και group chat
            ├── UserAvatar.vue εικόνα ή αρχικά· posts, λίστες People, προφίλ
            └── PeopleList.vue followers και following στο προφίλ
```

- **Τα τρία μέρη που ζητά το audit:** Server = `server.go`, App = `internal/app`, Database = `internal/db`.
- **Ένα package, το `app`.** Κάθε συνάρτηση ξεκινά με το όνομα της ενότητας, π.χ. `followCreate`, για να μη συγκρούονται ονόματα. Τα handlers βρίσκουν τη βάση από δύο μεταβλητές του package, `db` και `dataDir`, που τις ορίζει μία φορά το `app.Start`.
- **Το «ποιος βλέπει τι» γράφεται μία φορά**, στο `rules.go`, και το καλούν όλα τα άλλα αρχεία.
- **Ο φάκελος των migrations** ακολουθεί το παράδειγμα του subject, με `internal/` αντί για `pkg/`.
- **Τα δύο popups** (unfollow, δημόσιο/ιδιωτικό) γίνονται με το `$q.dialog` του Quasar, μέσα στο `ProfilePage.vue`.
- **Κοινά αρχεία:** τα `routes.go`, `routes.js`, `MainLayout.vue`, `ProfilePage.vue` και `GroupPage.vue` τα αλλάζουν πάνω από ένα issues. Κάθε issue γράφει μόνο στο δικό του σημειωμένο σημείο.

## Στήσιμο στον υπολογιστή σου

Κάθε μέλος της ομάδας τρέχει το project τοπικά και με Docker πριν πάρει το πρώτο του issue. Εγκαθιστάς μόνο τα εργαλεία του πίνακα. Τα Vue, Quasar, Vite, Vue Router και Pinia έρχονται με `npm install`, τα Go packages από το `go.mod`, και ο Caddy υπάρχει μόνο μέσα στο Docker image. Το project του Quasar το φτιάχνει μία φορά το #1 με `npm init quasar@latest` (Quasar v2, JavaScript, Quasar CLI με Vite, Pinia, CSS χωρίς Sass).

| Εργαλείο | Έκδοση | Γιατί |
| --- | --- | --- |
| Go | 1.22 ή νεότερη | Routing όπως `GET /api/posts/{id}` στο `net/http` |
| gcc | οποιαδήποτε | Το `mattn/go-sqlite3` θέλει CGO. Στα Windows χρειάζεται MinGW ή WSL. |
| Node.js | 22 ή 24 (LTS) | Quasar CLI, Vite και Vue |
| Docker με Compose | πρόσφατη | Τα δύο containers. Στα PC του lab το `docker` είναι ήδη rootless Podman. |
| sqlite3 | οποιαδήποτε | Προαιρετικό: για να κοιτάμε τη βάση, όπως το audit |

Χωρίς Docker, σε δύο terminals:

```
cd backend && go run .
cd frontend && npm install && npm run dev
```

Μετά ανοίγεις το `http://localhost:5173`. Με Docker: `./scripts/docker.sh` και `http://localhost:3000`.

### Στα PC του lab και στο audit

Το audit γίνεται σε PC του lab. Εκεί το `docker` τρέχει **rootless Podman**, το `docker compose` (Docker Compose 5.6) περνά από το `docker-compose` μέσω του socket του Podman, και δεν υπάρχει `sudo`. Go, Node και gcc υπάρχουν ήδη. Οι εκδόσεις αλλάζουν από PC σε PC: Podman 5.8 στο `lab-r06-s15` (2026-11-19), 6.1 στο `lab-r05-s06` (2026-11-23). Λεπτομέρειες στην έρευνα `docs/resources/zone01-lab-pc.md`.

Τα βήματα του audit, όπως θα τα γράφει το README:

1. Εκκίνηση: `./scripts/docker.sh`. Σε PC με Podman το script τρέχει πρώτα `systemctl --user start podman.socket`, χωρίς `sudo`.
2. Containers: το `docker ps -a --size` δείχνει `backend` και `frontend`, και τα δύο με μέγεθος πάνω από μηδέν.
3. Εφαρμογή: `http://localhost:3000`.
4. Βάση: `docker exec -it backend sqlite3 /data/social-network.db`, μετά `.tables` και `SELECT version, dirty FROM schema_migrations;`.
5. Demo λογαριασμοί: `helen@test.com`, `kostas@test.com` και `lefteris@test.com`, όλοι με κωδικό `password123`.
6. Σταμάτημα: `docker compose down`.
7. Καθαρή βάση για νέο audit: `docker compose down -v`, μετά `./scripts/docker.sh`. Τα migrations και το seed τρέχουν ξανά.

Το #1 τρέχει πρώτα το preflight script της έρευνας (§11) σε PC του lab, μετά αυτά τα βήματα, και διορθώνει το README όπου μια εντολή διαφέρει. Το #13 τα ξανατρέχει πριν το release.

Η `hmim` έτρεξε το #1 στο `lab-r05-s06` (2026-11-23): τα βήματα 1, 2, 3, 6 και 7 δουλεύουν όπως είναι γραμμένα, χωρίς `sudo`. Το `docker compose` δουλεύει μέσω του socket του Podman, και το `docker.sh` ξεκινά το `podman.socket` όταν είναι σταματημένο. Κάθε `docker compose` τυπώνει πρώτα τη γραμμή `>>>> Executing external compose provider`: είναι μήνυμα του Podman, όχι λάθος.

Τι το κάνει να δουλεύει σε PC του lab:

- **Πόρτες από 1024 και πάνω.** Το rootless Podman δεν ανοίγει τις 80 και 443, γι' αυτό το frontend είναι στην 3000 και το backend στην 8080.
- **`container_name: backend` και `frontend`** στο `compose.yaml`, για να δουλεύουν οι εντολές του audit όπως είναι γραμμένες.
- **Ολόκληρα ονόματα images, με βάση Debian**, π.χ. `docker.io/library/golang:1.26-bookworm`. Η cache του lab για το `docker.io` και το Debian απαντούσαν πάντα. Το archive του Ubuntu ήταν κλειστό για λίγο.
- **Named volume για το `/data`, όχι bind mount.** Στο rootless Podman ο χρήστης 10001 του container γίνεται άλλος χρήστης στον υπολογιστή, και δεν μπορεί να γράψει σε φάκελο του host.

## Βάση δεδομένων και migrations

Χρειαζόμαστε 13 πίνακες σε 4 migrations, ένα ανά ομάδα πινάκων, και ένα bonus migration με demo δεδομένα. Όλους τους πίνακες τους γράφει το #2 και το seed το #5, άρα δύο άνθρωποι δεν φτιάχνουν ποτέ τον ίδιο αριθμό migration.

| Migration | Πίνακες | Τι κρατάνε | Issue |
| --- | --- | --- | --- |
| 000001_create_accounts_tables | `users`, `sessions` | email, κωδικός (bcrypt), όνομα, επώνυμο, γέννηση, avatar, nickname, about me, δημόσιο/ιδιωτικό. Sessions: id του cookie, χρήστης, λήξη | #2 |
| 000002_create_social_tables | `follows`, `notifications`, `posts`, `post_viewers`, `comments` | follow `pending` ή `accepted`. Ειδοποιήσεις: σε ποιον, τύπος, από ποιον, id αναφοράς, διαβάστηκε. Posts: συντάκτης, κείμενο, εικόνα, privacy, `group_id`, `edited_at`. Ποιοι followers βλέπουν ένα private post. Comments με εικόνα και `edited_at` | #2 |
| 000003_create_groups_tables | `groups`, `group_members`, `events`, `event_responses` | group: δημιουργός, τίτλος, περιγραφή. Μέλη: `invited`, `requested` ή `member`. Events: τίτλος, περιγραφή, μέρα και ώρα. Απαντήσεις: `going` ή `not_going` | #2 |
| 000004_create_chat_tables | `messages`, `chat_reads` | Μηνύματα: αποστολέας, παραλήπτης ή group, κείμενο, `edited_at`. Για κάθε χρήστη και κάθε chat (ιδιωτικό ή group): το τελευταίο μήνυμα που διάβασε (`last_read_id`). Αδιάβαστα είναι τα μηνύματα μετά από αυτό, από άλλον αποστολέα | #2 |
| 000005_seed_data (bonus) | – | helen, kostas και lefteris (`@test.com`, κωδικός `password123`) με τα groups, τα posts, τα comments και τα μηνύματά τους. Δες «Demo λογαριασμοί» | #5 |

- **Το `sqlite.go` ανοίγει τη βάση και τρέχει τα migrations κάθε φορά που ξεκινά ο server.** Αν δεν υπάρχει κάτι καινούργιο, δεν κάνει τίποτα. Τα migrations είναι μέσα στο binary: `go:embed` στο `server.go`, πηγή `iofs` στο golang-migrate.
- **Ρυθμίσεις σύνδεσης:** foreign keys ανοιχτά, WAL και busy timeout, για να μην κλειδώνει η βάση όταν γράφουν δύο αιτήματα μαζί.
- **Δεν αλλάζουμε ποτέ migration που έχει μπει στο `dev`.** Για οποιαδήποτε αλλαγή γράφουμε νέο, π.χ. το 000006.
- **Όταν σβήνεται κάτι, σβήνονται και όσα εξαρτώνται από αυτό.** Τα foreign keys έχουν `ON DELETE CASCADE`: ένα post παίρνει μαζί του τα comments και τους `post_viewers`, ένας χρήστης παίρνει τα πάντα δικά του. Τα αρχεία εικόνων τα σβήνει ο κώδικας Go, γιατί η βάση δεν τα βλέπει.
- **Οι εικόνες δεν μπαίνουν στη βάση.** Αποθηκεύονται στο `/data/uploads`, και η βάση κρατάει μόνο το όνομα του αρχείου. Δεχόμαστε JPEG, PNG και GIF. Γι' αυτό το seed δεν έχει εικόνες: ένα migration δεν φτιάχνει αρχεία.
- **Η βάση είναι το αρχείο `/data/social-network.db`** μέσα στο volume, άρα μένει όταν ξαναφτιάχνουμε τα containers. Το `docker compose down -v` τη σβήνει.
- **Ρυθμίσεις:** το Go διαβάζει το `PORT` (8080) και το `DATA_DIR`. Χωρίς Docker το `DATA_DIR` είναι `data`, μέσα στο `backend/`. Στο Docker είναι `/data`, από το `ENV` του `backend/Dockerfile`.
- **Δημόσιο ή ιδιωτικό:** το `is_public` δεν έχει default. Ο χρήστης το διαλέγει στο register.
- **Λογαριασμός OAuth:** όλα τα υποχρεωτικά πεδία του register είναι `NOT NULL` και στη βάση. Το GitHub και το Google δεν τα δίνουν όλα, π.χ. τη γέννηση. Γι' αυτό ένας νέος χρήστης OAuth συμπληρώνει τα υπόλοιπα, και τον κωδικό, σε μια φόρμα πριν φτιαχτεί ο λογαριασμός (#7).

## Κανόνες API και WebSocket

Όλο το REST είναι κάτω από το `/api` και μιλάει JSON. Το WebSocket είναι στο `/ws`. Η λίστα των endpoints είναι πρώτη πρόταση: κάθε issue οριστικοποιεί τα δικά του endpoints, και ελέγχονται στο review.

### Κοινοί κανόνες

- **Login:** cookie `sn_session` (HttpOnly, SameSite=Lax, 7 μέρες). Όλα τα `/api` εκτός από register, login, health και τα routes του OAuth θέλουν login, αλλιώς απαντούν `401`.
- **Πολλοί browsers:** ένας χρήστης μένει συνδεδεμένος σε κάθε browser όπου έκανε login, μέχρι να κάνει logout εκεί. Δεν κρατάμε τον κανόνα «ένα session ανά χρήστη» του real-time-forum. Κρατάμε το πολύ 10 sessions ανά χρήστη, και το παλιότερο τελειώνει πρώτο.
- **Λάθη:** σωστό status code και `{"error": "μήνυμα", "fields": {...}}`. Δες «Λάθη».
- **Εικόνες:** οι φόρμες με εικόνα στέλνουν `multipart/form-data`. Οι εικόνες ανοίγουν από το `/api/images/{όνομα}`.
- **Μεγάλες λίστες** (feed, μηνύματα) φορτώνουν σε κομμάτια: `?before=<id>&limit=<n>`. Το feed φορτώνει 20 posts τη φορά και το ιστορικό του chat 10 μηνύματα.
- **Το «ποιος βλέπει τι» το ελέγχει πάντα το Go**, όχι μόνο η Vue: ιδιωτικά προφίλ, posts, groups, chat.

### Λάθη

Κάθε λάθος είναι JSON:

```json
{"error": "Check the form.", "fields": {"email": "Already used."}}
```

- Το `error` είναι σύντομο μήνυμα για τον χρήστη, και υπάρχει πάντα.
- Το `fields` είναι προαιρετικό: λέει ποια πεδία της φόρμας είναι λάθος. Το χρησιμοποιούν μόνο τα `400` και `409`.

| Status | Πότε |
| --- | --- |
| `400` | Λάθος δεδομένα. Το `fields` λέει ποιο πεδίο. Λάθος τρέχων κωδικός στην αλλαγή κωδικού είναι επίσης `400`, στο πεδίο `current_password`. |
| `401` | Δεν έχεις κάνει login. Επίσης λάθος email ή κωδικός στο login, με ένα μήνυμα για τα δύο. |
| `403` | Το βλέπεις, αλλά δεν είναι δικό σου. |
| `404` | Δεν υπάρχει, ή δεν το βλέπεις. Επίσης άγνωστο path κάτω από `/api`. |
| `405` | Λάθος method για αυτό το path. |
| `409` | Υπάρχει ήδη, π.χ. email που χρησιμοποιείται. |
| `413` | Το body ή το αρχείο είναι πολύ μεγάλο. Όρια: 1 MB JSON, 10 MB εικόνα. |
| `415` | Η εικόνα δεν είναι JPEG, PNG ή GIF. |
| `500` | Λάθος του server. Ο χρήστης βλέπει «Something went wrong.». Οι λεπτομέρειες πηγαίνουν μόνο στο log. |

Κοινές συναρτήσεις στο `internal/app/http.go` (#3):

- `writeJSON`: στέλνει απάντηση JSON.
- `writeError`: στέλνει λάθος στη μορφή πιο πάνω.
- `requireLogin`: ελέγχει το session και απαντά `401` αν δεν υπάρχει.
- `recoverPanic`: πιάνει ένα panic του Go και απαντά `500` με το ασφαλές μήνυμα.
- `notFound`: απαντά σε άγνωστο path του `/api` με JSON `404`, όχι HTML.

Στον browser, στο `frontend/src/api.js` (#4):

- Ένα `401` καθαρίζει το session και ανοίγει το login. Η φόρμα του login δείχνει το δικό της `401` ως μήνυμα.
- Τα λάθη του `fields` φαίνονται κάτω από το σωστό πεδίο.
- Τα υπόλοιπα λάθη φαίνονται με `Notify`.
- Αν αποτύχει μια ενέργεια μέσω WebSocket, ο server στέλνει μήνυμα `error` και η σελίδα το δείχνει με `Notify`.
- Το όριο μεγέθους (1 MB JSON, 10 MB εικόνα) είναι πρώτη πρόταση.

### Ποιος βλέπει τι

Το audit δοκιμάζει πολλές γραμμές του πίνακα με δύο browsers. Follower σημαίνει αίτημα που έγινε accept, όχι αίτημα σε αναμονή. Όλοι οι έλεγχοι είναι γραμμένοι μία φορά, στο `rules.go`.

| Τι | Ποιος το βλέπει |
| --- | --- |
| Δημόσιο προφίλ: όλα τα στοιχεία του register εκτός από τον κωδικό (και το email), posts, followers και following. Το email δεν φαίνεται πουθενά αλλού. | Όλοι οι συνδεδεμένοι χρήστες |
| Ιδιωτικό προφίλ | Ο κάτοχος και οι followers του. Οι άλλοι βλέπουν μόνο όνομα, avatar και κουμπί follow. |
| Post public | Όλοι οι συνδεδεμένοι χρήστες |
| Post almost private | Ο συντάκτης και οι followers του |
| Post private | Ο συντάκτης και οι followers που διάλεξε |
| Comments | Όποιος βλέπει το post |
| Εικόνα ενός post ή comment | Όποιος βλέπει το post |
| Avatar | Όλοι οι συνδεδεμένοι χρήστες |
| Posts, comments, events και chat ενός group | Μόνο τα μέλη του |
| Λίστα όλων των groups | Όλοι οι συνδεδεμένοι χρήστες, για να στείλουν αίτημα |
| Ιδιωτικό μήνυμα | Επιτρέπεται αν ο ένας ακολουθεί τον άλλο |

Το «ποιος αλλάζει ή σβήνει» είναι ξεχωριστός κανόνας στο `rules.go`: μόνο ο συντάκτης ενός post ή comment, ο αποστολέας ενός μηνύματος, και ο κάτοχος ενός λογαριασμού. Δες «Edit και delete».

### Ασφάλεια και καλές πρακτικές

- **SQL μόνο με `?` placeholders**, ποτέ με κολλημένα strings.
- **Εικόνες:** ο τύπος ελέγχεται από το περιεχόμενο του αρχείου (`http.DetectContentType`), όχι από την κατάληξη, με όριο μεγέθους (π.χ. 10 MB). Το όνομα του αρχείου το φτιάχνει ο server.
- **Vue:** το κείμενο των χρηστών μπαίνει με `{{ }}`, ποτέ με `v-html`.
- **WebSocket:** κρατάμε τον έλεγχο Origin του gorilla. Ποτέ `CheckOrigin` που επιστρέφει πάντα `true`. Όριο 16 KB ανά μήνυμα (`SetReadLimit`).
- **Έλεγχος ασφαλείας (#14, bonus):** δοκιμάζουμε την εφαρμογή με το [OWASP Top 10:2025](https://top10.owasp.org/2025/). Το audit ελέγχει μόνο λίγα σημεία: login, sessions, ιδιωτικά προφίλ και chat.
- **Τίποτα μυστικό στο git:** ένα `.gitignore` για όλο το repo, από το #1, με `.env`, `*.db`, `uploads/`, `node_modules/` και `dist/`. Κανένα άλλο issue δεν το αλλάζει.
- **Πριν από κάθε PR:** το `gofmt`, το `go vet` και το `go test ./...` περνούν στο backend.

### Endpoints ανά issue

| Issue | Endpoints |
| --- | --- |
| #1 Docker and run | `GET /api/health` |
| #3 HTTP and images | `GET /api/images/{όνομα}` |
| #7 Auth | `POST /api/register`, `POST /api/login`, `POST /api/logout`, `GET /api/me`. Bonus: `GET /api/auth/{github ή google}` και το callback του |
| #8 Profile and followers | `GET /api/users`, `GET /api/users/{id}`, `PUT /api/me/privacy`, `POST /api/users/{id}/follow`, `DELETE /api/users/{id}/follow`, `POST /api/follow-requests/{userId}/accept` (και `/decline`), `GET /api/users/{id}/followers`, `GET /api/users/{id}/following`, `PUT /api/me` (αλλαγή στοιχείων), `PUT /api/me/password`, `DELETE /api/me` (διαγραφή λογαριασμού) |
| #9 Posts and comments | `GET /api/feed`, `POST /api/posts`, `GET /api/users/{id}/posts`, `GET` και `POST /api/groups/{id}/posts`, `GET /api/posts/{id}/comments`, `POST /api/posts/{id}/comments`, `PUT /api/posts/{id}`, `DELETE /api/posts/{id}`, `PUT /api/comments/{id}`, `DELETE /api/comments/{id}` |
| #10 Groups and events | `GET /api/groups`, `POST /api/groups`, `GET /api/groups/{id}`, `POST /api/groups/{id}/invite`, `POST /api/groups/{id}/invitation/accept` (και `/decline`), `POST /api/groups/{id}/join`, `POST /api/groups/{id}/requests/{userId}/accept` (και `/decline`), `GET` και `POST /api/groups/{id}/events`, `PUT /api/events/{id}/response`, `DELETE /api/groups/{id}` (ο δημιουργός), `POST /api/groups/{id}/leave` (τα άλλα μέλη) |
| #11 Chat | `GET /api/chats` (με τα αδιάβαστα κάθε chat), `GET /api/chats/users/{id}/messages`, `GET /api/chats/groups/{id}/messages`, `POST /api/chats/users/{id}/read`, `POST /api/chats/groups/{id}/read`. Η αποστολή γίνεται με WebSocket. `PUT /api/messages/{id}`, `DELETE /api/messages/{id}` |
| #12 Notifications | `GET /api/notifications`, `POST /api/notifications/read` |

### Edit και delete

Ο συντάκτης αλλάζει ή σβήνει τα δικά του posts, comments και μηνύματα. Ο κάτοχος αλλάζει ή σβήνει τον λογαριασμό του. Το Go ελέγχει πάντα ποιος ζητά την αλλαγή, όχι μόνο η Vue.

| Τι | Endpoints | Ποιος | Τι αλλάζει | Issue |
| --- | --- | --- | --- | --- |
| Post (και post group) | `PUT /api/posts/{id}`, `DELETE /api/posts/{id}` | Ο συντάκτης | Κείμενο, privacy και followers του private post. Η εικόνα μένει. | #9 |
| Comment | `PUT /api/comments/{id}`, `DELETE /api/comments/{id}` | Ο συντάκτης | Κείμενο | #9 |
| Μήνυμα (ιδιωτικό ή group) | `PUT /api/messages/{id}`, `DELETE /api/messages/{id}` | Ο αποστολέας | Κείμενο | #11 (bonus) |
| Λογαριασμός | `PUT /api/me`, `PUT /api/me/password`, `DELETE /api/me` | Ο κάτοχος | Όλα τα πεδία του register εκτός από τον κωδικό. Ο κωδικός αλλάζει μόνο από το `/password`. | #8 |
| Group: σβήσιμο | `DELETE /api/groups/{id}` | Ο δημιουργός | Σβήνει το group με ό,τι έχει μέσα: μέλη, posts, comments, events, μηνύματα, ειδοποιήσεις και εικόνες. | #10 |
| Group: αποχώρηση | `POST /api/groups/{id}/leave` | Κάθε μέλος εκτός από τον δημιουργό | Σβήνει τη συμμετοχή και τις απαντήσεις του στα events του group. Τα posts, τα comments και τα μηνύματά του μένουν. Το #12 σβήνει και τις ειδοποιήσεις `group_event` του για αυτό το group. | #10 |

- **Λάθη:** `403` αν βλέπεις το αντικείμενο αλλά δεν είναι δικό σου. `404` αν δεν υπάρχει ή δεν το βλέπεις.
- **Edit:** το Go γράφει `edited_at`, και η Vue δείχνει «edited» δίπλα στο κείμενο.
- **Delete post:** σβήνει και τα comments του, τους `post_viewers`, τις εικόνες (αρχεία) και τις ειδοποιήσεις που το αφορούν.
- **Κωδικός:** το `PUT /api/me/password` και το `DELETE /api/me` θέλουν τον τρέχοντα κωδικό στο body. Μετά την αλλαγή κωδικού τελειώνουν τα άλλα sessions του χρήστη.
- **Popup επιβεβαίωσης:** κάθε delete ρωτά πρώτα, με το `$q.dialog` του Quasar.
- **Delete λογαριασμού:** σβήνει τον χρήστη και όλα τα δικά του: posts, comments, μηνύματα, follows, ειδοποιήσεις και συμμετοχές σε groups. Σβήνει και τα groups που δημιούργησε, με ό,τι έχουν μέσα (αποφασίστηκε, χωρίς επιπλέον κώδικα: το `groups.creator_id` έχει `ON DELETE CASCADE`). Το popup γράφει ποια groups θα φύγουν. Τελειώνουν τα sessions του και κλείνουν τα WebSocket του.
- **Ο δημιουργός δεν αποχωρεί από το group του:** μπορεί μόνο να το σβήσει. Τα υπόλοιπα μέλη αποχωρούν με το `leave`. Αν ο δημιουργός καλέσει το `leave`, παίρνει `403` με μήνυμα να σβήσει το group.
- **Live:** το edit και το delete ενός μηνύματος φτάνουν σε όλα τα tabs με WebSocket (`chat.updated`, `chat.deleted`).

### Μηνύματα WebSocket

Μία σύνδεση ανά tab, με έλεγχο login τη στιγμή της σύνδεσης. Κάθε μήνυμα είναι JSON `{"type": "...", "data": {...}}`, όπως στο real-time-forum.

| type | Από → προς | data | Issue |
| --- | --- | --- | --- |
| `error` | server → browser | `message` | #6 |
| `notification.new` | server → browser | η νέα ειδοποίηση | #6 |
| `notifications.read` | server → browser | τίποτα: όλες οι ειδοποιήσεις του χρήστη διαβάστηκαν | #12 |
| `notifications.changed` | server → browser | τίποτα: σβήστηκαν ειδοποιήσεις του χρήστη· το καμπανάκι φορτώνει ξανά | #12 |
| `chat.send` | browser → server | `to` ή `group_id`, `content` | #11 |
| `chat.message` | server → browser | το μήνυμα όπως αποθηκεύτηκε | #11 |
| `chat.updated` | server → browser | το μήνυμα μετά το edit | #11 (bonus) |
| `chat.deleted` | server → browser | `id` του μηνύματος και το chat του | #11 (bonus) |
| `chat.read` | server → browser | το chat που διαβάστηκε: `peer_id` ή `group_id` | #11 |
| `typing` | browser → server | `to`, `active` | #11 |
| `typing` | server → browser | `from`, `nickname`, `active` | #11 |

- **Τέλος session:** στο logout και στην αλλαγή κωδικού κλείνουν τα tabs των sessions που τελειώνουν.
- **Ιδιωτικό μήνυμα** επιτρέπεται μόνο αν ο ένας ακολουθεί τον άλλο. Ο server το ελέγχει, το αποθηκεύει και το στέλνει και στους δύο, σε όλα τα tabs τους.
- **Group chat** μόνο για μέλη του group.
- **Typing** μόνο στα ιδιωτικά chat, με τον ίδιο έλεγχο με τα μηνύματα. Δεν αποθηκεύεται τίποτα.
- **Αδιάβαστα:** όταν ανοίγει ένα chat, η σελίδα καλεί το `POST /api/chats/.../read`. Ο server στέλνει `chat.read` σε όλα τα tabs του χρήστη, και το σημάδι του chat μηδενίζει παντού.
- **Ειδοποιήσεις και μηνύματα φαίνονται διαφορετικά**, όπως ζητά το subject: οι ειδοποιήσεις στο καμπανάκι, τα νέα μηνύματα με δικό τους σημάδι στο chat.

### Ειδοποιήσεις

Κάθε ειδοποίηση αποθηκεύεται στη βάση και φτάνει live με `notification.new`. Τη φτιάχνει το issue του feature με το `notify()`. Το καμπανάκι (#12) δείχνει πόσες δεν έχουν διαβαστεί, και από αυτό γίνονται τα accept και decline: δεν υπάρχει ξεχωριστή σελίδα για αιτήματα.

| Είδος | Ποιος τη λαμβάνει | Πότε | Τι κάνει από την ειδοποίηση | Issue |
| --- | --- | --- | --- | --- |
| `follow_request` | Ο ιδιωτικός χρήστης | Κάποιος στέλνει αίτημα follow | Accept ή decline | #8 |
| `follow_accepted` (bonus) | Αυτός που έστειλε το αίτημα | Το αίτημα έγινε accept | Ανοίγει το προφίλ | #8 |
| `group_invite` | Ο καλεσμένος | Ένα μέλος τον καλεί σε group | Accept ή decline | #10 |
| `group_request` | Ο δημιουργός του group | Κάποιος ζητά να μπει | Accept ή decline | #10 |
| `group_event` | Τα μέλη του group, εκτός από αυτόν που το έφτιαξε | Νέο event | Ανοίγει το event, Going ή Not going | #10 |
| `group_invite_accepted` (bonus) | Τα μέλη που έστειλαν την πρόσκληση | Η πρόσκληση έγινε accept | Ανοίγει το group | #15 |
| `group_request_accepted` (bonus) | Αυτός που ζήτησε να μπει | Το αίτημα έγινε accept | Ανοίγει το group | #15 |

## Οργάνωση ομάδας

Μετά την ψηφοφορία ζητήθηκαν μεγάλες δουλειές και λιγότερα reviews. Γι' αυτό: 12 μεγάλα issues σε σειρά, όλοι δουλεύουν σε όλα τα modules, και μία μόνο lead και reviewer, η `hmim`. Κανένας δεν έχει δικό του module.

### Ρόλοι

| Ποιος | Τι κάνει |
| --- | --- |
| `hmim` | Lead και μόνη reviewer. Μόνο η `hmim` κάνει merge και commit στα `main` και `dev`, χωρίς PR. Γράφει το `docs/MILESTONES.md` και τρέχει το `scripts/gitea-setup.sh` πριν το #1. Κάνει review και merge σε κάθε PR. |
| Όλοι οι άλλοι | Παίρνουν issues με τη σειρά. Για κάθε issue φτιάχνουν branch `<username>/<n>` και ανοίγουν PR προς το `dev`. Δεν κάνουν merge. |

Κανόνες:

- **Issue = το Go και η Vue μαζί.** Κανείς δεν περιμένει «τον άνθρωπο του backend».
- **Παίρνεις το ανοιχτό issue με τον μικρότερο αριθμό που έχει όλα τα «Χρειάζεται» του στο `dev`.** Ένα κομμάτι με *μετά το #N* γίνεται τελευταίο, όταν μπει το #N.
- **Κάθε issue έχει δικά του ολόκληρα αρχεία.** Στα λίγα κοινά αρχεία γράφει μόνο στο δικό του σημειωμένο σημείο.
- **Όταν τελειώνεις, παίρνεις το επόμενο ελεύθερο issue**, από οποιοδήποτε milestone.
- **Τα issues είναι στα αγγλικά, σύντομα και απλά**, με templates από προηγούμενα projects και To do ανά αρχείο (δες «Πώς γράφουμε ένα issue»).

## Milestones και issues

15 issues σε 4 milestones, περίπου 38,5 ανθρωποημέρες. Η μεγαλύτερη αλυσίδα, 1 → 3 → 7 → 10 → 12 → 13, είναι περίπου 15,5 εργάσιμες μέρες. Κάθε issue χρειάζεται μόνο issues από προηγούμενο milestone ή από το ίδιο.

| Milestone | Issues | Κλείνει όταν | Ανθρωποημέρες | Τελειώνει περίπου τη μέρα |
| --- | --- | --- | --- | --- |
| M1 Base | #1–#4 | τα δύο containers τρέχουν σε PC του lab· υπάρχουν όλοι οι πίνακες· ανοίγει το άδειο Quasar | 6,5 | 3,5 |
| M2 Accounts and data | #5–#7 | register και login, και με GitHub ή Google· demo δεδομένα· WebSocket hub και κανόνες | 6,5 | 6,5 |
| M3 Social network | #8–#12 | κάθε feature του subject, και edit και delete | 21 | 13,5 |
| M4 Release | #13–#15 | το audit περνά σε PC του lab· v1.0.0 στο Gitea | 4,5 | 15,5 |

### Τα 15 issues

Το branch κάθε issue είναι `<username>/<n>`, όπου `<n>` ο αριθμός του issue, π.χ. `kostas/9` για το #9. Το slug μένει για τον τίτλο του PR, π.χ. `feat(posts): posts and comments`. Ένα κομμάτι με *μετά το #N* γίνεται τελευταίο, όταν μπει το #N.

| # | M | Issue (slug) | Αρχεία | Τι καλύπτει | Χρειάζεται | Μέρες |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | M1 | Docker and run (`docker`) | και τα δύο `Dockerfile` και `.dockerignore`, `Caddyfile`, `compose.yaml`, `scripts/docker.sh`, `.gitignore`, `go.mod`, ένα πρώτο `server.go` που απαντά στο `/api/health`, το project του Quasar | δύο images και containers, `backend` και `frontend`· `sqlite3` στο backend· ο Caddy στην 3000 δίνει την εφαρμογή και στέλνει `/api` και `/ws` στο Go· volume για το `/data`· τρέχει με Docker και με το rootless Podman του lab. Σε PC του lab: πρώτα το preflight script της έρευνας (§11), μετά τα βήματα, και διόρθωση του README. **Bonus:** `docker.sh` | – | 1,5 |
| 2 | M1 | Database (`database`) | `server.go`, `go.sum`, `sqlite.go`, migrations 000001–000004 | εκκίνηση και σταμάτημα· `DATA_DIR`· migrations μέσα στο binary, στην εκκίνηση· όλοι οι πίνακες. **Bonus:** tests για το `sqlite.go` και τα migrations (`sqlite_test.go`) | 1 | 1,5 |
| 3 | M1 | HTTP and images (`http`) | `routes.go`, `http.go`, `images.go` | sessions, cookie και έλεγχος login· JSON και λάθη (`writeJSON`, `writeError`, `requireLogin`, `recoverPanic`, `notFound`)· paging με `readPage`· ανέβασμα και σερβίρισμα JPEG, PNG, GIF· ένα σημειωμένο σημείο στο `routes.go` για κάθε επόμενο issue. **Bonus:** tests για τα helpers και τις εικόνες (`http_test.go`). *Μετά το #2:* το `server.go` σερβίρει το `app.Routes()` | 1 | 2 |
| 4 | M1 | Frontend base (`frontend-base`) | `quasar.config.js`, `api.js`, `router/routes.js`, `stores/session.js`, `layouts/MainLayout.vue` | dev proxy, σκούρο θέμα, Notify και Dialog· fetch και WebSocket client από το real-time-forum, με χειρισμό των λαθών (`401` προς το login, λάθη ανά πεδίο, `Notify`)· history mode· header και links στο drawer. Τον έλεγχο login στις σελίδες και το logout τα κάνει το #7 | 1 | 1,5 |
| 5 | M2 | Demo seed (`seed`) | `000005_seed_data` | οι λογαριασμοί και οι σχέσεις του πίνακα «Demo λογαριασμοί», όλοι με κωδικό `password123`· posts και στα τρία επίπεδα privacy· posts σε groups· comments και στα δύο· ιδιωτικά και group μηνύματα· οι ειδοποιήσεις για όσα περιμένουν. Χωρίς εικόνες. **Bonus:** seed migration | 2 | 1,5 |
| 6 | M2 | Rules and realtime (`rules-realtime`) | `rules.go`, `rules_test.go`, `ws.go` | isFollower, canSeeProfile, canSeePost, canSeeImage, isMember, canMessage· WebSocket hub: όλα τα tabs ενός χρήστη, αποστολή σε χρήστη ή σε λίστα, `notify()`. **Bonus:** tests για τους κανόνες (`rules_test.go`) | 2, 3 | 2 |
| 7 | M2 | Auth (`auth`) | `auth.go`, `.env.example`, `pages/AuthPage.vue` | register με όλα τα πεδία του subject, avatar και δημόσιο ή ιδιωτικό προφίλ· login με email· logout. **Bonus:** login με GitHub ή Google· ένας νέος χρήστης συμπληρώνει πρώτα τα υπόλοιπα πεδία του register. Επίσης ο έλεγχος login στις σελίδες (`router/index.js`) και το κουμπί logout | 2, 3, 4 | 3 |
| 8 | M3 | Profile and followers (`profile-followers`) | `users.go`, `follow.go`, `pages/ProfilePage.vue`, λίστα χρηστών στο drawer του `MainLayout` | όλα τα στοιχεία του register εκτός από τον κωδικό· δημόσιο/ιδιωτικό· followers και following· follow (αμέσως σε δημόσιο, αίτημα σε ιδιωτικό), accept/decline, unfollow· αλλαγή στοιχείων και κωδικού· διαγραφή λογαριασμού. **Bonus:** popups επιβεβαίωσης για unfollow και privacy· μία ειδοποίηση παραπάνω (π.χ. «ο Χ δέχτηκε το αίτημά σου») | 6, 7 | 5 |
| 9 | M3 | Posts and comments (`posts`) | `posts.go`, `PostForm.vue`, `PostCard.vue`, `pages/FeedPage.vue`, τα posts στο `ProfilePage.vue` | posts και comments με εικόνα ή GIF· public, almost private, private· feed· τα posts ενός χρήστη· posts σε groups με `group_id`· edit και delete για posts και comments. **Bonus:** comments ανά 10. *Μετά το #8:* επιλογή followers για private post, τα posts στο προφίλ | 6, 7 | 4,5 |
| 10 | M3 | Groups and events (`groups`) | `groups.go`, `pages/GroupsPage.vue`, `pages/GroupPage.vue` | νέο group· λίστα όλων· πρόσκληση από κάθε μέλος· accept/decline πρόσκλησης· αιτήματα που δέχεται ή απορρίπτει ο δημιουργός· μέλη· events με going/not going· `notify()` για προσκλήσεις, αιτήματα και events· ο δημιουργός σβήνει το group, και τα άλλα μέλη αποχωρούν. *Μετά το #8:* πρόσκληση από τους followers σου. *Μετά το #9:* τα posts του group | 6, 7 | 5 |
| 11 | M3 | Chat (`chat`) | `chat.go`, `pages/ChatPage.vue`, `ChatBox.vue`, σημάδι chat στο `MainLayout`, chat στο `GroupPage.vue` | ιδιωτικό chat μόνο αν ο ένας ακολουθεί τον άλλο· live παράδοση· ιστορικό, αδιάβαστα, emojis. **Bonus:** edit και delete μηνυμάτων, typing. *Μετά το #10:* το chat room του group | 6, 7 | 4,5 |
| 12 | M3 | Notifications (`notifications`) | `notifications.go`, καμπανάκι στο `MainLayout` | σε κάθε σελίδα, χωριστά από το σημάδι του chat· λίστα και «διαβάστηκε»· Accept/Decline για αιτήματα follow, προσκλήσεις και αιτήματα group | 8, 10 | 2 |
| 13 | M4 | Release (`release`) | `README.md`, `docs/audit-walkthrough.md`, Audit Board, Xtras Board | τα βήματα audit του README σε PC του lab· όλο το audit και τα extras· ενημέρωση του `docs/audit-walkthrough.md` ώστε να ταιριάζει με την εφαρμογή. Το #13 **φτιάχνει τα δύο boards** ενώ τρέχει όλο το audit σε PC του lab, άρα τα ονόματα κουμπιών, σελίδων και μηνυμάτων είναι από την πραγματική εφαρμογή. Είναι αυτόνομα αρχεία HTML στο `docs/boards/`, με online link που μοιράζεται στην ομάδα (claude.ai artifact, το ανεβάζει η `hmim`)· τα links μπαίνουν στο README και στο `docs/PRD.md`. Κανόνες και για τα δύο: οδηγίες στα ελληνικά· κάθε ερώτηση του audit αυτούσια, στα αγγλικά, όπως στο `audit.md`· αναλυτικά βήματα με links, εντολές και στοιχεία λογαριασμών για copy-paste, όπου χρειάζονται· μόνο οι τρεις demo λογαριασμοί του seed (και ένας νέος μόνο για τον έλεγχο του register). **Audit Board:** κάθε ερώτηση του audit και κάθε απαίτηση του subject. **Xtras Board:** τα extras μας (edit και delete, σβήσιμο και αποχώρηση από group, typing, αδιάβαστα, λάθη) και τα ★ του `edge-cases.md`. Διορθώσεις, `dev` → `main`· το release v1.0.0 και οι σημειώσεις του, γραμμένα στο Gitea (χωρίς αρχείο στο repo) | 1–12 | 2 |
| 14 | M4 | Security check (`security`) | `server.go`, `Caddyfile`, `auth.go`, `ws.go`, `PRD.md`, `edge-cases.md` | έλεγχος με το OWASP Top 10:2025· κλείνει τέσσερα κενά: αργοί clients, security headers, άπειρα λάθος logins, γραμμές στο log. **Bonus:** όλο το issue· το #13 δεν το περιμένει | 7, 8 | 1,5 |
| 15 | M4 | Group accepted notifications (`group-accepted`) | `000008_group_accepted_notifications`, `groups.go`, `notifications.go`, καμπανάκι στο `MainLayout` | ειδοποίηση όταν γίνεται accept μια πρόσκληση ή ένα αίτημα group, όπως το `follow_accepted`. **Bonus:** όλο το issue· το #13 δεν το περιμένει | 12 | 1 |

Κοινά αρχεία: το #1 φτιάχνει τα `server.go`, `go.mod`, `README.md` και το project του Quasar. Το #3 φτιάχνει το `routes.go`, και το #4 τα `router/routes.js` και `MainLayout.vue`, με ένα σημειωμένο σημείο για κάθε επόμενο issue.

### Demo λογαριασμοί

Το #5 τα φτιάχνει, και τα issues τα χρησιμοποιούν στο «Done when», για copy-paste. Κάθε μέλος τρέχει το project με Docker (`./scripts/docker.sh`), και το seed φορτώνει μαζί, γιατί είναι migration. Από το #5 και μετά, θεωρούμε ότι τα demo δεδομένα υπάρχουν πάντα.

| Email | Κωδικός | Προφίλ |
| --- | --- | --- |
| `helen@test.com` | `password123` | δημόσιο |
| `kostas@test.com` | `password123` | ιδιωτικό |
| `lefteris@test.com` | `password123` | ιδιωτικό |

Το seed είναι φτιαγμένο ώστε το audit να τρέχει με αυτούς τους τρεις λογαριασμούς και με τρία παράθυρα (helen, kostas, lefteris). Έτσι το #13 ξαναγράφει το `docs/audit-walkthrough.md` και φτιάχνει τα δύο boards. Όσα ελέγχονται χωρίς να αλλάξει κάτι υπάρχουν έτοιμα. Ένα αίτημα follow και μία πρόσκληση σε αναμονή υπάρχουν, για να έχει το καμπανάκι ειδοποιήσεις από την αρχή. Μόνο το αίτημα σε group δεν υπάρχει στο seed, για να το κάνει ο audit ζωντανά.

- **Follows:** helen και kostas ακολουθούν ο ένας τον άλλο. Ο kostas έχει ιδιωτικό προφίλ, άρα η helen βλέπει ένα ιδιωτικό προφίλ που ακολουθεί. kostas → lefteris: αίτημα σε αναμονή.
- **Καμία σχέση helen και lefteris, σε καμία κατεύθυνση.** Γι' αυτό η helen δεν βλέπει το ιδιωτικό προφίλ του lefteris, δεν μπορούν να κάνουν chat, και ο lefteris βλέπει το δημόσιο προφίλ της helen χωρίς να την ακολουθεί. Το seed δεν τους συνδέει ποτέ.
- **Groups:** «Go study», με δημιουργό helen και μέλη helen, kostas και lefteris, και ένα event με απαντήσεις. «Vue study», με δημιουργό kostas και μόνο μέλος τον kostas: πρόσκληση σε αναμονή για helen, και ένα post του kostas. Δεν υπάρχει αίτημα από lefteris, για να το κάνει ο audit ζωντανά.
- **Posts:** ένα public από helen, ένα almost private από kostas, ένα private από helen μόνο για kostas, και posts στα «Go study» και «Vue study». Comments σε όλα.
- **Μηνύματα:** ιδιωτικά ανάμεσα σε helen και kostas, και μηνύματα στο chat του «Go study».
- **Ειδοποιήσεις:** για το αίτημα follow (προς τον lefteris), την πρόσκληση (προς τη helen) και το event. Την ειδοποίηση για αίτημα σε group την παράγει ο audit ζωντανά.
- **Id:** helen = 1, kostas = 2, lefteris = 3, με αυτή τη σειρά στο migration. Το walkthrough του #13 ανοίγει τα προφίλ με `/profile/1`, `/profile/2` και `/profile/3`.

### Τι ελέγχει το audit σε κάθε milestone

Ένα milestone κλείνει όταν περνούν οι ερωτήσεις του audit που του αντιστοιχούν. Στο M4 (#13) τις ξανατρέχουμε όλες μαζί.

| Ενότητα του audit | Issue | Πώς το δοκιμάζουμε |
| --- | --- | --- |
| Allowed packages, δομή backend και frontend | M1 (#1–#4) | `go.mod` και φάκελοι όπως στο δέντρο |
| SQLite και migrations | #2, #5 | `docker exec -it backend sqlite3 /data/social-network.db`: υπάρχουν οι πίνακες και το `schema_migrations` |
| Docker | #1, #13 | `docker ps -a --size`: δύο containers, όχι άδεια, η εφαρμογή ανοίγει, και σε PC του lab |
| Authentication | #7 | Register, λάθος κωδικός, ίδιο email, δύο browsers με refresh |
| Followers | #8 | Δύο ιδιωτικοί χρήστες: αίτημα, accept, decline, unfollow |
| Profile | #8, #9 | Στοιχεία, posts, followers, δημόσιο και ιδιωτικό, με και χωρίς follow |
| Posts | #9 | Τρία επίπεδα privacy, εικόνες, comments |
| Groups και events | #10 | Πρόσκληση, αίτημα, posts μόνο για μέλη, event με Going |
| Chat | #11 | Δύο browsers για ιδιωτικό chat, τρεις για group, emojis |
| Notifications | #12 | Κάθε είδος σε κάθε σελίδα, ξεχωριστά από τα μηνύματα |

## Git workflow

Δουλεύουμε στο `dev`, και το `main` παίρνει μόνο την τελική έκδοση. Τα `main` και `dev` είναι προστατευμένα: μόνο η `hmim` κάνει merge και commit σε αυτά, χωρίς PR. Οι άλλοι ανοίγουν PR, και η `hmim` το κάνει merge με fast-forward. Χωρίς squash: τα commits κάθε branch μπαίνουν στο `dev` όπως είναι, σε ευθεία γραμμή.

| Branch | Τι είναι | Πώς αλλάζει |
| --- | --- | --- |
| `main` | Η έκδοση για το audit | Προστατευμένο. Push, commit και merge μόνο από τη `hmim`. Μία φορά στο τέλος (#13), fast-forward only. |
| `dev` | Η κοινή δουλειά, default branch όσο δουλεύουμε | Προστατευμένο. Push, commit και merge μόνο από τη `hmim`, χωρίς PR. Οι άλλοι μπαίνουν μόνο με PR, που το κάνει merge (fast-forward) η `hmim`. |
| `<username>/<n>` | Ένα issue, π.χ. `kostas/9` για το #9. Το `<username>` είναι το όνομά σου στο Gitea, το `<n>` ο αριθμός του issue. Χωρίς `#`: στα links του Gitea το `#` κόβει τη διεύθυνση. | Ελεύθερα push από όποιον το έφτιαξε. Πριν το merge πρέπει να είναι πάνω στο σημερινό `dev`. Σβήνεται μετά το merge. |

### Βήματα για κάθε PR

1. Γράφεις τον εαυτό σου assignee στο issue.
2. Φτιάχνεις το branch σου από το πιο πρόσφατο `dev`: `git switch dev && git pull && git switch -c <username>/9`. Είναι στις πρώτες γραμμές του To do κάθε issue.
3. Κάνεις ένα commit για κάθε νέο αρχείο, αν γίνεται, με τη μορφή που γράφει η αρχή του To do, π.χ. `feat(posts): add PostCard.vue`.
4. Κάνεις `git push -u origin <username>/9` και ανοίγεις PR προς το `dev`. Τίτλος: `feat(posts): posts and comments`. Στην περιγραφή: `Closes #9`.
5. Η `hmim` κάνει review. Αν ζητήσει αλλαγές, τις κάνεις στο ίδιο branch, με νέο commit, και κάνεις push ξανά.
6. Πριν το merge, φέρνεις το branch στο σημερινό `dev`: `git fetch && git rebase origin/dev`, λύνεις τα conflicts αν υπάρχουν, και `git push --force-with-lease`. Το fast-forward γίνεται μόνο σε branch που είναι πάνω στο `dev`.
7. Η `hmim` κάνει merge με **Fast-forward only**. Τα commits σου μπαίνουν στο `dev` όπως είναι, και το issue κλείνει από το `Closes #9` του PR.
8. Το Gitea σβήνει μόνο του το branch στον server. Τοπικά: `git switch dev && git pull && git branch -d <username>/9`.

Ένα branch και ένα ανοιχτό PR ανά issue. Μετά το merge δεν συνεχίζεις στο ίδιο branch: για το επόμενο issue φτιάχνεις καινούργιο.

Η `hmim` δεν ανοίγει PR. Δουλεύει κι αυτή σε branch `hmim/<n>` και το βάζει απευθείας στο `dev`, πάλι με fast-forward. Το τελευταίο commit γράφει `Closes #1` στο σώμα του, για να κλείσει το issue:

```bash
git switch dev && git pull
git switch hmim/1 && git rebase dev
git switch dev && git merge --ff-only hmim/1
git push && git branch -d hmim/1
```

Για να το βλέπει όλη η ομάδα, η `hmim` βάζει, πριν το #1, PR template στο `.gitea/PULL_REQUEST_TEMPLATE.md`. Το Gitea το γεμίζει μόνο του στην περιγραφή κάθε νέου PR:

```markdown
Closes #

- [ ] My branch is up to date with `dev` (`git fetch origin && git rebase origin/dev`).
- [ ] All To do boxes are ticked. The bonus block is optional.
- [ ] Bonus done (leave empty if you skipped it).
- [ ] Backend: in **backend/**, `gofmt -l .` prints nothing. `go vet ./...` and `go test ./...` pass.
- [ ] Frontend: tested in two browsers. No errors in the browser console.

<!-- Tick every box that applies. Delete the Backend or Frontend line if your issue does not touch it. -->
<!-- PR title: <type>(<slug>): <summary>, like feat(posts): posts and comments. The slug is in docs/MILESTONES.md. -->
```

### Γιατί έτσι

- **Ένα μόνο άτομο κάνει merge.** Κανένα λάθος merge, και η `hmim` ξέρει πάντα τι μπήκε στο `dev`.
- **Το fast-forward κρατά τα `dev` και `main` σε ευθεία γραμμή**, χωρίς merge commits, με κάθε commit όπως γράφτηκε. Με μεγάλα issues δεν χρειάζεται squash.
- **Ένα commit ανά νέο αρχείο:** το ιστορικό δείχνει πότε μπήκε κάθε αρχείο και γιατί.
- **Δεν κάνουμε `git merge origin/dev` στα branches**, γιατί φτιάχνει merge commit και μετά το fast-forward δεν γίνεται. Για ενημέρωση χρησιμοποιούμε rebase.

### Commits

Μία γραμμή, με τη μορφή `<type>(<scope>): <τι κάνει>`, π.χ. `feat(http): add http.go`. Το scope είναι το κομμάτι του κώδικα που αλλάζει, με μία λέξη, π.χ. `http`, `api`, `docker`, `posts`.

- **Κάθε νέο αρχείο είναι ένα commit**, αν γίνεται. Η αρχή του To do δίνει ένα παράδειγμα.
- **Οι αλλαγές σε κοινό αρχείο**, π.χ. το σημείο σου στο `routes.go`, μπαίνουν στο commit του αρχείου που συνδέουν.
- **Ο τίτλος του PR** γράφεται με τον ίδιο τρόπο, με το slug και το όνομα του issue: `feat(posts): posts and comments`.
- Για features το type είναι `feat`, για issues με label `bug` είναι `fix`. [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

| Type | Πότε |
| --- | --- |
| `feat` | Νέο feature |
| `fix` | Διόρθωση |
| `docs` | README και docs |
| `style` | Μόνο εμφάνιση ή format |
| `refactor` | Αλλαγή κώδικα χωρίς νέα συμπεριφορά |
| `test` | Tests |
| `chore` | Ρυθμίσεις, Docker, scripts |

### Ρυθμίσεις στο Gitea (πριν το #1)

- **Προστασία στα `main` και `dev`:** push, commit και merge μόνο από τη `hmim` (push και merge allowlist), χωρίς PR. Τα PR των άλλων μπορεί να τα κάνει merge μόνο η `hmim`. Κανείς δεν κάνει force push.
- **Merge styles:** ενεργό μόνο το «Fast-forward only» (default), για να μην γίνει λάθος.
- **Default branch:** το `dev` όσο δουλεύουμε. Στο release γυρίζει στο `main`, γιατί οι auditors κάνουν clone το default branch.
- **Σβήσιμο branch μετά το merge:** ενεργό το «Delete pull request branch after merge by default».
- Όλα αυτά τα ρυθμίζει το `scripts/gitea-setup.sh`, από το script του graphql, μαζί με τα milestones, τα labels και τα issues.

## Issues, milestones και labels

Παρακολουθούμε τη δουλειά στο Gitea με milestones και labels: το milestone λέει σε ποια φάση ανήκει ένα issue, και τα labels τι είδους είναι. Τα στήνει η `hmim` πριν το #1, με script, από τον πίνακα «Τα 15 issues».

- **Milestones:** M1–M4. Η μπάρα προόδου γεμίζει όσο κλείνουν τα issues.
- **Ένα issue ανά γραμμή του πίνακα «Τα 15 issues»**, με τίτλο `[milestone] Όνομα`, π.χ. `[base] Database`, milestone, labels, και assignee όποιον το παίρνει, πριν φτιάξει το branch `<username>/<n>`. Γράφεται όπως λέει το «Πώς γράφουμε ένα issue».
- **Τα φτιάχνει script:** το `scripts/gitea-setup.sh` διαβάζει το `docs/MILESTONES.md` και φτιάχνει όλα τα issues με τη μορφή του template. Αν το ξανατρέξεις, δεν φτιάχνει διπλά. Αλλαγές στα issues κάνει ή εγκρίνει η `hmim`.
- **Τα issues κλείνουν μόνα τους** όταν το commit με `Closes #9` μπαίνει στο default branch. Γι' αυτό το `dev` είναι default όσο δουλεύουμε. Αν κάποιο δεν κλείσει, το κλείνει ο assignee με το χέρι.
- **Εξαρτήσεις:** τα «Χρειάζεται» κάθε issue γίνονται εξαρτήσεις στο Gitea, από το script. Ένα issue ξεκινά όταν όλα αυτά έχουν μπει στο `dev`.
- **Labels:** όσα χρειάζεται κάθε issue. Αυτά είναι μια πρόταση για αρχή:

| Label | Πότε |
| --- | --- |
| `backend`, `frontend` | Ποια πλευρά αγγίζει (μπορεί και τις δύο) |
| `ui` | Εμφάνιση και διάταξη: CSS, `src/css/app.css`, components, χωρίς νέα λογική |
| `bug` | Κάτι που δεν δουλεύει |
| `bonus` | Προαιρετική δουλειά: bonus ερώτηση του audit ή δικό μας extra |
| `docs` | README και docs |

### Πώς γράφουμε ένα issue

Γράφουμε τα issues ώστε να τα διαβάζει άνετα κάθε μέλος, και όσοι είναι neurodivergent (π.χ. με ADHD, δυσλεξία ή αυτισμό). Κάθε issue ακολουθεί τους ίδιους κανόνες:

- **Τίτλος `[milestone] Όνομα`**, π.χ. `[base] Database`. Η λέξη του milestone: `base` (M1), `accounts` (M2), `social` (M3), `release` (M4). Ο τίτλος μπαίνει στο πεδίο τίτλου του Gitea, όχι μέσα στο σώμα.
- **Στα αγγλικά, σύντομα, απλά και γενικά.** Προτάσεις έως 15 λέξεις, μία ιδέα η καθεμία.
- **Πρώτα τι παραδίδει το issue**, χωρίς επικεφαλίδα: μία πρόταση και λίγα bullets.
- **Χωρίς ενότητα Needs:** τις εξαρτήσεις τις δείχνει το Gitea (Depends on, Blocks). Το script τις παίρνει από τη στήλη «Χρειάζεται».
- **Το To do ξεκινά με τρεις γραμμές:** assignee, νέο branch από το πιο πρόσφατο `dev`, και ένα παράδειγμα commit.
- **Στόχοι, όχι βήματα:** κάθε γραμμή λέει τι πρέπει να ισχύει, και ο assignee διαλέγει πώς θα το φτιάξει. Ακριβή μένουν μόνο όσα χρειάζονται άλλα issues ή το audit: ονόματα συναρτήσεων και components, endpoints, πεδία JSON, status codes και όρια.
- **Από template, μόνο οι διαφορές:** η γραμμή λέει τι αντιγράφεις, με link, και οι επόμενες μόνο τι αλλάζει. Δεν υπάρχουν ενότητες Templates και Docs.
- **Links πάνω στη γραμμή:** κάθε template, και κάθε Quasar component από τον πίνακα «Τι παίρνουμε από το Quasar», έχει το link του στη γραμμή που το χρησιμοποιεί, π.χ. «Show the messages with [`QChatMessage`](https://quasar.dev/vue-components/chat).»
- **To do ανά ομάδα αρχείων:** μία επικεφαλίδα με τα πλήρη paths των αρχείων που φτιάχνει ή αλλάζει το issue, και από κάτω checkboxes. Στα κοινά αρχεία, μόνο το δικό του σημείο. Ανάμεσα στις ομάδες, μια γραμμή `***`.
- **Ένα commit ανά νέο αρχείο**, αν γίνεται. Οι αλλαγές σε κοινό αρχείο μπαίνουν στο commit του αρχείου που συνδέουν.
- **Bonus σε δικό του block**, στο τέλος του To do, με τίτλο `Bonus, not required: …`. Δεν είναι υποχρεωτικό. Αν ο assignee δεν το κάνει, αφήνει κενά τα κουτάκια του και το «Bonus done» του PR.
- **Μία ενέργεια ανά γραμμή**, με ρήμα στην αρχή: Add, Save, Show, Check.
- **Κυριολεξία:** χωρίς idioms, ειρωνεία, «just», «simply» ή «obviously».
- **Ίδια λέξη για το ίδιο πράγμα** σε όλα τα issues: πάντα «post», ποτέ «entry».
- **Ακριβή ονόματα σε `code`:** αρχεία, συναρτήσεις, endpoints, components.
- **Σειρά = σειρά δουλειάς:** πρώτα το Go, μετά η Vue, στο τέλος η δοκιμή.
- **«Done when» που ελέγχεται:** τι κάνεις και τι βλέπεις, στον browser ή με `curl`. Ό,τι ελέγχει ήδη το `go test` δεν ξαναγράφεται. Τα `gofmt`, `go vet`, `go test` και το console είναι στο PR template.
- **Login στο «Done when»:** έτοιμα στοιχεία από τους «Demo λογαριασμούς», για copy-paste, π.χ. `helen@test.com` / `password123`.
- **Το demo seed είναι πάντα φορτωμένο:** κάθε μέλος τρέχει το project με Docker, και το seed φορτώνει μαζί. Το «Done when» χρησιμοποιεί κατευθείαν τους demo λογαριασμούς, χωρίς βήμα για φόρτωμα.
- **Έμφαση μόνο με bold**, όχι πλάγια ή ΚΕΦΑΛΑΙΑ. Λίστες και κενές γραμμές αντί για μεγάλες παραγράφους.
- **Κάθε όρος εξηγείται μία φορά**, ή έχει link στα docs.

Το template του issue μπαίνει στο `.gitea/ISSUE_TEMPLATE/feature.md`:

```markdown
One or two short sentences: what a user can do when this issue is done.
- One short bullet per main point.

## To do
- [ ] Set yourself as assignee.
- [ ] Create your branch from the latest dev: `git switch dev && git pull && git switch -c <username>/<n>`
- [ ] Commit each new file on its own, e.g. `feat(<scope>): add <file>`.

***

### `path/to/file`, `path/to/other/file`
- [ ] Copy the file from <project>. Template: [file](link).
- [ ] One goal per line. Start with a verb. Show it with [`QComponent`](link).

***

### `path/to/shared/file` (only your spot)
- [ ] One goal per line. It goes in the commit of the file it connects.

## Done when
- [ ] Log in as `helen@test.com` / `password123`. Do this. You see that.
```

Παράδειγμα: το #1 στο [MILESTONES.md](../MILESTONES.md), όπως θα το φτιάξει το script.

### Πότε ένα issue είναι έτοιμο για review

- Δουλεύει με δύο browsers και δύο διαφορετικούς χρήστες.
- Οι κανόνες «ποιος βλέπει τι» ελέγχονται στο Go, όχι μόνο στη Vue.
- Τα λάθη φαίνονται στον χρήστη με καθαρό μήνυμα, και το console του browser δεν έχει λάθη.
- Το `gofmt`, το `go vet` και το `go test ./...` περνούν.
- Τα κουτάκια του issue είναι τσεκαρισμένα, εκτός από ένα bonus που δεν έγινε.
- Κάθε νέο αρχείο είναι ένα commit, αν γίνεται, και το branch είναι πάνω στο σημερινό `dev`.

## Τι ξαναχρησιμοποιούμε από προηγούμενα projects

Το audit ξαναελέγχει πολλά από το forum και το chat του real-time-forum. Καινούργια είναι οι followers, η privacy, τα groups, τα events, οι ειδοποιήσεις, τα migrations και τα δύο containers. Παίρνουμε ό,τι δουλεύει και το προσαρμόζουμε σε αυτό το δέντρο: ένα package `app`, και Quasar αντί για απλή JS.

| Συντομία | Repo | Branch |
| --- | --- | --- |
| rtf | [hmim/real-time-forum](https://platform.zone01.gr/git/hmim/real-time-forum) | main |
| typing | [hmim/real-time-forum-typing-in-progress](https://platform.zone01.gr/git/hmim/real-time-forum-typing-in-progress) | main |
| forum | [kchatzian/forum](https://platform.zone01.gr/git/kchatzian/forum) | forum-optionals για εικόνες και OAuth, main για Docker |
| graphql | [hmim/graphql](https://platform.zone01.gr/git/hmim/graphql) | main |

Και τα 47 αρχεία ελέγχθηκαν στα branches τους (2026-11-19 και 2026-11-20).

| Issue | Αρχείο μας | Από | Τι παίρνουμε | Τι αλλάζει |
| --- | --- | --- | --- | --- |
| πριν το #1 | `scripts/gitea-setup.sh` | graphql: [scripts/gitea-setup.sh](https://platform.zone01.gr/git/hmim/graphql/src/branch/main/scripts/gitea-setup.sh) | setup μέσω `tea` που τρέχει ξανά χωρίς διπλά: labels, milestones, issues και οι εξαρτήσεις τους, με το σώμα κάθε issue από το `MILESTONES.md`· `DRY_RUN` και `SYNC_BODIES` | το graphql ήταν solo, χωρίς προστασία. Εδώ: default branch το `dev`· fast-forward only σε `dev` και `main`· milestones M1–M4· τα «Χρειάζεται» ως εξαρτήσεις· προστασία στα `main` και `dev` μόνο για τη `hmim` |
| πριν το #1 | `docs/MILESTONES.md` | graphql: [docs/MILESTONES.md](https://platform.zone01.gr/git/hmim/graphql/src/branch/main/docs/MILESTONES.md) | ένα `## M… — όνομα` ανά milestone και ένα `### #N — τίτλος` ανά issue, που τα διαβάζει το script | τα 4 milestones και τα 14 issues, γραμμένα όπως λέει το «Πώς γράφουμε ένα issue» |
| #1 | `.gitignore` | rtf: [.gitignore](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/.gitignore) | αρχεία βάσης, build, φάκελοι editor | ένα αρχείο για όλα τα issues: και `/backend/data/`, uploads, `.env`, `node_modules`, `dist`, `.quasar` |
| #1 | `backend/Dockerfile` | forum: [Dockerfile](https://platform.zone01.gr/git/kchatzian/forum/src/branch/main/Dockerfile) | build σε δύο βήματα με CGO για τη SQLite, `debian:bookworm-slim`, χρήστης χωρίς root, ο φάκελος `/data` | το εργαλείο `sqlite3` (μία γραμμή `apt-get install`)· ολόκληρα ονόματα images για το Podman |
| #1 | `backend/.dockerignore` | forum: [.dockerignore](https://platform.zone01.gr/git/kchatzian/forum/src/branch/main/.dockerignore) | κρατά το `.git` και τις τοπικές βάσεις έξω από το image | – |
| #1 | `scripts/docker.sh` | forum: [scripts/run-docker.sh](https://platform.zone01.gr/git/kchatzian/forum/src/branch/main/scripts/run-docker.sh) | build και εκκίνηση με default τιμές env | `docker compose up --build -d`· σε PC με Podman ξεκινά πρώτα το `podman.socket` |
| πριν το #1, #13 | `README.md` | graphql: [README.md](https://platform.zone01.gr/git/hmim/graphql/src/branch/main/README.md) | το «In short»· η μορφή των Installation και Usage (απαιτήσεις σε μία γραμμή, clone και εκκίνηση σε ένα code block, πίνακας εντολών, αριθμημένα βήματα, link στο audit walkthrough)· ο πίνακας των docs | το περιεχόμενο: εκκίνηση και διεύθυνση, το lab με Podman, τα βήματα του audit, οι demo λογαριασμοί, η οδηγία για το Quasar MCP· στον πίνακα των docs τα `PRD.md`, `MILESTONES.md` και `audit-walkthrough.md`, τα links των δύο boards (#13), και ένα link στον φάκελο `docs/resources/` |
| #2 | `server.go` | rtf: [main.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/main.go), [internal/core/config.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/core/config.go) | σειρά εκκίνησης (ρυθμίσεις → βάση → server), ρυθμίσεις από env, κανονικό σταμάτημα με Ctrl+C | δικά μας ονόματα env· `//go:embed internal/db/migrations/sqlite`, για να έχει το binary τα migrations |
| #2 | `internal/db/sqlite/sqlite.go` | rtf: [internal/core/db.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/core/db.go) | SQLite με foreign keys, busy timeout και WAL | golang-migrate (πηγή `iofs`) αντί για το `schema.sql` και το seed στην εκκίνηση |
| #2 | migrations 000001–000004 | rtf: [internal/core/schema.sql](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/core/schema.sql) | users, sessions, posts, comments και messages, ως αρχή | νέες στήλες (γέννηση, avatar, about me, privacy, privacy του post, `group_id`)· νέοι πίνακες για follows, notifications, groups, events και `chat_reads`· χωρίς κατηγορίες και πίνακα εικόνων |
| #3 | `internal/app/routes.go` | rtf: [internal/server/server.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/server/server.go) | ένα mux για όλες τις ενότητες και το `/ws` | χωρίς στατικά αρχεία: τα δίνει ο Caddy |
| #3 | `internal/app/http.go` | rtf: [internal/core/httpx.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/core/httpx.go), [errors.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/core/errors.go), [session.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/core/session.go) | JSON με όριο μεγέθους· ένα σχήμα λάθους· λάθη της βάσης σε HTTP status· sessions σε πίνακα, πίσω από cookie | χωρίς τον κανόνα «ένα session ανά χρήστη»: το login σβήνει τα ληγμένα sessions και το παλιό session του ίδιου browser (αν στέλνει cookie), και φεύγουν τα `revoke` και `OnRevoke` |
| #3 | `internal/app/images.go` | forum: [image_validation.go](https://platform.zone01.gr/git/kchatzian/forum/src/branch/forum-optionals/internal/app/image_validation.go). rtf: [internal/media/media.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/media/media.go) | ο τύπος από το περιεχόμενο του αρχείου (JPEG, PNG, GIF), όρια μεγέθους και GIF· upload και σερβίρισμα | αρχεία στο `/data/uploads`, όχι στη βάση |
| #4 | `src/api.js` | rtf: [web/js/core/api.js](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/web/js/core/api.js), [web/js/core/ws.js](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/web/js/core/ws.js) | fetch με το cookie και ένα είδος λάθους· WebSocket με `on(type)` και `send()`, που ξανασυνδέεται με backoff και σταματά όταν λήξει το session | σχεδόν τίποτα: η απλή JS δουλεύει στη Vue |
| #5 | `000005_seed_data` | rtf: [internal/server/dev.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/server/dev.go) | demo χρήστες με κοινό κωδικό, και αρκετά posts και μηνύματα για να δοκιμάζουμε το paging | migration αντί για dev build· οι «Demo λογαριασμοί» με `password123` |
| #6 | `internal/app/ws.go` | rtf: [internal/hub/hub.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/hub/hub.go), [internal/core/realtime.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/core/realtime.go) | το hub: όλα τα tabs ενός χρήστη, το `{type, data}`, ένας handler ανά τύπο, ένας reader και ένας writer ανά σύνδεση | αποστολή σε λίστα χρηστών (μέλη group)· `notify()` |
| #7 | `internal/app/auth.go` | rtf: [identity/handlers.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/identity/handlers.go), [validate.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/identity/validate.go), [store.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/identity/store.go). forum: [oauth_flow.go](https://platform.zone01.gr/git/kchatzian/forum/src/branch/forum-optionals/internal/app/oauth_flow.go), [oauth_provider.go](https://platform.zone01.gr/git/kchatzian/forum/src/branch/forum-optionals/internal/app/oauth_provider.go), [oauth_handlers.go](https://platform.zone01.gr/git/kchatzian/forum/src/branch/forum-optionals/internal/app/oauth_handlers.go), [oauth_store.go](https://platform.zone01.gr/git/kchatzian/forum/src/branch/forum-optionals/internal/app/oauth_store.go) | register, login, logout· έλεγχοι πεδίων· bcrypt. Για το OAuth: state και PKCE, το επιβεβαιωμένο email, ρυθμίσεις από env, εύρεση ή δημιουργία χρήστη | login μόνο με email (το rtf δέχεται και nickname)· τα πεδία του subject· GitHub ή Google: το forum έχει και τα δύο, και ένα αρκεί για το bonus |
| #7 | `pages/AuthPage.vue` | rtf: [web/js/identity/login.js](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/web/js/identity/login.js), [register.js](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/web/js/identity/register.js) | η ροή της φόρμας και τα λάθη ανά πεδίο | με [QForm](https://quasar.dev/vue-components/form) και [QInput](https://quasar.dev/vue-components/input) |
| #8 | `internal/app/users.go` | rtf: [internal/profile/profile.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/profile/profile.go) | το endpoint του προφίλ | όλα τα στοιχεία εκτός από τον κωδικό, και το email, σε όσους βλέπουν το προφίλ: ο κάτοχος, όλοι αν είναι δημόσιο, οι followers αν είναι ιδιωτικό. Το email δεν φαίνεται πουθενά αλλού |
| #8 | `pages/ProfilePage.vue` | rtf: [web/js/profile/index.js](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/web/js/profile/index.js) | τι δείχνει ένα προφίλ | followers, privacy και posts |
| #9 | `internal/app/posts.go` | rtf: [internal/forum/store.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/forum/store.go), [handlers.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/forum/handlers.go). forum: [image_handlers.go](https://platform.zone01.gr/git/kchatzian/forum/src/branch/forum-optionals/internal/app/image_handlers.go) | paging του feed (`before`, `limit`)· posts με τον συντάκτη σε ένα query· comments· φόρμα με προαιρετική εικόνα και καθαρά status λάθους | privacy αντί για κατηγορίες· εικόνα και στα comments· JSON και multipart αντί για HTML φόρμες |
| #9 | `pages/FeedPage.vue` | rtf: [web/js/forum/feed.js](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/web/js/forum/feed.js) | φόρτωμα της επόμενης σελίδας | το scroll το κάνει το [QInfiniteScroll](https://quasar.dev/vue-components/infinite-scroll) |
| #11 | `internal/app/chat.go` | rtf: [internal/chat/chat.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/chat/chat.go), [handlers.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/chat/handlers.go), [store.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/chat/store.go), [internal/presence/contacts.go](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/internal/presence/contacts.go). typing: [internal/typing/typing.go](https://platform.zone01.gr/git/hmim/real-time-forum-typing-in-progress/src/branch/main/internal/typing/typing.go) | αποστολή μέσω WebSocket σε όλα τα tabs και των δύο· ιστορικό σε σελίδες· «διαβάστηκε»· λίστα συνομιλιών με το πιο πρόσφατο πρώτο· typing χωρίς αποθήκευση | κανόνας follow· chat room για κάθε group |
| #11 | `components/ChatBox.vue` | rtf: [web/js/chat/index.js](https://platform.zone01.gr/git/hmim/real-time-forum/src/branch/main/web/js/chat/index.js). typing: [web/js/typing/index.js](https://platform.zone01.gr/git/hmim/real-time-forum-typing-in-progress/src/branch/main/web/js/typing/index.js), [web/css/typing.css](https://platform.zone01.gr/git/hmim/real-time-forum-typing-in-progress/src/branch/main/web/css/typing.css) | παλιά μηνύματα στο scroll προς τα πάνω, με throttle και χωρίς να χάνεις τη θέση σου· typing (σταματά μετά από 1,5 s, ξαναστέλνει κάθε 2 s, κρύβεται μετά από 5 s) και το animation | [QChatMessage](https://quasar.dev/vue-components/chat) για τα μηνύματα· chat rooms για groups |
| #13 | `docs/audit-walkthrough.md`, Audit Board, Xtras Board | graphql: [docs/audit-walkthrough.md](https://platform.zone01.gr/git/hmim/graphql/src/branch/main/docs/audit-walkthrough.md) | κάθε ερώτηση του audit, βήμα βήμα, με το αποτέλεσμα | ξαναγράφουμε το δικό μας `audit-walkthrough.md` για τους τρεις demo λογαριασμούς· τα δύο boards είναι αυτόνομα HTML με online link, με οδηγίες στα ελληνικά και τις επίσημες ερωτήσεις αυτούσιες στα αγγλικά. Γίνονται στο #13, σε PC του lab με Podman |
| #13 | release v1.0.0 στο Gitea | graphql: [docs/releases/v1.0.0.md](https://platform.zone01.gr/git/hmim/graphql/src/branch/main/docs/releases/v1.0.0.md) | πώς γράφονται οι σημειώσεις του release | γράφονται κατευθείαν στη φόρμα release του Gitea· χωρίς φάκελο `releases/` |

Από την αρχή γράφονται τα `rules.go`, `follow.go`, `notifications.go` και `groups.go`: κανένα προηγούμενο project δεν έχει followers, privacy, groups, events ή ειδοποιήσεις. Αν κάποιος έχει καλύτερο κώδικα σε δικό του project, τον προσθέτει στο issue.

### Δεν ξαναχρησιμοποιούμε

- **Το frontend core του rtf** (`router.js`, `dom.js`, `shell.js`, `toast.js`, `form.js`, το CSS): τα αντικαθιστούν το Quasar και το Vue Router.
- **Το `image_store.go` και τα templates του forum:** κρατούν τις εικόνες στη βάση και φτιάχνουν HTML στον server.
- **Το presence του rtf (ποιος είναι online):** ανήκει στο Electron optional, μετά το υποχρεωτικό.

### Επίσημα docs

| Τεχνολογία | Docs | Issue |
| --- | --- | --- |
| Go `net/http` | [net/http](https://pkg.go.dev/net/http), [routing με patterns](https://go.dev/blog/routing-enhancements) | #1, #3 |
| SQLite | [database/sql](https://pkg.go.dev/database/sql), [mattn/go-sqlite3](https://github.com/mattn/go-sqlite3), [SQL της SQLite](https://www.sqlite.org/lang.html) | #2, #5 |
| golang-migrate | [migrate](https://github.com/golang-migrate/migrate), [driver sqlite3](https://github.com/golang-migrate/migrate/tree/master/database/sqlite3), [πηγή iofs](https://github.com/golang-migrate/migrate/tree/master/source/iofs), [go:embed](https://pkg.go.dev/embed) | #2, #5 |
| gorilla/websocket | [package](https://pkg.go.dev/github.com/gorilla/websocket), [παράδειγμα chat](https://github.com/gorilla/websocket/tree/main/examples/chat) | #6, #11 |
| WebSocket στον browser | [MDN WebSocket](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket) | #4, #11 |
| bcrypt, uuid | [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt), [gofrs/uuid](https://pkg.go.dev/github.com/gofrs/uuid/v5), [google/uuid](https://pkg.go.dev/github.com/google/uuid) | #3, #7 |
| Sessions και cookies | [OWASP sessions](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html), [MDN cookies](https://developer.mozilla.org/en-US/docs/Web/HTTP/Cookies) | #3, #7 |
| GitHub ή Google OAuth (bonus) | [GitHub: Authorizing OAuth apps](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/authorizing-oauth-apps), [Google: OAuth 2.0 για web server](https://developers.google.com/identity/protocols/oauth2/web-server) | #7 |
| Vue 3 | [οδηγός](https://vuejs.org/guide/introduction.html) | όλα |
| Vue Router | [οδηγός](https://router.vuejs.org/guide/) | #4 |
| Pinia | [stores](https://pinia.vuejs.org/core-concepts/) | όλα |
| Quasar 2 | [Quasar CLI](https://quasar.dev/start/quasar-cli), [quasar.config](https://quasar.dev/quasar-cli-vite/quasar-config-file), [dark mode](https://quasar.dev/quasar-plugins/dark), components στον πίνακα «Τι παίρνουμε από το Quasar» | όλα |
| Vite proxy | [server options](https://vite.dev/config/server-options) | #4 |
| Docker και Podman | [Dockerfile](https://docs.docker.com/reference/dockerfile/), [Compose](https://docs.docker.com/compose/), [podman compose](https://docs.podman.io/en/latest/markdown/podman-compose.1.html) | #1, #13 |
| Caddy | [reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy), [file_server](https://caddyserver.com/docs/caddyfile/directives/file_server), [try_files](https://caddyserver.com/docs/caddyfile/directives/try_files) | #1 |
| Gitea | [issue και PR templates](https://docs.gitea.com/usage/issue-pull-request-templates), [μήνυμα merge](https://docs.gitea.com/usage/merge-message-templates) | πριν το #1 |
| Conventional Commits | [v1.0.0](https://www.conventionalcommits.org/en/v1.0.0/) | όλα |
| Electron (optional) | [Electron mode του Quasar](https://quasar.dev/quasar-cli-vite/developing-electron-apps/introduction) | μετά το #11 |

## Αργότερα: το Electron optional

Το **social-network-cross-platform-appimage** είναι ξεχωριστό project στο intra, με δικό του audit και δικό του repo. Θα το σχεδιάσουμε όταν τελειώσει το #11, στον φάκελο `_mandatory/social-network-cross-platform-appimage`.

- **Το ίδιο stack:** το Electron mode του Quasar. `quasar dev -m electron` για ανάπτυξη, `quasar build -m electron` για AppImage, Windows και macOS (με electron-builder).
- **Το ίδιο backend:** μιλάει με το Go αυτού του project και ξαναχρησιμοποιεί τα components και το store του chat.
- **Ένα πράγμα κρατάμε από τώρα:** ο έλεγχος «ποιος είναι συνδεδεμένος» γίνεται σε ένα μόνο middleware στο Go. Έτσι η desktop εφαρμογή θα μπορεί να στέλνει το session σε header με λίγες γραμμές αλλαγή.

## Πού είναι τι

| Αρχείο | Τι έχει |
| --- | --- |
| `docs/resources/plan.md` | Αυτό το σχέδιο: το κύριο, στα ελληνικά |
| `docs/resources/skeleton.md` | Η αγγλική εκδοχή του δέντρου, των issues, των milestones, των βημάτων του audit και του «Τι ξαναχρησιμοποιούμε» |
| `docs/resources/zone01-lab-pc.md` | Η έρευνα σε PC του lab (`lab-r06-s15`, 2026-11-19) και το preflight script (§11) |
| `docs/resources/intra.md`, `docs/resources/audit.md` | Το subject και οι ερωτήσεις του audit |
| `docs/PRD.md` | Τι φτιάχνουμε, τα routes, οι κανόνες και τα κριτήρια αποδοχής (στα αγγλικά) |
| `docs/resources/edge-cases.md` | Λάθη και edge cases, με όρια και αποφάσεις (στα αγγλικά) |
| `docs/audit-walkthrough.md` | Όλο το audit, βήμα βήμα (στα αγγλικά). Draft με τέσσερις δοκιμαστικούς λογαριασμούς· το #13 το ξαναγράφει για τους τρεις demo λογαριασμούς |
| Audit Board, Xtras Board | Αυτόνομα HTML με online link για την ομάδα, στα ελληνικά: κάθε ερώτηση του audit, και τα extras μας με τα ★ edge cases. Τα φτιάχνει το #13, και τα links μπαίνουν στο README και στο `docs/PRD.md` |

## Ανοιχτά θέματα

- **Επόμενο βήμα:** το `docs/MILESTONES.md` με τα 14 issues, γραμμένα όπως λέει το «Πώς γράφουμε ένα issue», και το `scripts/gitea-setup.sh`, προσαρμοσμένο από το graphql.
- **Οι πρώτες μέρες:** για περίπου 1,5 μέρα ανοιχτό είναι μόνο το #1. Δεν έχουμε αποφασίσει τι κάνουν στο μεταξύ οι άλλοι.
- **Podman στο lab:** το `docker compose` μέσω του socket του Podman δεν έχει δοκιμαστεί ακόμα. Το ελέγχει το #1.
- **Release:** πριν το release, το default branch γυρίζει από το `dev` στο `main`.
- **Edit και delete:** οι μέρες των #8, #9 και #11 είναι εκτίμηση (+2 συνολικά). Το σβήσιμο και η αποχώρηση από group μπαίνουν στο #10, μέσα στις 5 μέρες του.
- **Αποφασίστηκαν:** η διαγραφή λογαριασμού σβήνει και τα groups του χρήστη (cascade, χωρίς επιπλέον κώδικα)· ο δημιουργός δεν αποχωρεί, μόνο σβήνει το group· τα edge cases μένουν στο `docs/resources/edge-cases.md` και τα τρέχει το Xtras Board, όχι το Audit Board· τα handlers βρίσκουν τη βάση από τις μεταβλητές `db` και `dataDir` του package· ρυθμίσεις `PORT` και `DATA_DIR`· το `is_public` το διαλέγει ο χρήστης στο register· ένας νέος χρήστης OAuth συμπληρώνει τα υπόλοιπα πεδία του register σε φόρμα, πριν φτιαχτεί ο λογαριασμός· όλα τα tests είναι bonus: `sqlite_test.go` (#2), `http_test.go` (#3) και `rules_test.go` (#6).
- **Boards και walkthrough:** το Audit Board, το Xtras Board και το νέο `audit-walkthrough.md` γράφονται στο #13, από πραγματικό τρέξιμο σε PC του lab. Μέχρι τότε, οδηγός για τις δοκιμές είναι το «Done when» κάθε issue και το `docs/resources/edge-cases.md`.
