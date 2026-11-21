#!/usr/bin/env bash
# Gitea structure for hmim/social-network: merge styles, branch protection,
# labels, milestones, issues and issue dependencies.
#
# Everything comes from docs/MILESTONES.md, so the doc and Gitea cannot disagree:
#   - each "## M<n> — Name" heading is a milestone; its first line is the description;
#   - the Labels table gives the labels;
#   - each "### #<n> — [word] Name" heading is an issue, and its section is the body;
#   - each milestone table gives the labels and the Needs of its issues.
# Only the label colours and the repo settings from plan.md live here.
#
# Idempotent BY TITLE/NAME. Every object is looked up before it is created, so a
# second run creates nothing and exits 0. Safe to re-run after adding issues.
#
# Requires: tea 0.15.1+ with login "ATM", python3 (JSON and Markdown parsing only).
# Never prints the token: authentication is handled entirely inside tea.
#
# Usage:
#   scripts/gitea-setup.sh                    # apply
#   DRY_RUN=1 scripts/gitea-setup.sh          # read only: print what would change
#   SYNC_BODIES=check scripts/gitea-setup.sh  # list issue bodies that drifted from MILESTONES.md
#   SYNC_BODIES=1 scripts/gitea-setup.sh      # and rewrite them to match it
set -euo pipefail

LOGIN="ATM"
REPO="hmim/social-network"
OWNER="${REPO%%/*}"
LEAD="hmim"                       # the only one who pushes to and merges into main and dev
WORK_BRANCH="dev"                 # default branch while we work; main becomes default at #12
PROTECTED_BRANCHES="main dev"
ROOT_URL="https://platform.zone01.gr/git/$REPO/src/branch/$WORK_BRANCH"
MILESTONES_MD="$(cd "$(dirname "$0")/.." && pwd)/docs/MILESTONES.md"
DRY_RUN="${DRY_RUN:-0}"
SYNC_BODIES="${SYNC_BODIES:-0}"

created=0
skipped=0
synced=0

say()  { printf '%s\n' "$*"; }
step() { printf '\n=== %s ===\n' "$*"; }
skip() { printf '  = %s\n' "$*"; skipped=$((skipped + 1)); }
add()  { printf '  + %s\n' "$*"; created=$((created + 1)); }

read_only() { [ "$DRY_RUN" = "1" ] || [ "$SYNC_BODIES" = "check" ]; }

# Every call that CHANGES the remote goes through this, so the whole run can be
# inspected with DRY_RUN=1 before anything is written.
api_write() { # METHOD ENDPOINT [tea api args...]
    local method="$1" endpoint="$2"
    shift 2
    if read_only; then
        printf '  ~ would %s %s\n' "$method" "$endpoint"
        return 0
    fi
    # tea api exits 0 whatever the server answers, so the status line from -i is
    # the only way to notice a refused write.
    local out status
    out="$(tea api --login "$LOGIN" -i -X "$method" "$endpoint" "$@" 2>&1)"
    status="$(printf '%s\n' "$out" | head -1)"
    case "$status" in
        *" 2"[0-9][0-9]*) return 0 ;;
    esac
    say "  ! $method $endpoint refused: $status"
    printf '%s\n' "$out" | grep -o '"message":"[^"]*"' | head -1 | sed 's/^/    /'
    return 1
}

api_read() {
    tea api --login "$LOGIN" "$@"
}

# tea api exits 0 even on 404, so the status line on stderr is the only signal.
api_exists() { # ENDPOINT
    local status
    status="$(tea api --login "$LOGIN" -i "$1" 2>&1 >/dev/null | head -1)"
    case "$status" in
        *" 2"[0-9][0-9]*) return 0 ;;
    esac
    return 1
}

# ---------------------------------------------------------------------------
# docs/MILESTONES.md parser
# ---------------------------------------------------------------------------
# One Python program, called with a command. It prints tab-separated lines, or
# one issue body. It stops with an error when the doc breaks a rule of its
# "How the script reads this file" section, so DRY_RUN=1 also checks the doc.
PARSER='
import posixpath, re, sys

path, root, cmd, args = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4:]
text = open(path, encoding="utf-8").read()

def fail(msg):
    sys.exit("  ! MILESTONES.md: " + msg)

def cells(line):
    return [c.strip() for c in line.strip().strip("|").split("|")]

def ticks(cell):
    return re.findall(r"`([^`]+)`", cell)

def table_after(start, end):
    rows = []
    for line in text[start:end].split("\n"):
        if line.startswith("|") and not re.match(r"\|\s*-", line):
            rows.append(cells(line))
    return rows[1:]  # without the header row

