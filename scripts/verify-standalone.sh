#!/bin/sh
# Verify that both binaries work from an extracted archive with no installed
# harness or BOOTSTRAP.md next to them (standalone use).
set -eu

if [ "$#" -lt 2 ] || [ "$#" -gt 3 ]; then
  echo "usage: scripts/verify-standalone.sh <extracted-archive-root> <version> [os]" >&2
  exit 2
fi

root_arg=$1
version=$2
os=${3:-}

root=$(CDPATH= cd -- "$root_arg" && pwd)
if [ -z "$os" ]; then
  case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*) os=windows ;;
    Darwin) os=darwin ;;
    Linux) os=linux ;;
    *)
      echo "verify-standalone: unsupported host OS $(uname -s)" >&2
      exit 1
      ;;
  esac
fi

ext=""
if [ "$os" = "windows" ]; then
  ext=".exe"
fi

exe="$root/groundwork$ext"
watch="$root/groundwork-ci-watch$ext"
if [ ! -x "$exe" ] && [ ! -f "$exe" ]; then
  echo "verify-standalone: missing $exe" >&2
  exit 1
fi
if [ ! -x "$watch" ] && [ ! -f "$watch" ]; then
  echo "verify-standalone: missing $watch" >&2
  exit 1
fi

work=$(mktemp -d "${TMPDIR:-/tmp}/groundwork-standalone.XXXXXX")
cleanup() {
  rm -rf "$work"
}
trap cleanup 0 1 2 3 15

isolated="$work/isolated"
mkdir -p "$isolated"
cp "$exe" "$isolated/groundwork$ext"
cp "$watch" "$isolated/groundwork-ci-watch$ext"
if [ "$os" != "windows" ]; then
  chmod 755 "$isolated/groundwork$ext" "$isolated/groundwork-ci-watch$ext"
fi

if [ -e "$isolated/BOOTSTRAP.md" ] || [ -e "$isolated/harness" ]; then
  echo "verify-standalone: isolated directory unexpectedly contains harness files" >&2
  exit 1
fi

got_version=$(cd "$isolated" && "./groundwork$ext" version)
if [ "$got_version" != "groundwork $version" ]; then
  echo "verify-standalone: groundwork version = '$got_version', want 'groundwork $version'" >&2
  exit 1
fi

help_out=$(cd "$isolated" && "./groundwork$ext" help)
for word in docs.links self-check version; do
  if ! printf '%s\n' "$help_out" | grep -q "$word"; then
    echo "verify-standalone: groundwork help is missing $word" >&2
    exit 1
  fi
done

watch_help=$(cd "$isolated" && "./groundwork-ci-watch$ext" --help)
if ! printf '%s\n' "$watch_help" | grep -q 'Usage:'; then
  echo "verify-standalone: groundwork-ci-watch --help did not print usage" >&2
  exit 1
fi

cat > "$isolated/profile.json" <<'JSON'
{
  "schema_version": "groundwork-profile-v1",
  "metadata": {
    "id": "standalone-check",
    "name": "Standalone draft check",
    "profile_version": "0.1.0",
    "description": "Draft profile used to verify docs.links without installed harness."
  },
  "status": "draft",
  "approval": null,
  "root": {
    "configured_path": ".",
    "discovery": null
  },
  "source_scope": {
    "include_selectors": [
      "docs/**/*.md"
    ],
    "exclude_selectors": []
  },
  "families": []
}
JSON

status=0
links_out=$(cd "$isolated" && "./groundwork$ext" docs.links --profile profile.json --root . 2>&1) || status=$?
if [ "$status" -ne 2 ]; then
  echo "verify-standalone: docs.links draft profile exit = $status, want 2" >&2
  printf '%s\n' "$links_out" >&2
  exit 1
fi
if ! printf '%s\n' "$links_out" | grep -q 'profile_not_approved'; then
  echo "verify-standalone: docs.links draft profile did not report profile_not_approved" >&2
  printf '%s\n' "$links_out" >&2
  exit 1
fi

status=0
missing_out=$(cd "$isolated" && "./groundwork$ext" docs.links --profile missing.json --root . 2>&1) || status=$?
if [ "$status" -ne 2 ]; then
  echo "verify-standalone: docs.links missing profile exit = $status, want 2" >&2
  exit 1
fi
if ! printf '%s\n' "$missing_out" | grep -q 'input_unreadable'; then
  echo "verify-standalone: docs.links missing profile did not report input_unreadable" >&2
  printf '%s\n' "$missing_out" >&2
  exit 1
fi

echo "verify-standalone: $os binaries work without installed harness"
