#!/bin/sh
# Deterministic bootstrap tests covering selections, adapters, dry-run,
# conflicts (managed block, merge, refuse), idempotency, hooks path handling and
# post-check success/failure. Usage: test-bootstrap.sh [archive-or-repo-root]
set -eu

script_dir=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/.." && pwd)
source_arg=${1:-$repo_root}
source_root=$(CDPATH= cd -- "$source_arg" && pwd)

fixture="$script_dir/bootstrap-fixture.sh"
postcheck="$script_dir/harness-post-check.sh"

work=$(mktemp -d "${TMPDIR:-/tmp}/groundwork-test-bootstrap.XXXXXX")
cleanup() {
  rm -rf "$work"
}
trap cleanup 0 1 2 3 15

failures=0
fail() {
  echo "test-bootstrap: FAIL: $1" >&2
  failures=$((failures + 1))
}
pass() {
  echo "ok: $1"
}

capture() {
  capture_file=$1
  shift
  set +e
  "$@" > "$capture_file" 2>&1
  capture_status=$?
  set -e
}

assert_status() {
  label=$1
  expected=$2
  actual=$3
  file=$4
  if [ "$actual" -eq "$expected" ]; then
    pass "$label"
  else
    fail "$label: exit $actual, want $expected (log: $(cat "$file"))"
  fi
}

assert_contains() {
  label=$1
  pattern=$2
  file=$3
  if grep -q -F -- "$pattern" "$file"; then
    pass "$label"
  else
    fail "$label: missing '$pattern' in $(cat "$file")"
  fi
}

assert_file() {
  label=$1
  file=$2
  if [ -e "$file" ]; then
    pass "$label"
  else
    fail "$label: missing $file"
  fi
}

assert_no_file() {
  label=$1
  file=$2
  if [ ! -e "$file" ]; then
    pass "$label"
  else
    fail "$label: unexpectedly present $file"
  fi
}

create_project() {
  project_dir=$1
  mkdir -p "$project_dir"
  git -C "$project_dir" init -q
  printf '# Demo project\n' > "$project_dir/README.md"
}

create_workflow() {
  project_dir=$1
  mkdir -p "$project_dir/.github/workflows"
  cat > "$project_dir/.github/workflows/verify.yml" <<'YAML'
name: verify

on:
  push:
  pull_request:

jobs:
  build:
    name: build
    runs-on: ubuntu-latest
    steps:
      - run: echo build
  test:
    name: test
    runs-on: ubuntu-latest
    steps:
      - run: echo test
YAML
}

if [ ! -f "$source_root/harness/manifest.json" ] || [ ! -f "$source_root/BOOTSTRAP.md" ]; then
  echo "test-bootstrap: source $source_root must contain BOOTSTRAP.md and harness/manifest.json" >&2
  exit 2
fi

gbin=""
wbin=""
if [ -f "$source_root/groundwork" ]; then
  gbin="$source_root/groundwork"
elif [ -f "$source_root/groundwork.exe" ]; then
  gbin="$source_root/groundwork.exe"
else
  gbin=$(command -v groundwork 2>/dev/null || command -v groundwork.exe 2>/dev/null || true)
fi
if [ -f "$source_root/groundwork-ci-watch" ]; then
  wbin="$source_root/groundwork-ci-watch"
elif [ -f "$source_root/groundwork-ci-watch.exe" ]; then
  wbin="$source_root/groundwork-ci-watch.exe"
else
  wbin=$(command -v groundwork-ci-watch 2>/dev/null || command -v groundwork-ci-watch.exe 2>/dev/null || true)
fi
if [ -z "$gbin" ] || [ -z "$wbin" ]; then
  echo "test-bootstrap: groundwork and groundwork-ci-watch binaries are required in source root or PATH" >&2
  exit 2
fi

marker_count() {
  file=$1
  marker=$2
  grep -c -x -F "$marker" "$file" || true
}

# A. Minimal neutral selection: dry-run, apply, idempotent re-run, post-check.
p="$work/a-minimal-neutral"
create_project "$p"
log="$work/a-dry.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection minimal --adapter neutral --dry-run
assert_status "minimal neutral dry-run exits 0" 0 "$capture_status" "$log"
assert_contains "dry-run plans core-rules block" "plan: part=core-rules action=create target=AGENTS.md" "$log"
assert_contains "dry-run plans neutral baseline" "docs/harness/neutral-baseline.md" "$log"
assert_no_file "dry-run writes no AGENTS.md" "$p/AGENTS.md"

