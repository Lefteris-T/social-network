# Errors and edge cases — social-network

What can go wrong, and what the app must do. Use it to write code, to review a PR, and to test before the audit.

> **In short**
>
> - Every error follows [PRD 3.3](../PRD.md#33-errors): the right status code and `{"error": "...", "fields": {...}}`.
> - The **server decides**. The Vue page only shows the answer. Never trust a check that lives only in the browser.
> - A case marked ★ is one an auditor is likely to try. Test those first.

## How to use this file

1. **Writing code:** read the table of your issue. Each row is a case your code must handle.
2. **Reviewing a PR:** open the tables of the issue. Try 3 rows by hand with `curl` or two browsers.
3. **Before the release (#13):** run every ★ row on a lab PC. The **Xtras Board** (#13) lists them step by step.

Row format: **Case** → **Expected result**. `Issue` says where it is built.

## Limits we assume

First suggestions, like the size limits in PRD 3.3. Change them here and in the code together.

| What | Limit |
|---|---|
| JSON body | 1 MB (`413`) |
| Image file | 10 MB (`413`), JPEG, PNG or GIF only (`415`) |
| Email | up to 254 characters, one `@`, no spaces |
| Password | at least 8 characters, at most 72 bytes (bcrypt reads only 72) |
| First and last name | 1 to 50 characters |
| Nickname | up to 30 characters, optional |
| About me | up to 500 characters, optional |
| Date of birth | not in the future, not older than 120 years |
| Post, comment, message | 1 to 2000 characters after trimming spaces |
| Group or event title | 1 to 100 characters |
| Group or event description | up to 500 characters |
| Page size | `limit` 1 to 50. Default 20. Chat history and comments (bonus) 10. |

Length counts **characters**, not bytes. An emoji is one character. The one exception: the password maximum counts bytes. Leading and trailing spaces are trimmed before every check.

---

## 1. Top ★ cases for the audit

| # | Try | Expected |
|---|---|---|
| 1 | Register twice with the same email | `409`, message under the email box |
| 2 | Log in with a wrong password, then with an unknown email | `401`, the **same** message for both |
| 3 | Log in with two browsers, refresh both, log out in one | The other stays logged in |
| 4 | Open a private profile without following | Only name, avatar and a follow button |
| 5 | Open a private post of someone else by its id | `404`, not `403` |
| 6 | Chat with a user neither of you follows | The server refuses. The page shows a message. |
| 7 | Upload a `.txt` renamed to `.png` | `415`, no file saved |
| 8 | Type `<script>alert(1)</script>` in a post, comment, name and message | Shown as text. Nothing runs. |
| 9 | Open `http://localhost:3000/profile/1` and refresh | The page opens (not a Caddy `404`) |
| 10 | Stop the backend container while the app is open | A short message, no blank page, no console errors |
| 11 | `docker compose down`, then start again | Users, posts and images are still there |
| 12 | `docker compose down -v`, then start again | Clean database, the seed loads again |

---

## 2. Server and Docker (#1, #2, #3)

| Case | Expected | Issue |
|---|---|---|
| ★ `GET /api/health` | `200` `{"status":"ok"}` through Caddy | #1 |
| ★ First start, no database file | The file and all tables are created. `schema_migrations` shows `dirty = 0`. | #2 |
| ★ Start a second time | No error. No migration runs twice. | #2 |
| A migration fails in the middle | The server stops with a clear log line. It does not serve with a broken database. | #2 |
| The `/data` folder is not writable | The server stops with a clear log line | #2 |
| Port 8080 is already used | The server stops with a clear log line | #2 |
| Stop with `docker compose stop` | The server finishes running requests, then exits. No lost write. | #2 |
| Two requests write at the same time | No `database is locked` error (WAL and busy timeout are on) | #2 |
| A Go panic inside a handler | `500` `"Something went wrong."`. Details only in the log. The server keeps running. | #3 |
| Unknown path under `/api` | `404` JSON, not an HTML page | #3 |
| Wrong method, e.g. `DELETE /api/feed` | `405` JSON | #3 |
| Body is not valid JSON, or is empty | `400` | #3 |
| JSON has unknown or extra fields | Extra fields are ignored. They never change data. | #3 |
| Body over 1 MB | `413` | #3 |
| `?limit=0`, `?limit=-5`, `?limit=abc`, `?before=abc` | `400` on `limit` or `before`, never `500` | #3 |
| `?limit=1000` | Cut to 50 | #3 |
| Run on a lab PC (rootless Podman) | Ports 3000 and 8080, named volume, no `sudo` | #1 |
| `docker compose up` before `podman.socket` runs | `docker.sh` starts the socket first | #1 |
| A secret is in the repo | Never. `.env`, `*.db` and `uploads/` are in `.gitignore`. | #1 |

## 3. Accounts and sessions (#7)

| Case | Expected | Issue |
|---|---|---|
| ★ Register with an empty required field | `400` with `fields` for each empty one | #7 |
| ★ Register with the same email again | `409` with `fields.email` | #7 |
| Same email in other letter case (`A@x.com` and `a@x.com`) | `409`. Email is saved in lower case. | #7 |
| Email with spaces around it | Trimmed, then accepted | #7 |
| Not an email (`abc`, `a@`, `@b.com`) | `400` on `email` | #7 |
| Password shorter than 8 characters, or longer than 72 bytes | `400` on `password` | #7 |
| Date of birth in the future, or invalid (`2020-02-30`) | `400` on `date_of_birth` | #7 |
| Name with only spaces | `400` | #7 |
| Nickname, avatar and about me left empty | Accepted | #7 |
| Avatar is not an image, or too big | `415` or `413`. The account is **not** created. | #7 |
| Avatar saved, but the database insert fails | The file is removed. No orphan file. | #7 |
| ★ Login with a wrong password | `401`, one message | #7 |
| ★ Login with an unknown email | `401`, **the same** message and the same time | #7 |
| ★ Five consecutive failed logins, then a sixth for the same normalized email and client IP within 15 minutes | The first five return `401`. The sixth returns `429` with `Retry-After`. | #15 |
| Login again in the same browser (another tab) | The old session is deleted. A new one replaces the cookie. | #7 |
| ★ Login in two browsers, or a browser and a private window | Two sessions, both work (Q3) | #7 |
| ★ Logout in one browser | Only that session ends. The other stays. | #7 |
| ★ Logout in one tab | The other tabs of that browser open the login at once | #7 |
| ★ A user logs in 11 times | Only the 10 newest sessions stay. The oldest ends first. | #3 |
| Logout with no session | `200`, nothing to do (not an error page) | #7 |
| Cookie is missing, edited, or has a random value | `401` | #7 |
| Session is expired | `401`, same as no cookie. The expired row can be deleted. | #7 |
| The cookie is `HttpOnly` and `SameSite=Lax` | Yes. `Secure` is off, because Caddy serves plain HTTP on `:80`. | #7 |
| Password is stored | As a bcrypt hash. Never in a log, never in a JSON answer. | #7 |
| `GET /api/me` after the account was deleted | `401` | #7 |
| OAuth (bonus): the user cancels at GitHub or Google | Back to the login page with a short message | #7 |
| OAuth (bonus): `state` is missing or wrong | `400`. No session is made. | #7 |
| OAuth (bonus): the provider gives no email | A clear message. No account is made. | #7 |
| OAuth (bonus): the email already has an account, with no `github_id` | No login yet. The user logs in with the password once. Then GitHub is linked. No second account. | #7 |
| OAuth (bonus): a linked GitHub user changed the email on GitHub | Log in to the linked account. The link is the GitHub `id`, never the email. | #7 |
| OAuth (bonus): a GitHub register is left open, then the user registers another email | The account gets the typed email, with no `github_id`. `sn_oauth` is cleared. | #7 |
| OAuth (bonus): a linked user links another GitHub account with the same email, after one password login | The new GitHub `id` replaces the old one. The last linked GitHub account wins. | #7 |

## 4. Followers and profiles (#8)

| Case | Expected | Issue |
|---|---|---|
| ★ Follow a public user | Instant. Status `accepted`. | #8 |
| ★ Follow a private user | Status `pending`. A notification goes to that user. | #8 |
| Follow yourself | `400` | #8 |
| Follow someone you already follow, or already asked | `409` | #8 |
| Follow a user that does not exist | `404` | #8 |
| ★ Accept or decline a request | Only the user who got it. Declined: the row is deleted. | #8 |
| Answer a request that is not there, or was answered | `404` | #8 |
| Answer a request that is for someone else | `404` | #8 |
| ★ Unfollow | The row is deleted. The user loses the posts only followers see. | #8 |
| Unfollow someone you do not follow | `404` | #8 |
| Cancel your own pending request | Same as unfollow. The notification goes away. | #8 |
| ★ Open a private profile as a non-follower | Name, avatar and the follow button only. No email, no posts, no lists. | #8 |
| A **pending** follower opens a private profile | Same as a non-follower | #8 |
| Public to private | Old followers stay followers. New follows need a request. | #8 |
| Private to public | Pending requests stay pending until the owner answers (**to confirm**, see section 12) | #8 |
| Open `/api/users/abc` or `/api/users/99999` | `400` and `404` | #8 |
| Edit my details with an email that another user has | `409` | #8 |
| Change my password with a wrong current password | `400` on `current_password` | #8 |
| Change my password, new one is too short | `400` on `new_password` | #8 |
| ★ After a password change | The other sessions of the user end, and their tabs open the login. This session stays. | #8 |
| ★ Delete my account with a wrong password | `400` on `password`. Nothing is deleted. | #8 |
| ★ Delete my account | Everything the user made goes. Image files go. A file younger than one minute stays until the next `imageCleanup`. Logged out everywhere. | #8 |
| The deleted user was online in the chat | The WebSocket closes. | #8 |
| The deleted user had a pending request or an invitation | The row is deleted. The other side's bell does not show a broken item. | #8 |
| ★ The deleted user created a group | The group goes too, with its members, posts, events and chat (E4). The "Are you sure?" popup says so. | #8 |

## 5. Posts and comments (#9)

| Case | Expected | Issue |
|---|---|---|
| ★ Post with an empty text and no image | `400` | #9 |
| Post with an image and no text | Accepted | #9 |
| Text is only spaces | `400` | #9 |
| Text over 2000 characters | `400` | #9 |
| ★ Private post, no follower chosen | `400` on `viewers` | #9 |
| Private post, a chosen user is **not** a follower | `400`. The server checks, not the page. | #9 |
| Almost private post | Author and accepted followers only | #9 |
| ★ Open a post you cannot see | `404`, never `403` | #9 |
| A follower is removed after being chosen for a private post | They lose access at once. The server checks the follow row every time. | #9 |
| ★ Image is not JPEG, PNG or GIF | `415` | #9 |
| Image over 10 MB | `413` | #9 |
| Animated GIF | Saved and shown as it is | #9 |
| Two uploads with the same file name | Two different names. The server makes the name. | #9 |
| Image name with `../` in `/api/images/{name}` | `404`. Never a file outside `/data/uploads`. | #3 |
| Open the image address of a post you cannot see | `404`. A browser tab shows the app's 404 page. | #6, #9 |
| The image file is missing on disk | `404`. The page shows a placeholder, not a broken icon. | #9 |
| Post in a group by a non-member | `404` | #9, #10 |
| Comment on a post you cannot see | `404` | #9 |
| Comment with an empty text and no image | `400` | #9 |
| ★ Edit my post: text, privacy, chosen followers | Saved, `edited_at` set, "edited" shown | #9 |
| Edit or delete someone else's post that I can see | `403` | #9 |
| Edit or delete a post that does not exist, or I cannot see | `404` | #9 |
| Edit a post with no change | `200`. `edited_at` does not change. | #9 |
| ★ Delete a post with comments and an image | Comments, image file and notifications go too | #9 |
| Delete the same post twice | First `200`, second `404` | #9 |
| Delete a post while another user reads it | That user gets `404` on the next call. No crash. | #9 |
| Feed with no posts | `200` with an empty list. The page says "Nothing here yet." | #9 |
| ★ Feed pagination | 20 per page. No post twice, none skipped. | #9 |
| A new post arrives while the user scrolls | The next page uses `before=<id>`, so nothing shifts | #9 |
| `before` is an id that does not exist | Works. It returns the posts older than that id. | #9 |
| The last page | An empty list. The page stops asking. | #9 |

## 6. Groups and events (#10)

| Case | Expected | Issue |
|---|---|---|
| Create a group with an empty title or description | `400` | #10 |
| The creator is saved as a member | Yes, at once, status `member` | #10 |
| ★ Invite a follower | The user gets a notification. Status `invited`. | #10 |
| Invite someone who is not a follower of the inviter | `403` | #10 |
| Invite someone who is already a member, invited, or requested | `409` | #10 |
| Invite from a user who is not a member | `404` | #10 |
| Accept or decline an invitation that is not for me | `404` | #10 |
| Accept an invitation twice | Second one `404` | #10 |
| ★ Ask to join a group | Status `requested`. The creator gets a notification. | #10 |
| Ask to join when already a member, invited, or requested | `409` | #10 |
| Ask to join a group that does not exist | `404` | #10 |
| A user who is **invited** also asks to join | Treated as accepting the invitation (**to confirm**, section 12) | #10 |
| ★ Someone other than the creator answers a request | `403` | #10 |
| Answer a request that is not there | `404` | #10 |
| ★ A non-member opens posts, comments, events or chat of a group | `404` | #10 |
| The list of all groups | Visible to every user, with no group content | #10 |
| Event with an empty title, or no date | `400` | #10 |
| Event in the past | Accepted. The page shows it as past. | #10 |
| Event by a non-member | `404` | #10 |
| ★ Answer going or not going | Saved. Answering again **changes** the answer, no duplicate. | #10 |
| A non-member answers an event | `404` | #10 |
| Event time zone | Saved as UTC. The page shows the local time of the browser. | #10 |
| A new event | One notification for each member, **not** for the creator | #10 |
| ★ The creator tries to leave the group | `403` with a short message: delete the group instead (E7). Nothing changes. | #10 |
| ★ A member (not the creator) leaves | The membership and that user's event answers are deleted. Posts, comments and messages stay. The group disappears from their list. | #10 |
| A user who left opens the group, its posts or its chat | `404` | #10 |
| A user who left asks to join, or is invited, again | Allowed. The row is gone, so it is a new request or invitation. | #10 |
| Leave a group when not a member, or only invited or requested | `404`. An invitation is answered with decline. A request stays until the creator answers. | #10 |
| The group chat after someone leaves | They get nothing more. The old messages stay for the others. | #10, #11 |
| ★ The creator deletes the group | Members, posts, comments, events, responses, group chat and notifications go. Image files go. "Are you sure?" first. | #10 |
| Someone other than the creator deletes the group | `403`. A user who cannot see the group gets `404`. | #10 |
| Delete a group that is not there, or twice | `404` | #10 |

## 7. Chat and WebSocket (#6, #11)

| Case | Expected | Issue |
|---|---|---|
| ★ Connect to `/ws` without a login | Refused with `401`. No connection. | #6 |
| ★ Connect from another origin | Refused. `CheckOrigin` allows only the same host or an origin in `APP_ORIGINS`, never `return true`. | #6, #16 |
| The session ends while the tab is open: logout, password change, a new login, the 11th login, or expiry | Replaced and evicted sessions are invalidated after the database commit. Expiry is detected on the next ping unless cleanup closes the socket sooner. Invalidated sockets close with code `4001`, and the page goes to the login. | #6, #7, #8, #14, #15 |
| ★ Send 25 WebSocket messages from one tab within 10 seconds | The first 20 pass the rate limiter. The next five are dropped, each with a "Too many messages." error. The connection stays open when the client reads normally. | #15 |
| ★ Same user, three tabs | Every tab gets every message and notification | #6, #11 |
| Message is not valid JSON, or has no `type` | The server sends `error`. The connection stays. | #6 |
| Unknown `type` | `error` message | #6 |
| ★ `chat.send` to a user with no follow in either direction | `error` message. Nothing is saved. | #11 |
| A follows B and B does not follow A | Chat is allowed (one direction is enough) | #11 |
| One user unfollows in the middle of a chat | The next send fails with `error`. Old messages stay readable. | #11 |
| Send a message to yourself | `error` message | #11 |
| Send an empty or spaces-only message | `error` message | #11 |
| Message over 2000 characters | `error` message | #11 |
| ★ Emoji, including ones made of several parts | Saved and shown. Length counts characters. | #11 |
| Send to a group you are not in | `error` message | #11 |
| Send to a group that does not exist | `error` message | #11 |
| The message is saved first, then sent | A message the sender sees is always in the history | #11 |
| ★ The other user is offline | Saved. They see it, and the unread count, at the next login. | #11 |
| The connection drops and comes back | The page reconnects, then loads the history again, so nothing is lost | #11 |
| A slow or dead client | Does not block the other users. The server drops it. | #6 |
| Two goroutines write to one socket | Never. One writer for each connection (gorilla rule). | #6 |
| History: first page, next page | 10 at a time with `before`. No message twice. | #11 |
| History of a chat with no messages | Empty list. The page says "No messages yet." | #11 |
| ★ Unread count | Opening the chat in one tab clears it in every tab (`chat.read`) | #11 |
| A new message arrives in the open chat | It counts as read. The badge does not go up. | #11 |
| Mark a chat read when nothing is unread | `200` | #11 |
| Mark a group chat read when you are not a member | `404` | #11 |
| `typing` is not saved | No row in `messages`. It stops after 5 seconds, or when the user disconnects. | #11 |
| `typing` to someone I may not chat with | Ignored, with no error | #11 |
| ★ Edit or delete my message (bonus) | Others see it live, in every tab | #11 |
| Edit or delete someone else's message (bonus) | `403`. Not found or not visible: `404`. | #11 |
| Edit a message after the follow ended (bonus) | `200`. The sender may still change their own message. | #11 |
| The server restarts | All sockets close. The pages reconnect. | #6 |

## 8. Notifications (#6, #12)

| Case | Expected | Issue |
|---|---|---|
| ★ The four kinds: follow request, group invitation, join request, new event | One bell item each, saved and also live | #12 |
| ★ The user is offline | The notification waits in the database. It shows at the next login. | #12 |
| Notify yourself | Never | #12 |
| Follow, unfollow, follow again | At most one open notification for the same pair | #12 |
| The thing behind a notification was deleted (request, group, event) | The item is deleted too. The bell never shows a dead link. | #12 |
| A user leaves a group | Their `group_event` items of that group are deleted. The bell count updates at once (`notifications.changed`). | #12 |
| ★ Accept or decline from the bell | Works, then the item changes or goes away | #12 |
| Accept from the bell twice, or from two tabs | The second one gets `404`. The page shows a short message. | #12 |
| ★ Mark all as read | The badge goes to 0 in every tab | #12 |
| Mark as read when there are none | `200` | #12 |
| The bell badge and the chat badge | Two separate counts | #12 |
| A very long list of notifications | Loaded in pages | #12 |

## 9. Frontend (#4 and every page)

| Case | Expected |
|---|---|
| ★ A `401` on any call | The session clears. The login page opens. The login form shows its own `401` as a message, with no redirect loop. |
| ★ The server is down, or the network fails | `Notify`: "Cannot reach the server." No blank page. |
| A `500` | `Notify`: "Something went wrong." No technical text. |
| A `400` or `409` with `fields` | The message appears under the matching box |
| ★ Double click on a submit button | The button is off while the request runs. One request only. |
| ★ Refresh on a deep link like `/profile/1` | The page opens (Caddy `try_files`, history mode) |
| An unknown page like `/xyz` | A friendly "Page not found" with a link home |
| A logged-out user opens `/feed` | Goes to the login page |
| A logged-in user opens `/login` or `/register` | Goes to the feed |
| The back button after logout | Shows no private data |
| ★ User text with `<`, `>`, `&`, quotes, `{{ }}` | Shown as plain text. We use `{{ }}`, never `v-html`. |
| A very long word or text with no spaces | The layout does not break. Text wraps. |
| Emoji and other languages (Greek) | Saved and shown correctly |
| Image upload shows a preview, then fails | The error shows under the file box |
| The WebSocket reconnects | No duplicate messages on the page |
| A page closes | Its timers and WebSocket listeners are removed (`onUnmounted`) |
| The browser console | No errors and no warnings in a normal run |

## 10. Security (every issue)

| Case | Expected |
|---|---|
| ★ SQL in a field: `' OR 1=1 --`, `"; DROP TABLE users; --` | Saved as plain text. Every query uses `?`. |
| ★ Change the `{id}` in a URL to another user's (IDOR) | `404` or `403`. Test it on every `{id}` route. |
| ★ Check response headers through Caddy (#15) | `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: same-origin` and `Content-Security-Policy` are present. Normal application functionality works without CSP violations. |
| Call a route without the cookie, with `curl` | `401` on every route except register, login, health and the OAuth routes |
| Skip the page and send a forbidden action with `curl` | Refused. The rules live in `rules.go`, not in Vue. |
| A cross-site form posts to our API | Blocked by `SameSite=Lax`. State-changing routes use `POST`, `PUT` or `DELETE`, never `GET`. |
| The WebSocket from another site | Refused by the origin check: only the same host or an origin in `APP_ORIGINS` |
| A wrong or expired `Authorization: Bearer` token (desktop app, #16) | `401` "Login required.", as a wrong cookie |
| `OPTIONS` (CORS preflight) from an origin outside the same host and outside `APP_ORIGINS` (#16) | `403` "Origin not allowed." No `Access-Control-Allow-*` header |
| Image: `../../etc/passwd` as a name | `404` |
| Image: the content is HTML but the name ends in `.png` | `415`. The type comes from the content. |
| An image is served with a right `Content-Type` | Yes, and `X-Content-Type-Options: nosniff` |
| Errors and logs | No password, hash, cookie value or SQL in an answer or a log |
| Wrong email and wrong password at login | Same message, same status, similar time |

### Known security limitations (#15)

- Login rate limiting is in memory, per instance and per normalized email and client IP pair. It does not fully prevent distributed brute-force attacks. Forwarded client IP handling relies on the current trusted Caddy deployment architecture.
- At capacity, the login limiter evicts an idle entry, preferring the requesting IP; an evicted lockout no longer protects that pair. If every entry has an attempt in flight, new pairs are temporarily refused.
- WebSocket session validation can cause contention on the global registry mutex. Session expiry is detected periodically at the next ping. Operations already in progress cannot be retroactively cancelled.
- WebSocket rate limiting is per connection, not per user. Slow clients can still be disconnected with code `1013` if their outgoing buffer fills.
- A large backlog of expired sessions can increase cleanup costs.

## 11. Data and cleanup (#2, #3, #5)

| Case | Expected |
|---|---|
| Foreign keys are on | `_foreign_keys=1` in the database address. Check with `PRAGMA foreign_keys;`. |
| ★ Delete a user | `ON DELETE CASCADE` removes follows, posts, comments, messages, memberships, sessions and notifications |
| Delete a post | Comments, `post_viewers` and notifications go |
| Delete a group | Members, posts, events, responses and group messages go |
| Files after a delete | Go removes the image files. The database cannot. |
| A file is already missing when we delete | Ignore that error. Delete the row. |
| The seed (bonus) runs on a database that has data | It does not break. Migrations run once. |
| The seed users | `helen` (public), `kostas` and `lefteris` (private) exist, with the follows, groups and posts listed under "Demo λογαριασμοί" in `plan.md`. helen and lefteris have no relation. |

---

## 12. Decisions

Decided by the team. Change a row here and in the code together.

| # | Case | Decision |
|---|---|---|
| E1 | Private to public with pending requests | They stay pending. Nothing is automatic. |
| E2 | An invited user asks to join the same group | Treated as accepting the invitation. |
| E3 | Unfollow someone who is in my private posts' viewers | They lose access at once. The viewer rows may stay. |
| E4 | Deleting an account that created a group | The group is deleted with the account. It needs no extra code: `groups.creator_id` has `ON DELETE CASCADE`, like every other foreign key. The popup lists the user's groups, so nobody is surprised. |
| E5 | The limits in "Limits we assume" | Use them as written. |
| E6 | Session life | A fixed time, e.g. 7 days. After that, `401`. |
| E7 | Can the creator leave a group | No. The creator can leave only by **deleting** the group: `DELETE /api/groups/{id}` (creator only). The route is now in PRD 3.2 and in #10. |
| E8 | Can the other members leave | Yes: `POST /api/groups/{id}/leave`. It deletes the membership and the member's event answers. Posts, comments and messages stay. |
| E9 | Who sees the demo data blocked | The seed is built for the audit: helen and lefteris have no relation, so every "blocked" check uses them. The seed never connects them. |
