#!/bin/sh
# Deterministic fixture implementation of the BOOTSTRAP.md install flow:
# plan/dry-run, managed-block conflicts, merge/refuse choices, idempotency and
# git core.hooksPath handling. This is a test helper, not a shipped installer.
set -eu

usage() {
  cat <<'EOF'
usage: scripts/bootstrap-fixture.sh --source <archive-root> --target <project> \
  --selection minimal|extended --adapter opencode|neutral \
  [--on-conflict refuse|managed|merge] [--dry-run]
EOF
}

source_arg=""
target_arg=""
selection=""
adapter=""
on_conflict="refuse"
dry_run=0

while [ "$#" -gt 0 ]; do
  case "$1" in
    --source)
      [ "$#" -ge 2 ] || { usage >&2; exit 2; }
      source_arg=$2
      shift 2
      ;;
    --target)
      [ "$#" -ge 2 ] || { usage >&2; exit 2; }
      target_arg=$2
      shift 2
      ;;
    --selection)
      [ "$#" -ge 2 ] || { usage >&2; exit 2; }
      selection=$2
      shift 2
      ;;
    --adapter)
      [ "$#" -ge 2 ] || { usage >&2; exit 2; }
      adapter=$2
      shift 2
      ;;
    --on-conflict)
      [ "$#" -ge 2 ] || { usage >&2; exit 2; }
      on_conflict=$2
      shift 2
      ;;
    --dry-run)
      dry_run=1
      shift
      ;;
    --help|-h)
      usage
      exit 0
      ;;
    *)
      echo "bootstrap-fixture: unknown argument $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

if [ -z "$source_arg" ] || [ -z "$target_arg" ] || [ -z "$selection" ] || [ -z "$adapter" ]; then
  usage >&2
  exit 2
fi
case "$selection" in minimal|extended) ;; *) echo "bootstrap-fixture: unsupported selection $selection" >&2; exit 2 ;; esac
case "$adapter" in opencode|neutral) ;; *) echo "bootstrap-fixture: unsupported adapter $adapter" >&2; exit 2 ;; esac
case "$on_conflict" in refuse|managed|merge) ;; *) echo "bootstrap-fixture: unsupported on-conflict $on_conflict" >&2; exit 2 ;; esac

command -v git >/dev/null 2>&1 || {
  echo "bootstrap-fixture: preflight failed: git is required" >&2
  exit 2
}
command -v sh >/dev/null 2>&1 || {
  echo "bootstrap-fixture: preflight failed: POSIX sh is required" >&2
  exit 2
}

if [ ! -d "$source_arg" ]; then
  echo "bootstrap-fixture: source directory not found: $source_arg" >&2
  exit 2
fi
if [ ! -d "$target_arg" ]; then
  echo "bootstrap-fixture: target project directory not found: $target_arg" >&2
  exit 2
fi
source_root=$(CDPATH= cd -- "$source_arg" && pwd)
target_root=$(CDPATH= cd -- "$target_arg" && pwd)

work=$(mktemp -d "${TMPDIR:-/tmp}/groundwork-bootstrap.XXXXXX")
cleanup() {
  rm -rf "$work"
}
trap cleanup 0 1 2 3 15

actions="$work/actions"
: > "$actions"
add_action() {
  printf '%s|%s|%s|%s\n' "$1" "$2" "$3" "$4" >> "$actions"
}

require_source_file() {
  if [ ! -f "$source_root/$1" ]; then
    echo "bootstrap-fixture: source is missing harness file $1" >&2
    exit 2
  fi
}

cat > "$work/ci-watch.json" <<'JSON'
{
  "schema_version": "groundwork-ci-watch-config-v1",
  "provider": "github-actions",
  "repository": "example/demo",
  "workflow": "verify",
  "required_jobs": [
    "build",
    "test"
  ],
  "event": "pull_request",
  "poll_seconds": 20,
  "discovery_timeout_minutes": 60,
  "jobs_timeout_minutes": 60,
  "wait_for_head_seconds": 300,
  "report_dir": ".git/ci-watch",
  "logs_dir": ""
}
JSON

rules_rel="harness/core-rules/rules.md"
require_source_file "$rules_rel"
cat "$source_root/$rules_rel" > "$work/rules-body"
{
  printf '<!-- harness:start -->\n'
  cat "$work/rules-body"
  printf '<!-- harness:end -->\n'
} > "$work/rules-block"

