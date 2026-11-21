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
3. **Before the release (#12):** run every ★ row on a lab PC. The **Xtras Board** (#12) lists them step by step.

Row format: **Case** → **Expected result**. `Issue` says where it is built.

## Limits we assume

First suggestions, like the size limits in PRD 3.3. Change them here and in the code together.

| What | Limit |
|---|---|
| JSON body | 1 MB (`413`) |
| Image file | 10 MB (`413`), JPEG, PNG or GIF only (`415`) |
| Email | up to 254 characters, one `@`, no spaces |
| Password | 8 to 72 bytes (bcrypt reads only 72) |
| First and last name | 1 to 50 characters |
| Nickname | up to 30 characters, optional |
| About me | up to 500 characters, optional |
| Date of birth | not in the future, not older than 120 years |
| Post, comment, message | 1 to 2000 characters after trimming spaces |
| Group or event title | 1 to 100 characters |
| Group or event description | up to 500 characters |
| Page size | `limit` 1 to 50. Default 20. Chat history and comments (bonus) 10. |

Length counts **characters**, not bytes. An emoji is one character. Leading and trailing spaces are trimmed before every check.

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

## 2. Server and Docker (#1, #2)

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
| A Go panic inside a handler | `500` `"Something went wrong."`. Details only in the log. The server keeps running. | #2 |
| Unknown path under `/api` | `404` JSON, not an HTML page | #2 |
| Wrong method, e.g. `DELETE /api/feed` | `405` JSON | #2 |
| Body is not valid JSON, or is empty | `400` | #2 |
| JSON has unknown or extra fields | Extra fields are ignored. They never change data. | #2 |
| Body over 1 MB | `413` | #2 |
| `?limit=0`, `?limit=-5`, `?limit=abc`, `?before=abc` | `400` on `limit` or `before`, never `500` | #2 |
| `?limit=1000` | Cut to 50 | #2 |
| Run on a lab PC (rootless Podman) | Ports 3000 and 8080, named volume, no `sudo` | #1 |
| `docker compose up` before `podman.socket` runs | `docker.sh` starts the socket first | #1 |
| A secret is in the repo | Never. `.env`, `*.db` and `uploads/` are in `.gitignore`. | #1 |

## 3. Accounts and sessions (#6)

| Case | Expected | Issue |
|---|---|---|
| ★ Register with an empty required field | `400` with `fields` for each empty one | #6 |
| ★ Register with the same email again | `409` with `fields.email` | #6 |
| Same email in other letter case (`A@x.com` and `a@x.com`) | `409`. Email is saved in lower case. | #6 |
| Email with spaces around it | Trimmed, then accepted | #6 |
| Not an email (`abc`, `a@`, `@b.com`) | `400` on `email` | #6 |
| Password shorter than 8, or longer than 72 bytes | `400` on `password` | #6 |
| Date of birth in the future, or invalid (`2020-02-30`) | `400` on `date_of_birth` | #6 |
| Name with only spaces | `400` | #6 |
| Nickname, avatar and about me left empty | Accepted | #6 |
| Avatar is not an image, or too big | `415` or `413`. The account is **not** created. | #6 |
| Avatar saved, but the database insert fails | The file is removed. No orphan file. | #6 |
| ★ Login with a wrong password | `401`, one message | #6 |
| ★ Login with an unknown email | `401`, **the same** message and the same time | #6 |
| Login again in the same browser (another tab) | The old session is deleted. A new one replaces the cookie. | #6 |
| ★ Login in two browsers, or a browser and a private window | Two sessions, both work (Q3) | #6 |
| ★ Logout in one browser | Only that session ends. The other stays. | #6 |
| Logout with no session | `200`, nothing to do (not an error page) | #6 |
| Cookie is missing, edited, or has a random value | `401` | #6 |
| Session is expired | `401`, same as no cookie. The expired row can be deleted. | #6 |
| The cookie is `HttpOnly` and `SameSite=Lax` | Yes. `Secure` is off, because Caddy serves plain HTTP on `:80`. | #6 |
| Password is stored | As a bcrypt hash. Never in a log, never in a JSON answer. | #6 |
| `GET /api/me` after the account was deleted | `401` | #6 |
| OAuth (bonus): the user cancels at GitHub or Google | Back to the login page with a short message | #6 |
| OAuth (bonus): `state` is missing or wrong | `400`. No session is made. | #6 |
| OAuth (bonus): the provider gives no email | A clear message. No account is made. | #6 |
| OAuth (bonus): the email already has an account | Log in to that account. No second account. | #6 |

## 4. Followers and profiles (#7)

| Case | Expected | Issue |
|---|---|---|
| ★ Follow a public user | Instant. Status `accepted`. | #7 |
| ★ Follow a private user | Status `pending`. A notification goes to that user. | #7 |
| Follow yourself | `400` | #7 |
| Follow someone you already follow, or already asked | `409` | #7 |
| Follow a user that does not exist | `404` | #7 |
| ★ Accept or decline a request | Only the user who got it. Declined: the row is deleted. | #7 |
| Answer a request that is not there, or was answered | `404` | #7 |
| Answer a request that is for someone else | `404` | #7 |
| ★ Unfollow | The row is deleted. The user loses the posts only followers see. | #7 |
| Unfollow someone you do not follow | `404` | #7 |
| Cancel your own pending request | Same as unfollow. The notification goes away. | #7 |
| ★ Open a private profile as a non-follower | Name, avatar and the follow button only. No email, no posts, no lists. | #7 |
| A **pending** follower opens a private profile | Same as a non-follower | #7 |
| Public to private | Old followers stay followers. New follows need a request. | #7 |
| Private to public | Pending requests stay pending until the owner answers (**to confirm**, see section 12) | #7 |
| Open `/api/users/abc` or `/api/users/99999` | `400` and `404` | #7 |
| Edit my details with an email that another user has | `409` | #7 |
| Change my password with a wrong current password | `400` on `current_password` | #7 |
| Change my password, new one is too short | `400` on `new_password` | #7 |
| After a password change | The other sessions of the user stay (we decided many sessions, Q3) | #7 |
| ★ Delete my account with a wrong password | `400` on `password`. Nothing is deleted. | #7 |
| ★ Delete my account | Everything the user made goes. Image files go. Logged out everywhere. | #7 |
| The deleted user was online in the chat | The WebSocket closes. | #7 |
| The deleted user had a pending request or an invitation | The row is deleted. The other side's bell does not show a broken item. | #7 |
| ★ The deleted user created a group | The group goes too, with its members, posts, events and chat (E4). The "Are you sure?" popup says so. | #7 |

## 5. Posts and comments (#8)

| Case | Expected | Issue |
|---|---|---|
| ★ Post with an empty text and no image | `400` | #8 |
| Post with an image and no text | Accepted | #8 |
| Text is only spaces | `400` | #8 |
| Text over 2000 characters | `400` | #8 |
| ★ Private post, no follower chosen | `400` on `viewers` | #8 |
| Private post, a chosen user is **not** a follower | `400`. The server checks, not the page. | #8 |
| Almost private post | Author and accepted followers only | #8 |
| ★ Open a post you cannot see | `404`, never `403` | #8 |
| A follower is removed after being chosen for a private post | They lose access at once. The server checks the follow row every time. | #8 |
| ★ Image is not JPEG, PNG or GIF | `415` | #8 |
| Image over 10 MB | `413` | #8 |
| Animated GIF | Saved and shown as it is | #8 |
| Two uploads with the same file name | Two different names. The server makes the name. | #8 |
| Image name with `../` in `/api/images/{name}` | `404`. Never a file outside `/data/uploads`. | #2 |
| The image file is missing on disk | `404`. The page shows a placeholder, not a broken icon. | #8 |
| Post in a group by a non-member | `404` | #8, #9 |
| Comment on a post you cannot see | `404` | #8 |
| Comment with an empty text and no image | `400` | #8 |
| ★ Edit my post: text, privacy, chosen followers | Saved, `edited_at` set, "edited" shown | #8 |
| Edit or delete someone else's post that I can see | `403` | #8 |
| Edit or delete a post that does not exist, or I cannot see | `404` | #8 |
| Edit a post with no change | `200`. `edited_at` does not change. | #8 |
| ★ Delete a post with comments and an image | Comments, image file and notifications go too | #8 |
| Delete the same post twice | First `200`, second `404` | #8 |
| Delete a post while another user reads it | That user gets `404` on the next call. No crash. | #8 |
| Feed with no posts | `200` with an empty list. The page says "Nothing here yet." | #8 |
| ★ Feed pagination | 20 per page. No post twice, none skipped. | #8 |
| A new post arrives while the user scrolls | The next page uses `before=<id>`, so nothing shifts | #8 |
| `before` is an id that does not exist | Works. It returns the posts older than that id. | #8 |
| The last page | An empty list. The page stops asking. | #8 |

## 6. Groups and events (#9)

| Case | Expected | Issue |
|---|---|---|
| Create a group with an empty title or description | `400` | #9 |
| The creator is saved as a member | Yes, at once, status `member` | #9 |
| ★ Invite a follower | The user gets a notification. Status `invited`. | #9 |
| Invite someone who is not a follower of the inviter | `403` | #9 |
| Invite someone who is already a member, invited, or requested | `409` | #9 |
| Invite from a user who is not a member | `404` | #9 |
| Accept or decline an invitation that is not for me | `404` | #9 |
| Accept an invitation twice | Second one `404` | #9 |
| ★ Ask to join a group | Status `requested`. The creator gets a notification. | #9 |
| Ask to join when already a member, invited, or requested | `409` | #9 |
| Ask to join a group that does not exist | `404` | #9 |
| A user who is **invited** also asks to join | Treated as accepting the invitation (**to confirm**, section 12) | #9 |
| ★ Someone other than the creator answers a request | `403` | #9 |
| Answer a request that is not there | `404` | #9 |
| ★ A non-member opens posts, comments, events or chat of a group | `404` | #9 |
| The list of all groups | Visible to every user, with no group content | #9 |
| Event with an empty title, or no date | `400` | #9 |
| Event in the past | Accepted. The page shows it as past. | #9 |
| Event by a non-member | `404` | #9 |
| ★ Answer going or not going | Saved. Answering again **changes** the answer, no duplicate. | #9 |
| A non-member answers an event | `404` | #9 |
| Event time zone | Saved as UTC. The page shows the local time of the browser. | #9 |
| A new event | One notification for each member, **not** for the creator | #9 |
| ★ The creator tries to leave the group | `403` with a short message: delete the group instead (E7). Nothing changes. | #9 |
| ★ A member (not the creator) leaves | The membership and that user's event answers are deleted. Posts, comments and messages stay. The group disappears from their list. | #9 |
| A user who left opens the group, its posts or its chat | `404` | #9 |
| A user who left asks to join, or is invited, again | Allowed. The row is gone, so it is a new request or invitation. | #9 |
| Leave a group when not a member, or only invited or requested | `404`. An invitation is answered with decline. A request stays until the creator answers. | #9 |
| The group chat after someone leaves | They get nothing more. The old messages stay for the others. | #9, #10 |
| ★ The creator deletes the group | Members, posts, comments, events, responses, group chat and notifications go. Image files go. "Are you sure?" first. | #9 |
| Someone other than the creator deletes the group | `403`. A user who cannot see the group gets `404`. | #9 |
| Delete a group that is not there, or twice | `404` | #9 |

## 7. Chat and WebSocket (#5, #10)

| Case | Expected | Issue |
|---|---|---|
| ★ Connect to `/ws` without a login | Refused with `401`. No connection. | #5 |
| ★ Connect from another origin | Refused. `CheckOrigin` is the default, never `return true`. | #5 |
| The session ends while the tab is open | The server closes the socket. The page goes to the login. | #5 |
| ★ Same user, three tabs | Every tab gets every message and notification | #5, #10 |
| Message is not valid JSON, or has no `type` | The server sends `error`. The connection stays. | #5 |
| Unknown `type` | `error` message | #5 |
| ★ `chat.send` to a user with no follow in either direction | `error` message. Nothing is saved. | #10 |
| A follows B and B does not follow A | Chat is allowed (one direction is enough) | #10 |
| One user unfollows in the middle of a chat | The next send fails with `error`. Old messages stay readable. | #10 |
| Send a message to yourself | `error` message | #10 |
| Send an empty or spaces-only message | `error` message | #10 |
| Message over 2000 characters | `error` message | #10 |
| ★ Emoji, including ones made of several parts | Saved and shown. Length counts characters. | #10 |
| Send to a group you are not in | `error` message | #10 |
| Send to a group that does not exist | `error` message | #10 |
| The message is saved first, then sent | A message the sender sees is always in the history | #10 |
| ★ The other user is offline | Saved. They see it, and the unread count, at the next login. | #10 |
| The connection drops and comes back | The page reconnects, then loads the history again, so nothing is lost | #10 |
| A slow or dead client | Does not block the other users. The server drops it. | #5 |
| Two goroutines write to one socket | Never. One writer for each connection (gorilla rule). | #5 |
| History: first page, next page | 10 at a time with `before`. No message twice. | #10 |
| History of a chat with no messages | Empty list. The page says "No messages yet." | #10 |
| ★ Unread count | Opening the chat in one tab clears it in every tab (`chat.read`) | #10 |
| A new message arrives in the open chat | It counts as read. The badge does not go up. | #10 |
| Mark a chat read when nothing is unread | `200` | #10 |
| Mark a group chat read when you are not a member | `404` | #10 |
| `typing` is not saved | No row in `messages`. It stops after 5 seconds, or when the user disconnects. | #10 |
| `typing` to someone I may not chat with | Ignored, with no error | #10 |
| ★ Edit or delete my message (bonus) | Others see it live, in every tab | #10 |
| Edit or delete someone else's message (bonus) | `403`. Not found or not visible: `404`. | #10 |
| Edit a message after the follow ended (bonus) | `200`. The sender may still change their own message. | #10 |
| The server restarts | All sockets close. The pages reconnect. | #5 |

## 8. Notifications (#5, #11)

| Case | Expected | Issue |
|---|---|---|
| ★ The four kinds: follow request, group invitation, join request, new event | One bell item each, saved and also live | #11 |
| ★ The user is offline | The notification waits in the database. It shows at the next login. | #11 |
| Notify yourself | Never | #11 |
| Follow, unfollow, follow again | At most one open notification for the same pair | #11 |
| The thing behind a notification was deleted (request, group, event) | The item is deleted too. The bell never shows a dead link. | #11 |
| ★ Accept or decline from the bell | Works, then the item changes or goes away | #11 |
| Accept from the bell twice, or from two tabs | The second one gets `404`. The page shows a short message. | #11 |
| ★ Mark all as read | The badge goes to 0 in every tab | #11 |
| Mark as read when there are none | `200` | #11 |
| The bell badge and the chat badge | Two separate counts | #11 |
| A very long list of notifications | Loaded in pages | #11 |

## 9. Frontend (#3 and every page)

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
| Call a route without the cookie, with `curl` | `401` on every route except register, login, health and the OAuth routes |
| Skip the page and send a forbidden action with `curl` | Refused. The rules live in `rules.go`, not in Vue. |
| A cross-site form posts to our API | Blocked by `SameSite=Lax`. State-changing routes use `POST`, `PUT` or `DELETE`, never `GET`. |
| The WebSocket from another site | Refused by the origin check |
| Image: `../../etc/passwd` as a name | `404` |
| Image: the content is HTML but the name ends in `.png` | `415`. The type comes from the content. |
| An image is served with a right `Content-Type` | Yes, and `X-Content-Type-Options: nosniff` |
| Errors and logs | No password, hash, cookie value or SQL in an answer or a log |
| Wrong email and wrong password at login | Same message, same status, similar time |

## 11. Data and cleanup (#2, #4)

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
| E7 | Can the creator leave a group | No. The creator can leave only by **deleting** the group: `DELETE /api/groups/{id}` (creator only). The route is now in PRD 3.2 and in #9. |
| E8 | Can the other members leave | Yes: `POST /api/groups/{id}/leave`. It deletes the membership and the member's event answers. Posts, comments and messages stay. |
| E9 | Who sees the demo data blocked | The seed is built for the audit: helen and lefteris have no relation, so every "blocked" check uses them. The seed never connects them. |