log="$work/a-apply.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection minimal --adapter neutral
assert_status "minimal neutral apply exits 0" 0 "$capture_status" "$log"
assert_file "minimal neutral creates AGENTS.md" "$p/AGENTS.md"
assert_file "minimal neutral creates neutral baseline" "$p/docs/harness/neutral-baseline.md"
assert_no_file "minimal neutral creates no optional config" "$p/.groundwork/ci-watch.json"
before_agents=$(cksum "$p/AGENTS.md")
log="$work/a-rerun.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection minimal --adapter neutral
assert_status "minimal neutral re-run exits 0" 0 "$capture_status" "$log"
assert_contains "minimal neutral re-run leaves AGENTS.md unchanged" "action=unchanged target=AGENTS.md" "$log"
after_agents=$(cksum "$p/AGENTS.md")
if [ "$before_agents" = "$after_agents" ]; then
  pass "minimal neutral re-run is idempotent"
else
  fail "minimal neutral re-run changed AGENTS.md"
fi
log="$work/a-post.log"
capture "$log" sh "$postcheck" --target "$p" --source "$source_root" \
  --selection minimal --adapter neutral
assert_status "minimal neutral post-check passes" 0 "$capture_status" "$log"
assert_contains "post-check report is not an install manifest" "not an install manifest" "$log"
assert_contains "post-check notes neutral limitations" "neutral adapter provides baseline instructions" "$log"

# B. Minimal OpenCode selection.
p="$work/b-minimal-opencode"
create_project "$p"
log="$work/b-apply.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection minimal --adapter opencode
assert_status "minimal opencode apply exits 0" 0 "$capture_status" "$log"
assert_file "minimal opencode installs ci-watch command" "$p/.opencode/commands/ci-watch.md"
assert_file "minimal opencode installs review-change command" "$p/.opencode/commands/review-change.md"
assert_file "minimal opencode installs gate-reviewer agent" "$p/.opencode/agents/gate-reviewer.md"
assert_no_file "minimal opencode installs no optional skills" "$p/.opencode/skills"
log="$work/b-post.log"
capture "$log" sh "$postcheck" --target "$p" --source "$source_root" \
  --selection minimal --adapter opencode
assert_status "minimal opencode post-check passes" 0 "$capture_status" "$log"

# C. Extended OpenCode selection with workflow/config mirror and idempotency.
p="$work/c-extended-opencode"
create_project "$p"
create_workflow "$p"
log="$work/c-dry.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection extended --adapter opencode --dry-run
assert_status "extended opencode dry-run exits 0" 0 "$capture_status" "$log"
assert_contains "dry-run plans docs-links" "part=docs-links" "$log"
assert_contains "dry-run plans ci-watcher config" "target=.groundwork/ci-watch.json" "$log"
assert_contains "dry-run plans hook path" "plan: hooks-path action=set .githooks" "$log"
assert_contains "dry-run plans sdd" "part=sdd" "$log"
assert_contains "dry-run plans review-gate" "part=review-gate" "$log"
assert_no_file "extended dry-run writes no hook" "$p/.githooks/pre-push"

log="$work/c-apply.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection extended --adapter opencode
assert_status "extended opencode apply exits 0" 0 "$capture_status" "$log"
assert_file "extended installs docs-links skill" "$p/.opencode/skills/docs-links/SKILL.md"
assert_file "extended installs profile template" "$p/.groundwork/profile.template.json"
assert_no_file "docs-links does not self-approve profile" "$p/.groundwork/profile.json"
assert_file "extended installs ci-watcher skill" "$p/.opencode/skills/ci-watcher/SKILL.md"
assert_file "extended installs ci-watch config" "$p/.groundwork/ci-watch.json"
assert_file "extended installs POSIX hook" "$p/.githooks/pre-push"
assert_file "extended installs sdd skill" "$p/.opencode/skills/sdd/SKILL.md"
assert_file "extended installs review-gate skill" "$p/.opencode/skills/review-gate/SKILL.md"
assert_file "extended installs review-gate references" "$p/.opencode/skills/review-gate/references/report-contract.md"
assert_file "extended installs presets" "$p/docs/harness/presets/go-cli.md"
bin_ext=""
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) bin_ext=".exe" ;;
esac
assert_file "extended installs groundwork binary" "$p/.groundwork/bin/groundwork${bin_ext}"
assert_file "extended installs groundwork-ci-watch binary" "$p/.groundwork/bin/groundwork-ci-watch${bin_ext}"
assert_contains "extended connects .githooks hooksPath" "hooks-path: set core.hooksPath=.githooks" "$log"
hooks_value=$(git -C "$p" config --get core.hooksPath || true)
if [ "$hooks_value" = ".githooks" ]; then
  pass "git core.hooksPath is .githooks"
