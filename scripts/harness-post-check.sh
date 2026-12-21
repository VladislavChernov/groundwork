#!/bin/sh
# Post-check for a fixture project prepared by scripts/bootstrap-fixture.sh.
# Prints factual check results and a human report; it is not an install manifest.
set -eu

usage() {
  echo "usage: harness-post-check.sh --target <project> --source <archive-root> --selection minimal|extended --adapter opencode|neutral" >&2
}

target_arg=""
source_arg=""
selection=""
adapter=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    --target)
      [ "$#" -ge 2 ] || { usage; exit 2; }
      target_arg=$2
      shift 2
      ;;
    --source)
      [ "$#" -ge 2 ] || { usage; exit 2; }
      source_arg=$2
      shift 2
      ;;
    --selection)
      [ "$#" -ge 2 ] || { usage; exit 2; }
      selection=$2
      shift 2
      ;;
    --adapter)
      [ "$#" -ge 2 ] || { usage; exit 2; }
      adapter=$2
      shift 2
      ;;
    --help|-h)
      usage
      exit 0
      ;;
    *)
      echo "harness-post-check: unknown argument $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done
if [ -z "$target_arg" ] || [ -z "$source_arg" ] || [ -z "$selection" ] || [ -z "$adapter" ]; then
  usage >&2
  exit 2
fi
case "$selection" in minimal|extended) ;; *) echo "harness-post-check: unsupported selection $selection" >&2; exit 2 ;; esac
case "$adapter" in opencode|neutral) ;; *) echo "harness-post-check: unsupported adapter $adapter" >&2; exit 2 ;; esac
if [ ! -d "$target_arg" ] || [ ! -d "$source_arg" ]; then
  echo "harness-post-check: target and source directories must exist" >&2
  exit 2
fi

script_dir=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/.." && pwd)
source_root=$(CDPATH= cd -- "$source_arg" && pwd)
target_root=$(CDPATH= cd -- "$target_arg" && pwd)

work=$(mktemp -d "${TMPDIR:-/tmp}/groundwork-post-check.XXXXXX")
cleanup() {
  rm -rf "$work"
}
trap cleanup 0 1 2 3 15

failures=0
ok() {
  echo "ok: $1"
}
fail() {
  echo "fail: $1" >&2
  failures=$((failures + 1))
}

check_cmp() {
  label=$1
  expected=$2
  actual=$3
  if [ -f "$actual" ] && [ -f "$expected" ] && cmp -s "$expected" "$actual"; then
    ok "$label matches $expected"
  else
    fail "$label missing or differs from expected catalog file"
  fi
}

check_exists() {
  if [ -e "$1" ]; then
    ok "$2 exists"
  else
    fail "$2 is missing: $1"
  fi
}

case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*)
    host_os=windows
    exe_ext=".exe"
    ;;
  *)
    host_os=unix
    exe_ext=""
    ;;
esac

echo "report: post-check target=$target_root selection=$selection adapter=$adapter"

# 1. Core managed block in AGENTS.md.
agents="$target_root/AGENTS.md"
if [ -f "$agents" ]; then
  start_count=$(grep -c -x -F '<!-- harness:start -->' "$agents" || true)
  end_count=$(grep -c -x -F '<!-- harness:end -->' "$agents" || true)
  if [ "$start_count" -eq 1 ] && [ "$end_count" -eq 1 ]; then
    start_line=$(grep -n -x -F '<!-- harness:start -->' "$agents" | cut -d: -f1)
    end_line=$(grep -n -x -F '<!-- harness:end -->' "$agents" | cut -d: -f1)
    if [ "$start_line" -lt "$end_line" ]; then
      awk '
        /^<!-- harness:start -->$/ { inside = 1; next }
        /^<!-- harness:end -->$/ { inside = 0; next }
        inside { print }
      ' "$agents" > "$work/block-body"
      if cmp -s "$work/block-body" "$source_root/harness/core-rules/rules.md"; then
        ok "AGENTS.md managed block matches core-rules/rules.md"
      else
        fail "AGENTS.md managed block content differs from core-rules/rules.md"
      fi
    else
      fail "AGENTS.md managed block markers are in the wrong order"
    fi
  else
    fail "AGENTS.md must contain exactly one harness:start and one harness:end marker"
  fi
else
  fail "AGENTS.md is missing"
fi

# 2. Adapter files.
if [ "$adapter" = "neutral" ]; then
  check_cmp "neutral baseline" \
    "$source_root/harness/adapters/neutral/neutral-baseline.md" \
    "$target_root/docs/harness/neutral-baseline.md"
  if [ -e "$target_root/.opencode/commands/ci-watch.md" ]; then
    fail "neutral adapter must not install OpenCode commands"
  else
    ok "neutral adapter did not install OpenCode command files"
  fi