# Labels: the table under "## Labels".
def labels():
    m = re.search(r"^## Labels\n(.*?)(?=^## |^---$)", text, re.M | re.S)
    if not m:
        fail("no \"## Labels\" section")
    out = []
    for row in table_after(m.start(1), m.end(1)):
        names = ticks(row[0])
        if names:
            out.append((names[0], row[1]))
    return out

# Milestones: "## M<n> — Name", the first line under it, and its issue table.
def milestones():
    heads = list(re.finditer(r"^## (M\d+) — (.+)$", text, re.M))
    out = []
    for i, h in enumerate(heads):
        end = heads[i + 1].start() if i + 1 < len(heads) else len(text)
        section = text[h.end():end]
        first = next((l.strip() for l in section.split("\n") if l.strip()), "")
        issues_at = re.search(r"^### ", section, re.M)
        table_end = h.end() + (issues_at.start() if issues_at else len(section))
        rows = [r for r in table_after(h.end(), table_end) if r and r[0].isdigit()]
        out.append({"key": h.group(1), "title": h.group(1) + " — " + h.group(2).strip(),
                    "description": first, "rows": rows, "start": h.start(), "end": end})
    if not out:
        fail("no \"## M<n> — Name\" heading")
    return out

def needs(cell):
    out = []
    for part in re.split(r",\s*", cell):
        r = re.fullmatch(r"#(\d+)\s*[–-]\s*#(\d+)", part.strip())
        if r:
            out += list(range(int(r.group(1)), int(r.group(2)) + 1))
        elif re.fullmatch(r"#\d+", part.strip()):
            out.append(int(part.strip()[1:]))
    return out

def issues():
    out = []
    for ms in milestones():
        rows = {int(r[0]): r for r in ms["rows"]}
        for h in re.finditer(r"^### #(\d+) — (.+)$", text[ms["start"]:ms["end"]], re.M):
            n, title = int(h.group(1)), h.group(2).strip()
            row = rows.get(n)
            if not row:
                fail("#%d has no row in the table of %s" % (n, ms["key"]))
            if not re.fullmatch(r"\[[a-z]+\] " + re.escape(row[1]), title):
                fail("#%d: the title \"%s\" does not match the table name \"%s\"" % (n, title, row[1]))
            out.append({"n": n, "title": title, "milestone": ms["title"],
                        "labels": ticks(row[3]), "needs": needs(row[4])})
    numbers = [i["n"] for i in out]
    if numbers != list(range(1, len(numbers) + 1)):
        fail("issue numbers are not 1..N in order: %s" % numbers)
    for i in out:
        for b in i["needs"]:
            if b >= i["n"]:
                fail("#%d needs #%d, which comes later" % (i["n"], b))
    return out

def absolute(link):
    target = link.group(2)
    if re.match(r"[a-z]+:|#", target):
        return link.group(0)
    file, _, anchor = target.partition("#")
    url = root + "/" + posixpath.normpath("docs/" + file) + ("#" + anchor if anchor else "")
    return "[" + link.group(1) + "](" + url + ")"

def body(n):
    m = re.search(r"^### #" + str(n) + r" — [^\n]+\n(.*?)(?=^### |^## |^---$|\Z)", text, re.M | re.S)
    if not m:
        fail("no section \"### #%s — ...\"" % n)
    raw = m.group(1).strip()
    for heading in ("#### To do", "#### Done when"):
        if not re.search("^" + heading + "$", raw, re.M):
            fail("#%s has no \"%s\" heading" % (n, heading))
    lines, fenced = [], False
    for line in raw.split("\n"):
        if line.lstrip().startswith("```"):
            fenced = not fenced
        elif not fenced and re.match(r"#{4,5} ", line):
            line = line[2:]
        lines.append(line)
    return re.sub(r"\[([^\]]*)\]\(([^)\s]+)\)", absolute, "\n".join(lines))

if cmd == "labels":
    for name, desc in labels():
        print(name + "\t" + desc)
elif cmd == "milestones":
    for ms in milestones():
        print(ms["title"] + "\t" + ms["description"])
elif cmd == "issues":
    for i in issues():
        print("%d\t%s\t%s\t%s" % (i["n"], i["milestone"], ",".join(i["labels"]), i["title"]))
elif cmd == "needs":
    for i in issues():
        if i["needs"]:
            print("%d\t%s" % (i["n"], " ".join(map(str, i["needs"]))))
elif cmd == "body":
    print(body(args[0]))