else
  fail "git core.hooksPath is '$hooks_value', want .githooks"
fi
if grep -q '"status": "draft"' "$p/.groundwork/profile.template.json" \
  && grep -q '"approval": null' "$p/.groundwork/profile.template.json"; then
  pass "profile template is draft with null approval"
else
  fail "profile template is not a safe draft"
fi
log="$work/c-post.log"
capture "$log" sh "$postcheck" --target "$p" --source "$source_root" \
  --selection extended --adapter opencode
assert_status "extended opencode post-check passes" 0 "$capture_status" "$log"
assert_contains "post-check validates docs.links draft error" "profile_not_approved" "$log"

log="$work/c-rerun.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection extended --adapter opencode
assert_status "extended opencode re-run exits 0" 0 "$capture_status" "$log"
assert_contains "extended re-run leaves AGENTS.md unchanged" "action=unchanged target=AGENTS.md" "$log"
assert_contains "extended re-run leaves config unchanged" "action=unchanged target=.groundwork/ci-watch.json" "$log"
if [ "$(marker_count "$p/AGENTS.md" '<!-- harness:start -->')" -eq 1 ] \
  && [ "$(marker_count "$p/AGENTS.md" '<!-- harness:end -->')" -eq 1 ]; then
  pass "extended re-run keeps one managed block"
else
  fail "extended re-run changed managed block markers"
fi

links_status=0
set +e
links_out=$("$gbin" docs.links --profile "$p/.groundwork/profile.template.json" --root "$p" 2>&1)
links_status=$?
set -e
if [ "$links_status" -eq 2 ] && printf '%s\n' "$links_out" | grep -q 'profile_not_approved'; then
  pass "groundwork docs.links draft template returns profile_not_approved (exit 2)"
else
  fail "docs.links draft template status=$links_status output=$links_out"
fi
if (cd "$p" && GROUNDWORK_CI_WATCH=never sh .githooks/pre-push origin url </dev/null >/dev/null 2>&1); then
  pass "installed hook runs through sh and honours never"
else
  fail "installed hook failed through sh"
fi

# D. Extended neutral adapter: neutral skills layout and no OpenCode files.
p="$work/d-extended-neutral"
create_project "$p"
create_workflow "$p"
log="$work/d-apply.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection extended --adapter neutral
assert_status "extended neutral apply exits 0" 0 "$capture_status" "$log"
assert_file "neutral extended installs docs-links skill in docs" "$p/docs/harness/skills/docs-links/SKILL.md"
assert_file "neutral extended installs ci-watcher skill in docs" "$p/docs/harness/skills/ci-watcher/SKILL.md"
assert_file "neutral extended installs sdd skill in docs" "$p/docs/harness/skills/sdd/SKILL.md"
assert_file "neutral extended installs neutral baseline" "$p/docs/harness/neutral-baseline.md"
assert_no_file "neutral extended installs no OpenCode directory" "$p/.opencode"
log="$work/d-post.log"
capture "$log" sh "$postcheck" --target "$p" --source "$source_root" \
  --selection extended --adapter neutral
assert_status "extended neutral post-check passes" 0 "$capture_status" "$log"
assert_contains "extended neutral post-check notes limitations" "neutral adapter provides baseline instructions" "$log"

# E. Conflicts: refuse and merge for existing files.
p="$work/e-conflict-refuse"
create_project "$p"
cat > "$p/AGENTS.md" <<'MD'
# Existing rules

Keep this line.
MD
before_agents=$(cksum "$p/AGENTS.md")
log="$work/e-dry.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection minimal --adapter neutral --dry-run
assert_status "dry-run over conflict exits 0" 0 "$capture_status" "$log"
assert_contains "dry-run reports AGENTS conflict" "plan: part=core-rules action=conflict target=AGENTS.md" "$log"
log="$work/e-refuse.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection minimal --adapter neutral --on-conflict refuse
assert_status "refuse conflict exits 1" 1 "$capture_status" "$log"
after_agents=$(cksum "$p/AGENTS.md")
if [ "$before_agents" = "$after_agents" ] && ! grep -q 'harness:start' "$p/AGENTS.md"; then
  pass "refuse leaves existing AGENTS.md unchanged"