else
  check_cmp "OpenCode ci-watch command" \
    "$source_root/harness/adapters/opencode/commands/ci-watch.md" \
    "$target_root/.opencode/commands/ci-watch.md"
  check_cmp "OpenCode review-change command" \
    "$source_root/harness/adapters/opencode/commands/review-change.md" \
    "$target_root/.opencode/commands/review-change.md"
  check_cmp "OpenCode gate-reviewer agent" \
    "$source_root/harness/adapters/opencode/agents/gate-reviewer.md" \
    "$target_root/.opencode/agents/gate-reviewer.md"
fi

if [ "$adapter" = "opencode" ]; then
  skill_base="$target_root/.opencode/skills"
else
  skill_base="$target_root/docs/harness/skills"
fi

groundwork_bin=""
if [ "$selection" = "minimal" ]; then
  if [ -e "$target_root/.groundwork/ci-watch.json" ] || [ -e "$target_root/.groundwork/profile.template.json" ]; then
    fail "minimal selection installed optional configuration files"
  else
    ok "minimal selection did not install optional modules"
  fi
else
  check_cmp "docs-links skill" \
    "$source_root/harness/docs-links/SKILL.md" \
    "$skill_base/docs-links/SKILL.md"
  check_cmp "docs-links profile template" \
    "$source_root/harness/docs-links/templates/profile.json" \
    "$target_root/.groundwork/profile.template.json"
  if [ -f "$target_root/.groundwork/profile.template.json" ] \
    && grep -q '"status": "draft"' "$target_root/.groundwork/profile.template.json" \
    && grep -q '"approval": null' "$target_root/.groundwork/profile.template.json"; then
    ok "docs-links template stays draft with null approval"
  else
    fail "docs-links template must be a draft with approval null"
  fi

  check_cmp "ci-watcher skill" \
    "$source_root/harness/ci-watcher/SKILL.md" \
    "$skill_base/ci-watcher/SKILL.md"
  config="$target_root/.groundwork/ci-watch.json"
  if [ -f "$config" ]; then
    config_ok=0
    if command -v go >/dev/null 2>&1 && [ -f "$repo_root/go.mod" ]; then
      target_for_go=$(cd "$target_root" && (pwd -W 2>/dev/null || pwd))
      if (cd "$repo_root" && go run ./tools/harness-validate \
        --root "$target_for_go" \
        --ci-watch-config .groundwork/ci-watch.json >/dev/null); then
        config_ok=1
      fi
    else
      if grep -q '"schema_version": "groundwork-ci-watch-config-v1"' "$config" \
        && grep -q '"provider": "github-actions"' "$config" \
        && grep -q '"repository":' "$config" \
        && grep -q '"workflow":' "$config" \
        && grep -q '"required_jobs":' "$config" \
        && grep -q '"report_dir":' "$config"; then
        config_ok=1
      fi
    fi
    if [ "$config_ok" -eq 1 ]; then
      ok "ci-watch config is valid and mirrors workflow jobs"
    else
      fail "ci-watch config is invalid or does not mirror workflow jobs"
    fi
  else
    fail "ci-watch config is missing"
  fi

  hook="$target_root/.githooks/pre-push"
  check_cmp "POSIX pre-push hook" \
    "$source_root/harness/ci-watcher/hooks/pre-push" \
    "$hook"
  if [ -f "$hook" ]; then
    if sh -n "$hook"; then
      ok "pre-push hook passes sh -n"
    else
      fail "pre-push hook fails sh -n"
    fi
    if [ "$host_os" = "unix" ] && [ ! -x "$hook" ]; then
      fail "pre-push hook is not executable"
    else
      ok "pre-push hook is executable"
    fi
    hook_status=0
    GROUNDWORK_CI_WATCH=never sh "$hook" origin example </dev/null >/dev/null 2>&1 || hook_status=$?
    if [ "$hook_status" -eq 0 ]; then
      ok "pre-push hook honours GROUNDWORK_CI_WATCH=never"
    else
      fail "pre-push hook failed with GROUNDWORK_CI_WATCH=never (exit $hook_status)"
    fi
  fi

  check_cmp "sdd skill" \
    "$source_root/harness/sdd/SKILL.md" \
    "$skill_base/sdd/SKILL.md"
  check_cmp "go-cli preset" \
    "$source_root/harness/presets/go-cli.md" \
    "$target_root/docs/harness/presets/go-cli.md"
  check_cmp "openspec-workflow preset" \
    "$source_root/harness/presets/openspec-workflow.md" \
    "$target_root/docs/harness/presets/openspec-workflow.md"

  if [ "$adapter" = "opencode" ]; then
    check_cmp "review-gate skill" \
      "$source_root/harness/review-gate/SKILL.md" \
      "$target_root/.opencode/skills/review-gate/SKILL.md"
    check_cmp "review-gate checklist" \
      "$source_root/harness/review-gate/references/checklist.md" \
      "$target_root/.opencode/skills/review-gate/references/checklist.md"
    check_cmp "review-gate report contract" \
      "$source_root/harness/review-gate/references/report-contract.md" \
      "$target_root/.opencode/skills/review-gate/references/report-contract.md"
    check_cmp "review-gate registry template" \
      "$source_root/harness/review-gate/references/review-registry-template.md" \
      "$target_root/.opencode/skills/review-gate/references/review-registry-template.md"
  fi

  exe="$target_root/.groundwork/bin/groundwork$exe_ext"
  watch="$target_root/.groundwork/bin/groundwork-ci-watch$exe_ext"
  if [ -f "$exe" ]; then
    if [ "$host_os" = "unix" ] && [ ! -x "$exe" ]; then
      fail "groundwork binary is not executable"
    else
      ok "groundwork binary is present"
    fi
    expected_version=$(sed -n 's/^[[:space:]]*"harness_version":[[:space:]]*"\([^"]*\)".*/\1/p' \
      "$source_root/harness/manifest.json" | head -n 1)
    if [ -n "$expected_version" ]; then
      got_version=$("$exe" version 2>&1) || got_version=""
      if [ "$got_version" = "groundwork $expected_version" ]; then
        ok "groundwork version reports $got_version"
      else
        fail "groundwork version = '$got_version', want 'groundwork $expected_version'"
      fi
    else
      fail "could not read harness_version from source manifest"
    fi
    if "$exe" help >/dev/null 2>&1; then
      ok "groundwork help exits successfully"
    else
      fail "groundwork help failed"
    fi
    links_status=0
    links_out=$("$exe" docs.links \
      --profile "$target_root/.groundwork/profile.template.json" \
      --root "$target_root" 2>&1) || links_status=$?
    if [ "$links_status" -eq 2 ] && printf '%s\n' "$links_out" | grep -q 'profile_not_approved'; then
      ok "groundwork docs.links explains draft profile_not_approved (exit 2)"
    else
      fail "groundwork docs.links draft template check failed (exit $links_status)"
    fi
    groundwork_bin="$exe"
  else
    fail "groundwork binary is missing: $exe"
  fi

  if [ -f "$watch" ]; then
    if [ "$host_os" = "unix" ] && [ ! -x "$watch" ]; then
      fail "groundwork-ci-watch binary is not executable"
    else
      ok "groundwork-ci-watch binary is present"
    fi
    if "$watch" --help >/dev/null 2>&1; then
      ok "groundwork-ci-watch --help exits successfully"
    else
      fail "groundwork-ci-watch --help failed"
    fi
  else
    fail "groundwork-ci-watch binary is missing: $watch"
  fi

  if [ -f "$target_root/.groundwork/profile.json" ]; then
    fail "fixture must not self-approve or pre-create profile.json"
  fi

  if git -C "$target_root" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    hooks_path=$(git -C "$target_root" config --get core.hooksPath 2>/dev/null || true)
    if [ "$hooks_path" = ".githooks" ]; then
      ok "git core.hooksPath points to .githooks"
    elif [ -z "$hooks_path" ]; then
      fail "git core.hooksPath is empty; hook is not connected"
    else
      echo "note: git core.hooksPath is $hooks_path (foreign value preserved; connect the hook manually)"
    fi
  else
    echo "note: target is not a git repository; core.hooksPath was not changed"
  fi
fi

if [ "$selection" = "extended" ]; then
  echo "manual: docs-links profile approval is a human action; record approval bindings yourself"
  echo "manual: configure GitHub credentials/token for ci-watcher; tokens are never printed"
fi
if [ "$adapter" = "neutral" ]; then
  echo "note: neutral adapter provides baseline instructions and direct CLI runs only; slash commands, automatic skill loading and gate-reviewer permissions require the OpenCode adapter"
else
  echo "note: OpenCode adapter files were installed; slash commands still require an explicit user request"
fi
if [ -n "$groundwork_bin" ]; then
  echo "note: groundwork binary used for post-check: $groundwork_bin"
fi

if [ "$failures" -ne 0 ]; then
  echo "report: informational only; not an install manifest and not lifecycle state"
  echo "post-check: failed ($failures checks failed)" >&2
  exit 1
fi
echo "report: informational only; not an install manifest and not lifecycle state"
echo "post-check: passed"