'
parse() { python3 -c "$PARSER" "$MILESTONES_MD" "$ROOT_URL" "$@"; }

# ---------------------------------------------------------------------------
# 0. Preflight
# ---------------------------------------------------------------------------
step "Preflight"
command -v tea >/dev/null || { say "tea not found. Install tea 0.15.1+ and add the login $LOGIN."; exit 1; }
command -v python3 >/dev/null || { say "python3 not found (needed to read JSON and docs/MILESTONES.md)."; exit 1; }
[ -f "$MILESTONES_MD" ] || { say "$MILESTONES_MD not found: the issues live there."; exit 1; }
# Parse everything once up front: a broken doc stops the run before any write.
labels_tsv="$(parse labels)"
milestones_tsv="$(parse milestones)"
issues_tsv="$(parse issues)"
needs_tsv="$(parse needs)"
while IFS=$'\t' read -r n _; do parse body "$n" >/dev/null; done <<< "$issues_tsv"
say "  ok MILESTONES.md: $(wc -l <<< "$milestones_tsv") milestones, $(wc -l <<< "$labels_tsv") labels, $(wc -l <<< "$issues_tsv") issues"
api_exists "/repos/$REPO" || {
    say "Cannot reach $REPO as login $LOGIN. Check 'tea logins list'."
    exit 1
}
api_exists "/repos/$REPO/branches/$WORK_BRANCH" || {
    say "$WORK_BRANCH is not on the remote yet. Push it first: git push -u origin $WORK_BRANCH"
    exit 1
}
say "  ok $REPO reachable as login $LOGIN, $WORK_BRANCH is pushed"
read_only && say "  READ ONLY: nothing will be written"

# ---------------------------------------------------------------------------
# 1. Repo settings (plan.md: "Ρυθμίσεις στο Gitea")
# ---------------------------------------------------------------------------
# Fast-forward only, so dev and main stay one straight line. Branches update by
# rebase, never by a merge commit. Merged branches are deleted. dev is the
# default branch while we work, so "Closes #n" closes issues on merge.
step "Repo settings"
settings_diff="$(api_read "/repos/$REPO" | python3 -c 'import json,sys
want = {
    "default_branch": sys.argv[1],
    "default_merge_style": "fast-forward-only",
    "allow_fast_forward_only_merge": True,
    "allow_merge_commits": False,
    "allow_rebase": False,
    "allow_rebase_explicit": False,
    "allow_squash_merge": False,
    "default_delete_branch_after_merge": True,
    "default_update_style": "rebase",
    "allow_rebase_update": True,
    "allow_merge_update": False,
}
have = json.load(sys.stdin)
for key, value in want.items():
    if key in have and have[key] != value:
        print(key + "\t" + (value if isinstance(value, str) else json.dumps(value)))' "$WORK_BRANCH")"
if [ -z "$settings_diff" ]; then
    skip "settings already fast-forward only, default branch $WORK_BRANCH"
else
    settings_args=()
    while IFS=$'\t' read -r key value; do
        [ -n "$key" ] || continue
        case "$value" in
            true|false) settings_args+=(-F "$key=$value") ;;
            *)          settings_args+=(-f "$key=$value") ;;
        esac
    done <<< "$settings_diff"
    api_write PATCH "/repos/$REPO" "${settings_args[@]}"
    add "settings: $(printf '%s\n' "$settings_diff" | cut -f1 | paste -sd, - | sed 's/,/, /g')"
fi

# ---------------------------------------------------------------------------
# 2. Branch protection
# ---------------------------------------------------------------------------
# main and dev: only the lead pushes and merges, nobody force-pushes. The
# others reach dev only through a PR that the lead merges.
step "Branch protection"
existing_rules="$(api_read "/repos/$REPO/branch_protections" | python3 -c 'import json,sys
d = json.load(sys.stdin)
for r in (d if isinstance(d, list) else []): print(r.get("rule_name") or r.get("branch_name"))')"
for branch in $PROTECTED_BRANCHES; do
    if printf '%s\n' "$existing_rules" | grep -Fxq "$branch"; then
        skip "protection $branch"
    else
        api_write POST "/repos/$REPO/branch_protections" \
            -f "rule_name=$branch" \
            -F "enable_push=true" \
            -F "enable_push_whitelist=true" \
            -F "push_whitelist_usernames=[\"$LEAD\"]" \
            -F "enable_merge_whitelist=true" \
            -F "merge_whitelist_usernames=[\"$LEAD\"]" \
            -F "enable_force_push=false"
        add "protection $branch: push and merge only $LEAD, no force push"
    fi