else
  fail "refuse modified existing AGENTS.md"
fi
assert_no_file "refuse writes no neutral baseline" "$p/docs/harness/neutral-baseline.md"

p="$work/e-conflict-merge-json"
create_project "$p"
create_workflow "$p"
log="$work/e-setup.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection extended --adapter opencode
assert_status "merge setup install exits 0" 0 "$capture_status" "$log"
sed 's/"poll_seconds": 20/"poll_seconds": 45/' "$p/.groundwork/ci-watch.json" > "$work/custom-ci.json"
cp "$work/custom-ci.json" "$p/.groundwork/ci-watch.json"
before_json=$(cksum "$p/.groundwork/ci-watch.json")
log="$work/e-json-refuse.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection extended --adapter opencode --on-conflict refuse
assert_status "JSON conflict refuse exits 1" 1 "$capture_status" "$log"
after_json=$(cksum "$p/.groundwork/ci-watch.json")
if [ "$before_json" = "$after_json" ]; then
  pass "JSON conflict refuse leaves config unchanged"
else
  fail "JSON conflict refuse changed config"
fi
log="$work/e-json-merge.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection extended --adapter opencode --on-conflict merge
assert_status "JSON conflict merge exits 0" 0 "$capture_status" "$log"
assert_contains "JSON merge preserves existing values" "action=preserve-existing target=.groundwork/ci-watch.json" "$log"
if grep -q '"poll_seconds": 45' "$p/.groundwork/ci-watch.json"; then
  pass "JSON merge kept human-edited value"
else
  fail "JSON merge overwrote human-edited config"
fi
log="$work/e-json-post.log"
capture "$log" sh "$postcheck" --target "$p" --source "$source_root" \
  --selection extended --adapter opencode
assert_status "merged config passes post-check" 0 "$capture_status" "$log"

# A generic merge must not silently replace a customized non-JSON file.
p="$work/e-conflict-merge-text"
create_project "$p"
create_workflow "$p"
log="$work/e-text-setup.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection extended --adapter opencode
assert_status "text merge setup install exits 0" 0 "$capture_status" "$log"
custom_file="$p/.opencode/commands/ci-watch.md"
printf '\nUser-owned customization.\n' >> "$custom_file"
before_text=$(cksum "$custom_file")
log="$work/e-text-merge.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection extended --adapter opencode --on-conflict merge
assert_status "non-JSON merge conflict is refused" 1 "$capture_status" "$log"
assert_contains "non-JSON conflict explains manual merge" "cannot be merged automatically" "$log"
after_text=$(cksum "$custom_file")
if [ "$before_text" = "$after_text" ]; then
  pass "non-JSON merge refusal preserves customized file"
else
  fail "non-JSON merge refusal changed customized file"
fi

# F. Managed block: append, replace stale block, preserve outside text, idempotent.
p="$work/f-managed"
create_project "$p"
cat > "$p/AGENTS.md" <<'MD'
# Team conventions

Keep our existing text.
MD
log="$work/f-append.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection minimal --adapter neutral --on-conflict managed
assert_status "managed conflict on existing AGENTS.md exits 0" 0 "$capture_status" "$log"
assert_contains "managed block was appended" "action=managed-block-append target=AGENTS.md" "$log"
if grep -q 'Keep our existing text.' "$p/AGENTS.md" \
  && [ "$(marker_count "$p/AGENTS.md" '<!-- harness:start -->')" -eq 1 ] \
  && [ "$(marker_count "$p/AGENTS.md" '<!-- harness:end -->')" -eq 1 ]; then
  pass "managed append adds one block and keeps existing text"
else
  fail "managed append result is wrong"
fi
log="$work/f-post.log"
capture "$log" sh "$postcheck" --target "$p" --source "$source_root" \
  --selection minimal --adapter neutral
assert_status "managed append passes post-check" 0 "$capture_status" "$log"
before_agents=$(cksum "$p/AGENTS.md")
log="$work/f-rerun.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection minimal --adapter neutral --on-conflict managed
assert_status "managed re-run exits 0" 0 "$capture_status" "$log"
assert_contains "managed re-run leaves block unchanged" "action=unchanged target=AGENTS.md" "$log"
after_agents=$(cksum "$p/AGENTS.md")
if [ "$before_agents" = "$after_agents" ]; then
  pass "managed re-run is idempotent"
