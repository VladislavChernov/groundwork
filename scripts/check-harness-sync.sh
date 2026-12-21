#!/bin/sh
# Verify the OpenCode copies, repository hook and catalog hook stay byte-identical.
set -eu

script_dir=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/.." && pwd)
cd "$repo_root"

failures=0
check_same() {
  expected=$1
  actual=$2
  if [ ! -f "$expected" ]; then
    echo "check-harness-sync: missing catalog file $expected" >&2
    failures=$((failures + 1))
    return
  fi
  if [ ! -f "$actual" ]; then
    echo "check-harness-sync: missing copy $actual" >&2
    failures=$((failures + 1))
    return
  fi
  if cmp -s "$expected" "$actual"; then
    echo "ok: $actual"
  else
    echo "check-harness-sync: $actual differs from $expected" >&2
    failures=$((failures + 1))
  fi
}

check_same harness/adapters/opencode/commands/ci-watch.md .opencode/commands/ci-watch.md
check_same harness/adapters/opencode/commands/review-change.md .opencode/commands/review-change.md
check_same harness/adapters/opencode/agents/gate-reviewer.md .opencode/agents/gate-reviewer.md
check_same harness/ci-watcher/SKILL.md .opencode/skills/ci-watcher/SKILL.md
check_same harness/docs-links/SKILL.md .opencode/skills/docs-links/SKILL.md
check_same harness/sdd/SKILL.md .opencode/skills/sdd/SKILL.md
check_same harness/review-gate/SKILL.md .opencode/skills/review-gate/SKILL.md
check_same harness/review-gate/references/checklist.md .opencode/skills/review-gate/references/checklist.md
check_same harness/review-gate/references/report-contract.md .opencode/skills/review-gate/references/report-contract.md
check_same harness/review-gate/references/review-registry-template.md .opencode/skills/review-gate/references/review-registry-template.md
check_same harness/ci-watcher/hooks/pre-push .githooks/pre-push

if grep -q 'BOOTSTRAP.md' README.md; then
  echo "ok: README.md links BOOTSTRAP.md"
else
  echo "check-harness-sync: README.md must link BOOTSTRAP.md" >&2
  failures=$((failures + 1))
fi

if [ "$failures" -ne 0 ]; then
  echo "check-harness-sync: $failures mismatch(es)" >&2
  exit 1
fi
echo "check-harness-sync: all synced copies match"