done

# ---------------------------------------------------------------------------
# 3. Labels
# ---------------------------------------------------------------------------
step "Labels"
existing_labels="$(api_read "/repos/$REPO/labels?limit=100" \
    | python3 -c 'import json,sys
for l in json.load(sys.stdin): print(l["name"])')"

label_color() {
    case "$1" in
        backend)  echo "1d76db" ;;
        frontend) echo "0e8a16" ;;
        ui)       echo "c5def5" ;;
        bug)      echo "d73a4a" ;;
        bonus)    echo "fbca04" ;;
        docs)     echo "0075ca" ;;
        *)        echo "ededed" ;;
    esac
}

while IFS=$'\t' read -r name desc; do
    [ -n "$name" ] || continue
    if printf '%s\n' "$existing_labels" | grep -Fxq "$name"; then
        skip "label $name"
    else
        api_write POST "/repos/$REPO/labels" \
            -f "name=$name" -f "color=$(label_color "$name")" -f "description=$desc"
        add "label $name"
    fi
done <<< "$labels_tsv"

# ---------------------------------------------------------------------------
# 4. Milestones
# ---------------------------------------------------------------------------
step "Milestones"
existing_milestones="$(api_read "/repos/$REPO/milestones?state=all&limit=100" \
    | python3 -c 'import json,sys
for m in json.load(sys.stdin): print(m["title"])')"

while IFS=$'\t' read -r title desc; do
    [ -n "$title" ] || continue
    if printf '%s\n' "$existing_milestones" | grep -Fxq "$title"; then
        skip "milestone $title"
    else
        api_write POST "/repos/$REPO/milestones" -f "title=$title" -f "description=$desc"
        add "milestone $title"
    fi
done <<< "$milestones_tsv"

# Titles are stable, IDs are not: resolve the maps after creation.
label_ids=""
milestone_ids=""
if ! read_only; then
    label_ids="$(api_read "/repos/$REPO/labels?limit=100" \
        | python3 -c 'import json,sys
for l in json.load(sys.stdin): print(l["name"] + "\t" + str(l["id"]))')"
    milestone_ids="$(api_read "/repos/$REPO/milestones?state=all&limit=100" \
        | python3 -c 'import json,sys
for m in json.load(sys.stdin): print(m["title"] + "\t" + str(m["id"]))')"
fi
label_id()     { printf '%s\n' "$label_ids"     | awk -F'\t' -v n="$1" '$1==n {print $2; exit}'; }
milestone_id() { printf '%s\n' "$milestone_ids" | awk -F'\t' -v t="$1" '$1==t {print $2; exit}'; }

# ---------------------------------------------------------------------------
# 5. Issues
# ---------------------------------------------------------------------------
# Created in number order on an empty tracker, so Gitea's numbers match the ones
# in docs/MILESTONES.md; a mismatch is reported. No assignee: each member sets
# themselves when they take an issue (the first line of every To do).
#
# SYNC_BODIES brings the body of an existing issue back in line with the doc.
# Titles, labels, milestone, assignee and state are never touched by the sync.
step "Issues"

issues_json="$(mktemp)"
trap 'rm -f "$issues_json"' EXIT
fetch_issues() {
    local page=1 batch
    printf '[' > "$issues_json"
    while :; do
        batch="$(api_read "/repos/$REPO/issues?state=all&type=issues&limit=50&page=$page")"
        [ "$batch" = "[]" ] && break
        [ "$page" -gt 1 ] && printf ',' >> "$issues_json"
        printf '%s' "${batch:1:${#batch}-2}" >> "$issues_json"
        page=$((page + 1))
    done
    printf ']' >> "$issues_json"
}
fetch_issues

issue_number() { # TITLE -> number, or nothing
    python3 -c 'import json,sys
for i in json.load(open(sys.argv[1])):
    if i["title"] == sys.argv[2]: print(i["number"]); break' "$issues_json" "$1"
}

# Prints the issue number when the remote body differs from stdin, else nothing.
# Line endings and trailing whitespace are ignored: Gitea may normalise them.
body_differs() { # TITLE < BODY
    python3 -c 'import json,sys
norm = lambda s: "\n".join(l.rstrip() for l in (s or "").replace("\r\n", "\n").strip().split("\n"))
want = sys.stdin.read()
for i in json.load(open(sys.argv[1])):
    if i["title"] == sys.argv[2]:
        if norm(i["body"]) != norm(want): print(i["number"])
        break' "$issues_json" "$1"
}