add_action "core-rules" "block" "$source_root/$rules_rel" "AGENTS.md"

if [ "$adapter" = "neutral" ]; then
  require_source_file "harness/adapters/neutral/neutral-baseline.md"
  add_action "adapters/neutral" "copy" \
    "$source_root/harness/adapters/neutral/neutral-baseline.md" \
    "docs/harness/neutral-baseline.md"
else
  require_source_file "harness/adapters/opencode/commands/ci-watch.md"
  require_source_file "harness/adapters/opencode/commands/review-change.md"
  require_source_file "harness/adapters/opencode/agents/gate-reviewer.md"
  add_action "adapters/opencode" "copy" \
    "$source_root/harness/adapters/opencode/commands/ci-watch.md" \
    ".opencode/commands/ci-watch.md"
  add_action "adapters/opencode" "copy" \
    "$source_root/harness/adapters/opencode/commands/review-change.md" \
    ".opencode/commands/review-change.md"
  add_action "adapters/opencode" "copy" \
    "$source_root/harness/adapters/opencode/agents/gate-reviewer.md" \
    ".opencode/agents/gate-reviewer.md"
fi

if [ "$adapter" = "opencode" ]; then
  skill_base=".opencode/skills"
else
  skill_base="docs/harness/skills"
fi

if [ "$selection" = "extended" ]; then
  require_source_file "harness/docs-links/SKILL.md"
  require_source_file "harness/docs-links/templates/profile.json"
  add_action "docs-links" "copy" \
    "$source_root/harness/docs-links/SKILL.md" \
    "$skill_base/docs-links/SKILL.md"
  add_action "docs-links" "json" \
    "$source_root/harness/docs-links/templates/profile.json" \
    ".groundwork/profile.template.json"

  require_source_file "harness/ci-watcher/SKILL.md"
  require_source_file "harness/ci-watcher/hooks/pre-push"
  add_action "ci-watcher" "copy" \
    "$source_root/harness/ci-watcher/SKILL.md" \
    "$skill_base/ci-watcher/SKILL.md"
  add_action "ci-watcher" "json" \
    "$work/ci-watch.json" \
    ".groundwork/ci-watch.json"
  add_action "ci-watcher" "exec" \
    "$source_root/harness/ci-watcher/hooks/pre-push" \
    ".githooks/pre-push"

  require_source_file "harness/sdd/SKILL.md"
  add_action "sdd" "copy" \
    "$source_root/harness/sdd/SKILL.md" \
    "$skill_base/sdd/SKILL.md"

  require_source_file "harness/presets/go-cli.md"
  require_source_file "harness/presets/openspec-workflow.md"
  add_action "presets" "copy" \
    "$source_root/harness/presets/go-cli.md" \
    "docs/harness/presets/go-cli.md"
  add_action "presets" "copy" \
    "$source_root/harness/presets/openspec-workflow.md" \
    "docs/harness/presets/openspec-workflow.md"

  if [ "$adapter" = "opencode" ]; then
    require_source_file "harness/review-gate/SKILL.md"
    require_source_file "harness/review-gate/references/checklist.md"
    require_source_file "harness/review-gate/references/report-contract.md"
    require_source_file "harness/review-gate/references/review-registry-template.md"
    add_action "review-gate" "copy" \
      "$source_root/harness/review-gate/SKILL.md" \
      ".opencode/skills/review-gate/SKILL.md"
    add_action "review-gate" "copy" \
      "$source_root/harness/review-gate/references/checklist.md" \
      ".opencode/skills/review-gate/references/checklist.md"
    add_action "review-gate" "copy" \
      "$source_root/harness/review-gate/references/report-contract.md" \
      ".opencode/skills/review-gate/references/report-contract.md"
    add_action "review-gate" "copy" \
      "$source_root/harness/review-gate/references/review-registry-template.md" \
      ".opencode/skills/review-gate/references/review-registry-template.md"
  fi

  case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*) exe_ext=".exe" ;;
    *) exe_ext="" ;;
  esac
  exe_src=""
  watch_src=""
  if [ -f "$source_root/groundwork$exe_ext" ] && [ -s "$source_root/groundwork$exe_ext" ]; then
    exe_src="$source_root/groundwork$exe_ext"
  else
    exe_src=$(command -v "groundwork$exe_ext" 2>/dev/null || true)
  fi
  if [ -f "$source_root/groundwork-ci-watch$exe_ext" ] && [ -s "$source_root/groundwork-ci-watch$exe_ext" ]; then
    watch_src="$source_root/groundwork-ci-watch$exe_ext"
  else
    watch_src=$(command -v "groundwork-ci-watch$exe_ext" 2>/dev/null || true)
  fi
  if [ -z "$exe_src" ] || [ -z "$watch_src" ]; then
    echo "bootstrap-fixture: groundwork and groundwork-ci-watch binaries not found in source or PATH; use a release archive or put both binaries in PATH" >&2
    exit 2
  fi
  add_action "binary" "binary" "$exe_src" ".groundwork/bin/groundwork$exe_ext"
  add_action "binary" "binary" "$watch_src" ".groundwork/bin/groundwork-ci-watch$exe_ext"
