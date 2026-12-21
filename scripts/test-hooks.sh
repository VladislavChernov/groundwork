#!/bin/sh
# Test the POSIX pre-push hook: disable switch, invalid values, missing binary,
# background launch, config pass-through and refs input.
set -eu

script_dir=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/.." && pwd)
hook="$repo_root/.githooks/pre-push"

if [ ! -f "$hook" ]; then
  echo "test-hooks: hook not found: $hook" >&2
  exit 1
fi

work=$(mktemp -d "${TMPDIR:-/tmp}/groundwork-test-hooks.XXXXXX")
cleanup() {
  rm -rf "$work"
}
trap cleanup 0 1 2 3 15

project="$work/project"
mkdir -p "$project"
git -C "$project" init -q

fake="$work/fake-watcher"
cat > "$fake" <<'FAKE'
#!/bin/sh
out=${FAKE_OUT:?}
refs=""
prev=""
for arg in "$@"; do
  if [ "$prev" = "--refs-file" ]; then
    refs=$arg
  fi
  prev=$arg
done
{
  printf 'args=%s\n' "$*"
  if [ -n "$refs" ] && [ -f "$refs" ]; then
    printf 'refs:\n'
    cat "$refs"
  fi
  printf 'done\n'
} > "$out"
FAKE
chmod 755 "$fake"

refs_input="$work/refs-input"
cat > "$refs_input" <<'REFS'
refs/heads/feature 1111111111111111111111111111111111111111 refs/heads/feature 0000000000000000000000000000000000000000
REFS

failures=0
fail() {
  echo "test-hooks: FAIL: $1" >&2
  failures=$((failures + 1))
}
pass() {
  echo "ok: $1"
}

# 1. never consumes stdin and never invokes the watcher.
out_never="$work/never.out"
status=0
(cd "$project" && env GROUNDWORK_CI_WATCH=never GROUNDWORK_CI_WATCH_BIN="$fake" FAKE_OUT="$out_never" \
  sh "$hook" origin url < "$refs_input") > "$work/never.log" 2>&1 || status=$?
if [ "$status" -eq 0 ] && [ ! -e "$out_never" ]; then
  pass "GROUNDWORK_CI_WATCH=never skips watcher"
else
  fail "never mode status=$status or watcher was invoked"
fi

# 2. Invalid mode must exit 2 with a diagnostic.
status=0
(cd "$project" && env GROUNDWORK_CI_WATCH=bad GROUNDWORK_CI_WATCH_BIN="$fake" FAKE_OUT="$work/bad.out" \
  sh "$hook" origin url < "$refs_input") > "$work/bad.log" 2>&1 || status=$?
if [ "$status" -eq 2 ] && grep -q 'auto, always or never' "$work/bad.log"; then
  pass "invalid GROUNDWORK_CI_WATCH exits 2"
else
  fail "invalid GROUNDWORK_CI_WATCH status=$status log=$(cat "$work/bad.log")"
fi

# 3. Missing watcher binary must not block push and must report the miss.
status=0
(cd "$project" && env GROUNDWORK_CI_WATCH_BIN="$work/does-not-exist" \
  sh "$hook" origin url < "$refs_input") > "$work/missing.log" 2>&1 || status=$?
if [ "$status" -eq 0 ] && grep -q 'binary not found' "$work/missing.log"; then
  pass "missing watcher binary warns and allows push"
else
  fail "missing binary status=$status log=$(cat "$work/missing.log")"
fi

wait_for_file() {
  file=$1
  tries=0
  while [ "$tries" -lt 10 ]; do
    if [ -f "$file" ] && grep -q '^done$' "$file"; then
      return 0
    fi
    sleep 1
    tries=$((tries + 1))
  done
  return 1
}

# 4. Default auto mode launches in background with config and refs content.
out_auto="$work/auto.out"
status=0
(cd "$project" && env -u GROUNDWORK_CI_WATCH GROUNDWORK_CI_WATCH_BIN="$fake" FAKE_OUT="$out_auto" \
  GROUNDWORK_CI_WATCH_CONFIG=".groundwork/ci-watch.json" \
  sh "$hook" upstream "https://example.invalid/repo.git" < "$refs_input") > "$work/auto.log" 2>&1 || status=$?
if [ "$status" -eq 0 ]; then
  pass "hook returns 0 immediately in background mode"
else
  fail "background hook status=$status log=$(cat "$work/auto.log")"
fi
if wait_for_file "$out_auto"; then
  if grep -q -- '--config .groundwork/ci-watch.json' "$out_auto" \
    && grep -q -- '--remote upstream' "$out_auto" \
    && grep -q -- '--refs-file' "$out_auto" \
    && grep -q 'refs/heads/feature 1111111111111111111111111111111111111111' "$out_auto"; then
    pass "background watcher received config, remote and pushed refs"
  else
    fail "watcher arguments/refs unexpected: $(cat "$out_auto")"
  fi
else
  fail "background watcher did not finish"
fi
if [ -f "$project/.git/groundwork-ci-watch-hook.log" ]; then
  pass "hook wrote log under .git/"
else
  fail "hook log was not created"
fi

# 5. always mode without config passes remote/refs only.
out_always="$work/always.out"
status=0
(cd "$project" && env GROUNDWORK_CI_WATCH=always GROUNDWORK_CI_WATCH_BIN="$fake" FAKE_OUT="$out_always" \
  sh "$hook" origin "https://example.invalid/repo.git" < "$refs_input") > "$work/always.log" 2>&1 || status=$?
if [ "$status" -eq 0 ] && wait_for_file "$out_always"; then
  if grep -q -- '--remote origin' "$out_always" && ! grep -q -- '--config' "$out_always"; then
    pass "always mode passes remote and refs without config flag"
  else
    fail "always mode args unexpected: $(cat "$out_always")"
  fi
else
  fail "always mode status=$status"
fi

if [ "$failures" -ne 0 ]; then
  echo "test-hooks: $failures failure(s)" >&2
  exit 1
fi
echo "test-hooks: all hook checks passed"
