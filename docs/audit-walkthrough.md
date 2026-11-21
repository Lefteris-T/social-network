# Audit walkthrough — social-network

Every audit question, in an order you can run from start to end, with what you should see. Run it on a lab PC before the release (#12), and again after every fix.

**Draft.** This version uses four new test accounts. #12 rewrites it for the three demo accounts (helen, kostas, lefteris), from a run of the real app on a lab PC.

> **In short**
>
> - One pass, top to bottom. Each step builds on the one before. Do not skip.
> - **4 people, 4 windows.** The steps tell you which window to use.
> - Tick `☐` when the result is what the table says. If not, write the step number on the Audit Board and stop.
> - Source of the questions: [`audit.md`](resources/audit.md). Source of the rules: [`intra.md`](resources/intra.md). Edge cases: [`edge-cases.md`](resources/edge-cases.md).

---

## 0. Prepare

| # | Do | You should see | Result |
|---|---|---|---|
| P1 | Fresh clone of `main`. `cd social-network`. | The folder opens. For the OAuth bonus only: copy `.env.example` to `.env` and fill it in. | ☐ |
| P2 | `docker compose down -v` (clean start) | No error, even if nothing runs | ☐ |
| P3 | `./scripts/docker.sh` (on a lab PC it starts `podman.socket` first, no `sudo`) | Build ends. The address `http://localhost:3000` is printed. | ☐ |
| P4 | Open four windows, all on `http://localhost:3000` | The login page opens in each | ☐ |

The four people. Use `password123` for all. Date of birth can be anything real.

| Name | Window | Email | Profile (set after section 3) |
|---|---|---|---|
| **Ann** | Chrome | `ann@audit.test` | private |
| **Ben** | Firefox | `ben@audit.test` | private |
| **Cleo** | Chrome, private window | `cleo@audit.test` | public |
| **Dan** | Firefox, private window | `dan@audit.test` | public |

Where things are: the **bell** (notifications, with Accept and Decline), the **chat badge** and **Logout** are in the header on every page. People, groups and chat are in the left menu.

---

## 1. Open the project

| # | Audit question | Do | You should see | Result |
|---|---|---|---|---|
| ST1 | Were the allowed packages respected? | `grep -v indirect backend/go.mod` | Only: `gorilla/websocket`, `golang-migrate`, `mattn/go-sqlite3`, `golang.org/x/crypto` (bcrypt), `gofrs/uuid` or `google/uuid`. Nothing else. | ☐ |
| ST2 | Is the backend well organized, like the subject's example, with packages and migrations apart? | `ls backend backend/internal backend/internal/db/migrations/sqlite` | `server.go`, `go.mod`. `internal/app`, `internal/db`. Migrations `000001` to `000004` (and `000005` seed), each with `.up.sql` and `.down.sql`. | ☐ |
| ST3 | Is the frontend well organized? | `ls frontend/src frontend/src/pages frontend/src/components` | `api.js`, `layouts/`, `router/`, `stores/`, `pages/` (6 pages), `components/` (3) | ☐ |

## 2. Backend and database

| # | Audit question | Do | You should see | Result |
|---|---|---|---|---|
| BE1 | Are Server, App and Database three clear parts? | Open `backend/server.go`, `backend/internal/app/`, `backend/internal/db/` | Server starts and embeds. App has the logic. Database opens SQLite and runs migrations. | ☐ |
| BE2 | Does a server receive all incoming requests as the entry point? | `curl -i http://localhost:3000/api/health` | `200`, answered by Go through Caddy | ☐ |
| BE3 | Does the App listen, read the database and answer? | Use the app in the next sections. Also `curl -i http://localhost:3000/api/me` | `401` JSON error, not a crash | ☐ |
| BE4 | Is the core logic in the App (middleware, request handling)? | Open `app/http.go`, `app/rules.go`, `app/routes.go` | Login check, error helpers, and "who sees what" live there | ☐ |
| DB1 | Is SQLite the database? | `docker exec -it backend sqlite3 /data/social-network.db` | The prompt `sqlite>` opens | ☐ |
| DB2 | Can clients read and write data without errors? | Every later section | No error in any step. The browser console is clean. | ☐ |
| DB3 | Is there a migration system? | In `sqlite>`: `SELECT version, dirty FROM schema_migrations;` | The latest version, `dirty` = `0` | ☐ |
| DB4 | Is the migration folder well organized? | See ST2 | Numbered, `up` and `down` pairs, one name per group of tables | ☐ |
| DB5 | Are the migrations applied by the system? | In `sqlite>`: `.tables` | `users`, `sessions`, `follows`, `notifications`, `posts`, `post_viewers`, `comments`, `groups`, `group_members`, `events`, `event_responses`, `messages`, `chat_reads`, `schema_migrations` | ☐ |

Leave the `sqlite3` window open in a terminal. Type `.quit` when you are done. Later steps ask you to look at it.

## 3. Authentication

| # | Audit question | Window | Do | You should see | Result |
|---|---|---|---|---|---|
| AU1 | Are sessions used? | Chrome | Log in (AU4), then browser tools → Cookies | One session cookie, `HttpOnly`. `SELECT * FROM sessions;` has a row. | ☐ |
| AU2 | Are the right form elements in the register form? | Chrome | Open **Register** | Email, Password, First Name, Last Name, Date of Birth, Avatar, Nickname, About Me. The last three are optional. | ☐ |
| AU3 | Does registering save the user without errors? | Chrome | Register **Ann** with every field, an avatar too | Success. `SELECT id, email, first_name FROM users;` shows Ann. | ☐ |
| AU3b | Is the password hashed? | sqlite3 | `SELECT email, substr(password_hash,1,4) FROM users;` | The hash starts with `$2a$` or `$2b$`, never the password | ☐ |
| AU4 | Does login work with the new user? | Chrome | Log out. Log in as Ann. | You reach the feed | ☐ |
| AU5 | Is a wrong password or email detected? | Chrome | Log out. Try Ann with a wrong password. Then try `nobody@audit.test`. | Both show **the same** short message. You stay on the login page. | ☐ |
| AU6 | Is the same user detected on register? | Chrome | Log out. Register Ann again with the same email. | Error under the email box, "already used". `SELECT count(*) FROM users;` did not grow. | ☐ |
| AU7 | Does the other (not logged) browser stay logged out? | Chrome and Firefox | Log in as Ann in Chrome. Refresh Firefox. | Firefox is still on the login page | ☐ |
| AU8 | Do two browsers keep the right users? | Chrome and Firefox | In Firefox, register and log in **Ben**. Refresh both. | Chrome shows Ann. Firefox shows Ben. | ☐ |

Now register **Cleo** and **Dan** in the two private windows, and leave each logged in. Then set the profiles: Ann private, Ben private, Cleo and Dan public (profile page, switch).

## 4. Followers

| # | Audit question | Window | Do | You should see | Result |
|---|---|---|---|---|---|
| FO1 | Can you send a follow request to a private user? | Ann | Open Ben's profile. Press **Follow**. | The button says "Requested" (or similar). It is not a follower yet. | ☐ |
| FO1b | (Notification) Does Ben get a notification? | Ben | Look at the bell, without refreshing | A new item "Ann wants to follow you" appears live, with Accept and Decline | ☐ |
| FO2 | Can the receiver decline? | Ben | Press **Decline** in the bell | The item goes. On Ann's side the button is **Follow** again. | ☐ |
| FO3 | Can the receiver accept? | Ann, Ben | Ann follows Ben again. Ben presses **Accept**. | Ann now follows Ben. Ben's profile shows Ann as a follower. | ☐ |
| FO4 | Both users private: the other direction | Ben, Ann | Ben follows Ann. Ann accepts. | Ann and Ben follow each other | ☐ |
| FO5 | Can you follow a public user with no request? | Ann | Open Cleo's profile. Press **Follow**. | Instant. The button says **Unfollow**. No request. | ☐ |
| FO6 | Can you unfollow? | Ann | Press **Unfollow** on Cleo | + A confirm popup first (bonus). After yes, the button says **Follow**. | ☐ |
| FO7 | (Setup) | Ann | Follow Cleo again | Instant | ☐ |

State now: Ann and Ben follow each other. Ann follows Cleo. Dan follows nobody and nobody follows Dan.

## 5. Profile

First, Ann makes one public post with text only (see section 6 for the full form). Then:

| # | Audit question | Window | Do | You should see | Result |
|---|---|---|---|---|---|
| PR1 | Does the profile show every register field except the password? | Ann | Open **My profile** | Email, first name, last name, date of birth, avatar, nickname, about me. No password. | ☐ |
| PR2 | Does it show every post by the user? | Ann | Same page | The post Ann made | ☐ |
| PR3 | Does it show who you follow and who follows you? | Ann | Same page | Following: Ben and Cleo. Followers: Ben. | ☐ |
| PR4 | Can you switch private and public? | Ann | Use the switch, then switch back | + A confirm popup each time (bonus). The label changes. Ann ends **private**. | ☐ |
| PR5 | Can you see the private profile of someone you follow? | Ann | Open Ben's profile | Full profile: fields, posts, lists | ☐ |
| PR6 | Are you blocked from the private profile of someone you do not follow? | Dan | Open Ben's profile | Only name, avatar and a Follow button. No email, no posts, no lists. | ☐ |
| PR7 | Can you see a public profile you do not follow? | Dan | Open Cleo's profile | Full profile | ☐ |
| PR8 | Can you see a public profile you follow? | Ann | Open Cleo's profile | Full profile | ☐ |

## 6. Posts

| # | Audit question | Window | Do | You should see | Result |
|---|---|---|---|---|---|
| PO1 | Can you create posts and comments after login? | Ann | Create a text post. Then Ben comments on it. | Both appear at once | ☐ |
| PO2 | Can a post have an image (JPG or PNG) or a GIF? | Ann | Create three posts: one with a JPG, one with a PNG, one with a GIF | All three show their image. The GIF moves. | ☐ |
| PO3 | Can a comment have an image or a GIF? | Ben | Comment on Ann's post with a PNG, then with a GIF | Both comments show their image | ☐ |
| PO4 | Can you choose the privacy of a post? | Cleo | Open the post form | Three choices: public, almost private, private | ☐ |
| PO5 | For private, can you pick who sees it? | Cleo | First: Ann and Ben follow Cleo (Ben follows Cleo now, instant). Create **a public post**, **an almost private post** and **a private post** for Ann only. | Choosing private shows a list of Cleo's followers: Ann and Ben | ☐ |
| PO6 | Is each post seen by the right people? | Ann, Ben, Dan | Each opens Cleo's profile | Ann sees all 3. Ben sees public and almost private. Dan sees only the public one. | ☐ |

## 7. Groups

| # | Audit question | Window | Do | You should see | Result |
|---|---|---|---|---|---|
| GR1 | Can you create a group and invite one of your followers? | Cleo | Create **Go study** with a title and a description. Invite **Ann** (a follower). | The group exists. The invite is sent. | ☐ |
| GR2 | Does the invited user get an invitation to accept or refuse? | Ann | Open the bell | "Cleo invited you to Go study" with Accept and Decline (also the notification question, NO3) | ☐ |
| GR2b | Accept it | Ann | Press **Accept** | Ann is a member of Go study | ☐ |
| GR3 | Can a member (not the creator) invite someone? | Ann | In Go study, invite **Ben** (Ben follows Ann). Ben accepts. | Ben is a member | ☐ |
| GR4 | Can a user request to enter a group? | Dan | Open the list of all groups. Find Go study. Press **Join**. | The button says "Requested" | ☐ |
| GR5 | Does the owner get a request to accept or refuse? | Cleo | Open the bell | "Dan wants to join Go study" with Accept and Decline (also NO4) | ☐ |
| GR5b | Accept it | Cleo | Press **Accept** | Dan is a member. The members are Cleo, Ann, Ben and Dan. | ☐ |
| GR6 | Can a member post and comment in the group? | Ann, Ben | Ann posts in Go study. Ben comments. | Both appear for the members | ☐ |
| GR6b | Is it hidden from non-members? | Cleo | Create **Vue study**. Post in it. Then Dan opens it. | Dan gets no posts, no events, no chat | ☐ |
| GR6c | Can the creator refuse a request? | Dan, Cleo | Dan asks to join Vue study. Cleo presses **Decline**. | Dan is not a member. The button is **Join** again. | ☐ |
| GR7 | Does the event form ask for title, description, day and time and two options? | Cleo | In Go study, press **New event** | Title, description, day and time. The event shows **Going** and **Not going**. | ☐ |
| GR8 | Can the other users see the event and vote? | Ann, Ben | Open Go study | Both see the event. Ann presses **Going**. Ben presses **Not going**. | ☐ |
| GR8b | Is the vote counted? | Cleo | Open the event | Going: Ann. Not going: Ben | ☐ |

## 8. Chat

Use these windows: Ann, Ben and Cleo logged in. Dan too.

| # | Audit question | Window | Do | You should see | Result |
|---|---|---|---|---|---|
| CH1 | Does the other user get a private message in real time? | Ann, Ben | Ann sends "hello" to Ben. Do not refresh Ben. | Ben sees it at once, and the chat badge goes up | ☐ |
| CH2 | Is a chat between users who do not follow each other refused? | Dan, Ben | Dan tries to message Ben (nobody follows Dan, Dan follows nobody) | No chat opens, or the send fails with a short message. Ben gets nothing. | ☐ |
| CH3 | Does a normal chat go well, without crashing the server? | Ann, Ben | Send 10 messages both ways | All arrive in order. In a terminal, `docker ps` still shows `backend` **Up**. | ☐ |
| CH4 | Does only the targeted user get it? (3 windows) | Ann, Ben, Cleo | Ann sends "only Cleo" to Cleo (Ann follows Cleo) | Cleo gets it. Ben gets nothing. | ☐ |
| CH5 | Do all members get a group message in real time? | Ann, Ben, Cleo | Ann writes "hello group" in the Go study chat | Ben and Cleo see it at once | ☐ |
| CH6 | Does the group chat go well, without crashing the server? | Ann, Ben, Cleo | All three write 5 messages each | Everyone sees all 15, same order. `docker ps` is still **Up**. | ☐ |
| CH7 | Can you send emojis? | Ann | Send "😀 👍 🎉" in a private chat and in the group chat | Shown correctly to the others | ☐ |

## 9. Notifications

Most of these were seen already. Tick them again here, in the same windows, with the bell open.

| # | Audit question | Do | You should see | Result |
|---|---|---|---|---|
| NO1 | Can you see notifications on every page? | In one window, open Feed, Profile, Groups, a group and Chat | The bell is in the header on **every** page | ☐ |
| NO2 | A follow request (two private users) | See FO1b | Ben got "Ann wants to follow you" | ☐ |
| NO3 | A group invitation | See GR2 | Ann got the invitation, with Accept and Decline | ☐ |
| NO4 | A request to join a group | See GR5 | Cleo got the request, with Accept and Decline | ☐ |
| NO5 | A new event in a group | Cleo creates a second event in Go study | Ann, Ben and Dan each get a notification. Cleo does not. | ☐ |
| NO6 | Is a notification different from a message? | Compare the bell and the chat badge | Two different badges, in different places | ☐ |
| NO7 | Is it saved? | Log Ben out. Cleo creates a third event in Go study. Log Ben in. | The notification is waiting in the bell | ☐ |

## 10. Docker

| # | Audit question | Do | You should see | Result |
|---|---|---|---|---|
| DK1 | Are there two containers, backend and frontend, not empty? | `docker ps -a --size` | `backend` and `frontend`, both **Up**, both with a size above `0B` | ☐ |
| DK2 | Can you open the app in a browser through the containers? | Open `http://localhost:3000` in a new window | The app opens | ☐ |
| DK3 | Does it survive a restart? | `docker compose down`, then `./scripts/docker.sh`. Log in as Ann. | Ann, her posts and her images are still there | ☐ |
| DK4 | Does a clean start reset it? | `docker compose down -v`, then `./scripts/docker.sh` | Empty database. Ann does not exist any more. | ☐ |

## 11. Bonus

| # | Audit question | Do | You should see | Result |
|---|---|---|---|---|
| B1 | Can you log in with GitHub or Google? | On the login page press **GitHub** or **Google** | You come back logged in, with a new account (needs `.env`, copied from `.env.example`) | ☐ |
| B2 | Is there a migration that fills the database? | `ls backend/internal/db/migrations/sqlite`. After a clean start, log in as `helen@test.com` / `password123`. | `000005_seed_data` exists. helen has posts, groups and messages. | ☐ |
| B3 | A confirm popup when you unfollow? | See FO6 | Yes | ☐ |
| B4 | A confirm popup when you switch public and private? | See PR4 | Yes | ☐ |
| B5 | Another notification apart from the four? | Ben accepts Ann's follow request | Ann gets "Ben accepted your follow request" | ☐ |
| B6 | A script to build the images and containers? | `cat scripts/docker.sh` | Builds and starts both containers. See P3. | ☐ |
| B7 | Is the project well done in general? | Judge | Yes, no errors in the browser console during the whole walk | ☐ |

---

## 12. Subject rules the audit does not ask

These are in the subject ([`intra.md`](resources/intra.md)) but no audit question names them. A good auditor may try them.

| # | Rule | Do | You should see | Result |
|---|---|---|---|---|
| SR1 | Logout is available at all times | Look at every page | **Logout** is in the header every time | ☐ |
| SR2 | The user stays logged in until logout | Close the tab, open the address again | Still logged in | ☐ |
| SR3 | You can only unfollow someone you follow | Open a profile you do not follow | The button is **Follow**, never **Unfollow** | ☐ |
| SR4 | There is a section to browse all groups | Open Groups as Dan | Every group is listed, including ones Dan is not in | ☐ |
| SR5 | Images: JPEG, PNG and GIF | PO2 and PO3 | All three types work | ☐ |
| SR6 | An event has at least two options | GR7 | **Going** and **Not going** | ☐ |
| SR7 | Private chat needs a follow in one direction | CH1, CH2 | Allowed with one follow. Refused with none. | ☐ |
| SR8 | History loads after a refresh | Refresh Ann's chat with Ben | The old messages are still there | ☐ |

## 13. Our extras, not audited

We built these on top of the subject. They are not audit questions, but a broken one looks bad. The **Xtras Board** (#12) tests them step by step, with the ★ rows of [`edge-cases.md`](resources/edge-cases.md). Until then, use these sections:

| Extra | Where |
|---|---|
| Edit and delete a post, comment or message | `edge-cases.md` section 5 and 7 |
| Change password. Delete the account. | `edge-cases.md` section 4 |
| Delete a group (creator only) | `edge-cases.md` section 6 |
| "typing…" and unread counts | `edge-cases.md` section 7 |
| Error messages and the console | `edge-cases.md` sections 1 and 9 |

---

## Result

| | |
|---|---|
| Steps ticked | / |
| Steps failed | |
| Fixed in | (issue or PR numbers) |
| Passed on a lab PC | ☐ yes |
| Signed | |