fi

while IFS='|' read -r part kind src dest; do
  [ -n "$part" ] || continue
  if [ ! -f "$src" ]; then
    echo "bootstrap-fixture: source file not found: $src" >&2
    exit 2
  fi
done < "$actions"

block_state() {
  file=$1
  if [ ! -f "$file" ]; then
    echo missing
    return 0
  fi
  start_count=$(grep -c -x -F '<!-- harness:start -->' "$file" || true)
  end_count=$(grep -c -x -F '<!-- harness:end -->' "$file" || true)
  if [ "$start_count" -eq 0 ] && [ "$end_count" -eq 0 ]; then
    echo none
    return 0
  fi
  if [ "$start_count" -eq 1 ] && [ "$end_count" -eq 1 ]; then
    start_line=$(grep -n -x -F '<!-- harness:start -->' "$file" | cut -d: -f1)
    end_line=$(grep -n -x -F '<!-- harness:end -->' "$file" | cut -d: -f1)
    if [ "$start_line" -lt "$end_line" ]; then
      echo valid
    else
      echo invalid
    fi
    return 0
  fi
  echo invalid
}

block_content_matches() {
  file=$1
  awk '
    /^<!-- harness:start -->$/ { inside = 1; next }
    /^<!-- harness:end -->$/ { inside = 0; next }
    inside { print }
  ' "$file" > "$work/extracted-body"
  cmp -s "$work/extracted-body" "$work/rules-body"
}

echo "preflight: source=$source_root target=$target_root selection=$selection adapter=$adapter on_conflict=$on_conflict"
adapter_part="adapters/neutral"
if [ "$adapter" = "opencode" ]; then
  adapter_part="adapters/opencode"
fi
extra_parts=""
if [ "$selection" = "extended" ]; then
  extra_parts=",docs-links,ci-watcher,sdd,presets"
  if [ "$adapter" = "opencode" ]; then
    extra_parts="$extra_parts,review-gate"
  fi
fi
echo "preflight: parts=core-rules,$adapter_part$extra_parts"

hooks_plan=""
hooks_current=""
if [ "$selection" = "extended" ]; then
  if git -C "$target_root" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    hooks_current=$(git -C "$target_root" config --get core.hooksPath 2>/dev/null || true)
    if [ -z "$hooks_current" ]; then
      hooks_plan="set .githooks"
    elif [ "$hooks_current" = ".githooks" ]; then
      hooks_plan="unchanged .githooks"
    else
      hooks_plan="preserve $hooks_current"
    fi
  else
    hooks_plan="skip not-a-git-repository"
  fi
fi