issue() { # NUMBER  MILESTONE-TITLE  LABELS-CSV  TITLE
    local expected="$1" ms_title="$2" labels_csv="$3" title="$4"
    local body number ms ids label id
    body="$(parse body "$expected")"

    number="$(issue_number "$title")"
    if [ -n "$number" ]; then
        local drift=""
        [ "$SYNC_BODIES" != "0" ] && drift="$(printf '%s' "$body" | body_differs "$title")"
        if [ -z "$drift" ]; then
            skip "#$number $title"
        elif [ "$SYNC_BODIES" = "check" ]; then
            printf '  ~ #%s body differs: %s\n' "$number" "$title"
        else
            api_write PATCH "/repos/$REPO/issues/$number" -f "body=$body"
            printf '  ~ #%s body synced: %s\n' "$number" "$title"
            synced=$((synced + 1))
        fi
        return 0
    fi

    if read_only; then
        printf '  ~ would create #%s [%s | %s] %s (%s lines)\n' \
            "$expected" "${ms_title%% —*}" "${labels_csv:-no label}" "$title" "$(wc -l <<< "$body")"
        created=$((created + 1))
        return 0
    fi

    ms="$(milestone_id "$ms_title")"
    [ -n "$ms" ] || { say "  ! no milestone $ms_title"; return 1; }

    ids=""
    while IFS= read -r label; do
        [ -n "$label" ] || continue
        id="$(label_id "$label")"
        [ -n "$id" ] || { say "  ! no label $label"; return 1; }
        ids="${ids:+$ids,}$id"
    done <<< "$(printf '%s' "$labels_csv" | tr ',' '\n')"

    api_write POST "/repos/$REPO/issues" \
        -f "title=$title" \
        -f "body=$body" \
        -F "labels=[$ids]" \
        -F "milestone=$ms"
    add "$title"
    fetch_issues
    number="$(issue_number "$title")"
    [ "$number" = "$expected" ] || say "  ! created as #$number, docs/MILESTONES.md calls it #$expected"
}

while IFS=$'\t' read -r n ms_title labels_csv title; do
    [ -n "$n" ] || continue
    issue "$n" "$ms_title" "$labels_csv" "$title"
done <<< "$issues_tsv"

# ---------------------------------------------------------------------------
# 6. Issue dependencies
# ---------------------------------------------------------------------------
# The Needs column of each milestone table. A blocked issue says so on its own
# page (Depends on), and its blockers list it (Blocks). Resolved by TITLE, never
# by assumed number.
step "Issue dependencies"

title_of() { printf '%s\n' "$issues_tsv" | awk -F'\t' -v n="$1" '$1==n {print $4; exit}'; }

depends_on() { # BLOCKED_NUMBER BLOCKER_NUMBER...
    local blocked_title blocked b blocker existing
    blocked_title="$(title_of "$1")"
    shift
    blocked="$(issue_number "$blocked_title")"
    if [ -z "$blocked" ]; then
        printf '  ~ would link once created: %s needs #%s\n' "$blocked_title" "$*"
        return 0
    fi
    existing="$(api_read "/repos/$REPO/issues/$blocked/dependencies" \
        | python3 -c 'import json,sys
d = json.load(sys.stdin)
for i in (d if isinstance(d, list) else []): print(i["number"])')"
    for b in "$@"; do
        blocker="$(issue_number "$(title_of "$b")")"
        [ -n "$blocker" ] || { printf '  ~ blocker #%s not created yet\n' "$b"; continue; }
        if printf '%s\n' "$existing" | grep -Fxq "$blocker"; then
            skip "#$blocked blocked by #$blocker"
        else
            # The body is a Gitea IssueMeta. Its repository field is "repo", not "name".
            api_write POST "/repos/$REPO/issues/$blocked/dependencies" \
                -F "index=$blocker" \
                -f "owner=$OWNER" \
                -f "repo=${REPO#*/}"
            add "#$blocked blocked by #$blocker"
        fi
    done
}

while IFS=$'\t' read -r n blockers; do
    [ -n "$n" ] || continue
    # shellcheck disable=SC2086  # one argument per blocker
    depends_on "$n" $blockers
done <<< "$needs_tsv"

printf '\n=== Summary ===\n'
if read_only; then
    printf '  would create: %d\n  already present: %d\n' "$created" "$skipped"
else
    printf '  created: %d\n  already present: %d\n' "$created" "$skipped"
fi
[ "$SYNC_BODIES" = "1" ] && printf '  bodies synced: %d\n' "$synced"
say "Re-running this script creates nothing."