else
  fail "managed re-run changed AGENTS.md"
fi

p="$work/f-stale"
create_project "$p"
cat > "$p/AGENTS.md" <<'MD'
# Top custom section

<!-- harness:start -->
stale old rule
<!-- harness:end -->

# Bottom custom section
MD
log="$work/f-replace.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection minimal --adapter neutral --on-conflict managed
assert_status "managed stale block update exits 0" 0 "$capture_status" "$log"
assert_contains "managed replaces stale block" "action=managed-block target=AGENTS.md" "$log"
if grep -q '# Top custom section' "$p/AGENTS.md" \
  && grep -q '# Bottom custom section' "$p/AGENTS.md" \
  && ! grep -q 'stale old rule' "$p/AGENTS.md" \
  && [ "$(marker_count "$p/AGENTS.md" '<!-- harness:start -->')" -eq 1 ]; then
  pass "managed block update preserves outside text"
else
  fail "managed block update damaged surrounding file"
fi
log="$work/f-replace-post.log"
capture "$log" sh "$postcheck" --target "$p" --source "$source_root" \
  --selection minimal --adapter neutral
assert_status "managed stale update passes post-check" 0 "$capture_status" "$log"

p="$work/f-malformed"
create_project "$p"
cat > "$p/AGENTS.md" <<'MD'
<!-- harness:start -->
unterminated
MD
before_agents=$(cksum "$p/AGENTS.md")
log="$work/f-malformed.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection minimal --adapter neutral --on-conflict managed
assert_status "malformed managed markers exit 1" 1 "$capture_status" "$log"
after_agents=$(cksum "$p/AGENTS.md")
if [ "$before_agents" = "$after_agents" ]; then
  pass "malformed markers are left unchanged"
else
  fail "malformed markers file was modified"
fi

# G. Foreign core.hooksPath is never overwritten.
p="$work/g-foreign-hooks"
create_project "$p"
create_workflow "$p"
git -C "$p" config core.hooksPath custom-hooks
log="$work/g-apply.log"
capture "$log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection extended --adapter opencode
assert_status "apply with foreign hooksPath exits 0" 0 "$capture_status" "$log"
assert_contains "foreign hooksPath is reported as preserved" "preserved foreign core.hooksPath=custom-hooks" "$log"
hooks_value=$(git -C "$p" config --get core.hooksPath || true)
if [ "$hooks_value" = "custom-hooks" ]; then
  pass "foreign core.hooksPath was not overwritten"
else
  fail "foreign core.hooksPath changed to '$hooks_value'"
fi
assert_file "hook file is still installed with foreign path" "$p/.githooks/pre-push"
log="$work/g-post.log"
capture "$log" sh "$postcheck" --target "$p" --source "$source_root" \
  --selection extended --adapter opencode
assert_status "post-check passes with foreign hooksPath note" 0 "$capture_status" "$log"

# H. Post-check failures are reported and use non-zero exit.
p="$work/h-missing"
create_project "$p"
capture "$work/h-setup.log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection minimal --adapter neutral
rm -f "$p/AGENTS.md"
log="$work/h-post.log"
capture "$log" sh "$postcheck" --target "$p" --source "$source_root" \
  --selection minimal --adapter neutral
assert_status "post-check fails on missing AGENTS.md" 1 "$capture_status" "$log"
assert_contains "post-check reports missing AGENTS.md" "AGENTS.md is missing" "$log"
assert_contains "post-check reports failure state" "post-check: failed" "$log"

p="$work/h-bad-config"
create_project "$p"
create_workflow "$p"
capture "$work/h-config-setup.log" sh "$fixture" --source "$source_root" --target "$p" \
  --selection extended --adapter opencode
printf '{ not valid json\n' > "$p/.groundwork/ci-watch.json"
log="$work/h-config-post.log"
capture "$log" sh "$postcheck" --target "$p" --source "$source_root" \
  --selection extended --adapter opencode
assert_status "post-check fails on invalid config" 1 "$capture_status" "$log"
assert_contains "post-check reports invalid ci-watch config" "ci-watch config is invalid or does not mirror workflow jobs" "$log"

if [ "$failures" -ne 0 ]; then
  echo "test-bootstrap: $failures failure(s)" >&2
  exit 1
fi
echo "test-bootstrap: all bootstrap checks passed"