preflight_failed=0
while IFS='|' read -r part kind src dest; do
  [ -n "$part" ] || continue
  full="$target_root/$dest"
  action="create"
  if [ -e "$full" ]; then
    if [ "$kind" = "block" ]; then
      state=$(block_state "$full")
      if [ "$state" = "valid" ] && block_content_matches "$full"; then
        action="unchanged"
      else
        action="conflict"
      fi
    elif cmp -s "$src" "$full"; then
      action="unchanged"
    else
      action="conflict"
    fi
  fi
  echo "plan: part=$part action=$action target=$dest"
  if [ "$action" = "conflict" ]; then
    case "$kind" in
      block)
        state=$(block_state "$full")
        if [ "$state" = "invalid" ]; then
          echo "conflict: $dest has malformed harness managed-block markers; fix manually" >&2
          preflight_failed=1
        else
          case "$on_conflict" in
            managed|merge) ;;
            *)
              echo "conflict: $dest differs; choose managed block, merge or refuse" >&2
              preflight_failed=1
              ;;
          esac
        fi
        ;;
      json)
        case "$on_conflict" in
          merge) ;;
          refuse)
            echo "conflict: $dest differs; choose merge or refuse" >&2
            preflight_failed=1
            ;;
          managed)
            echo "conflict: $dest is JSON and cannot use a managed comment block; choose merge or refuse" >&2
            preflight_failed=1
            ;;
        esac
        ;;
      *)
        case "$on_conflict" in
          merge)
            echo "conflict: $dest cannot be merged automatically; merge it manually or refuse" >&2
            preflight_failed=1
            ;;
          *)
            echo "conflict: $dest differs; choose merge or refuse" >&2
            preflight_failed=1
            ;;
        esac
        ;;
    esac
  fi
done < "$actions"

if [ -n "$hooks_plan" ]; then
  echo "plan: hooks-path action=$hooks_plan current=${hooks_current:-unset}"
fi

if [ "$dry_run" -eq 1 ]; then
  echo "dry-run: no files changed"
  exit 0
fi
if [ "$preflight_failed" -ne 0 ]; then
  echo "bootstrap: refused due to conflicts; no files changed" >&2
  exit 1
fi

while IFS='|' read -r part kind src dest; do
  [ -n "$part" ] || continue
  full="$target_root/$dest"
  mkdir -p "$(dirname "$full")"
  if [ ! -e "$full" ]; then
    if [ "$kind" = "block" ]; then
      {
        printf '# Project instructions\n\n'
        cat "$work/rules-block"
      } > "$full"
    else
      cp "$src" "$full"
      if [ "$kind" = "exec" ] || [ "$kind" = "binary" ]; then
        chmod 755 "$full" 2>/dev/null || true
      fi
    fi
    echo "apply: part=$part action=create target=$dest"
    continue
  fi

  if [ "$kind" = "block" ]; then
    state=$(block_state "$full")
    if [ "$state" = "valid" ] && block_content_matches "$full"; then
      echo "apply: part=$part action=unchanged target=$dest"
      continue
    fi
    if [ "$state" = "valid" ]; then
      awk -v block_file="$work/rules-block" '
        /^<!-- harness:start -->$/ {
          print
          while ((getline line_from_block < block_file) > 0) {
            if (line_from_block != "<!-- harness:start -->") {
              print line_from_block
            }
          }
          close(block_file)
          skipping = 1
          next
        }
        /^<!-- harness:end -->$/ {
          skipping = 0
          next
        }
        !skipping { print }
      ' "$full" > "$full.harness-tmp"
      mv "$full.harness-tmp" "$full"
      echo "apply: part=$part action=managed-block target=$dest"
    else
      printf '\n' >> "$full"
      cat "$work/rules-block" >> "$full"
      echo "apply: part=$part action=managed-block-append target=$dest"
    fi
    continue
  fi

  if cmp -s "$src" "$full"; then
    echo "apply: part=$part action=unchanged target=$dest"
    continue
  fi

  if [ "$kind" = "json" ]; then
    echo "merge: part=$part action=preserve-existing target=$dest"
  else
    # Non-JSON files have no safe generic merge strategy. Preflight rejects this
    # path before any writes; retain this guard if the plan/apply flow changes.
    echo "bootstrap: refusing unsupported merge for $dest" >&2
    exit 1
  fi
done < "$actions"

if [ -n "$hooks_plan" ]; then
  case "$hooks_plan" in
    "set .githooks")
      git -C "$target_root" config core.hooksPath .githooks
      echo "hooks-path: set core.hooksPath=.githooks"
      ;;
    "unchanged .githooks")
      echo "hooks-path: unchanged core.hooksPath=.githooks"
      ;;
    preserve*)
      echo "hooks-path: preserved foreign core.hooksPath=$hooks_current; connect hook manually"
      ;;
    skip*)
      echo "hooks-path: skipped (not a git repository)"
      ;;
  esac
fi

echo "bootstrap: applied selected parts"
