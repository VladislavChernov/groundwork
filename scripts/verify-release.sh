#!/bin/sh
# Validate release archives, manifest contents, exclusions, checksums and
# standalone binaries. Intended for the Ubuntu release-verify CI job.
set -eu

usage() {
  echo "usage: scripts/verify-release.sh <dist-dir> <version> [commit]" >&2
}

if [ "$#" -lt 2 ] || [ "$#" -gt 3 ]; then
  usage
  exit 2
fi

script_dir=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/.." && pwd)

dist_arg=$1
version=$2
commit=${3:-}

version_file=$(tr -d '\r\n' < "$repo_root/VERSION")
if [ "$version" != "$version_file" ]; then
  echo "verify-release: version $version does not match VERSION $version_file" >&2
  exit 1
fi

dist_dir=$(CDPATH= cd -- "$dist_arg" && pwd)
sums="$dist_dir/SHA256SUMS"
if [ ! -f "$sums" ]; then
  echo "verify-release: missing SHA256SUMS" >&2
  exit 1
fi

targets="linux/amd64 linux/arm64 windows/amd64 windows/arm64 darwin/amd64 darwin/arm64"
expected_archives=""
for target in $targets; do
  os=${target%/*}
  arch=${target#*/}
  if [ "$os" = "windows" ]; then
    name="groundwork-$version-$os-$arch.zip"
  else
    name="groundwork-$version-$os-$arch.tar.gz"
  fi
  expected_archives="$expected_archives $name"
  if [ ! -f "$dist_dir/$name" ]; then
    echo "verify-release: missing archive $name" >&2
    exit 1
  fi
  count=$(awk -v name="$name" '$2 == name { count++ } END { print count + 0 }' "$sums")
  if [ "$count" -ne 1 ]; then
    echo "verify-release: SHA256SUMS must contain exactly one entry for $name (got $count)" >&2
    exit 1
  fi
done

lines=$(wc -l < "$sums" | tr -d ' \r\n')
if [ "$lines" != "6" ]; then
  echo "verify-release: SHA256SUMS must contain exactly 6 lines, got $lines" >&2
  exit 1
fi
if awk 'NF != 2 || length($1) != 64 || $1 !~ /^[0-9a-f]+$/ { bad = 1 } END { exit bad }' "$sums"; then
  :
else
  echo "verify-release: SHA256SUMS has an invalid line" >&2
  exit 1
fi
for name in $expected_archives; do
  actual=$(awk -v name="$name" '$2 == name { count++ } END { print count + 0 }' "$sums")
  if [ "$actual" -ne 1 ]; then
    echo "verify-release: unexpected or duplicate checksum entry for $name" >&2
    exit 1
  fi
done

for entry_path in "$dist_dir"/*; do
  [ -e "$entry_path" ] || continue
  entry=${entry_path##*/}
  case " $expected_archives SHA256SUMS " in
    *" $entry "*) ;;
    *)
      echo "verify-release: unexpected file in dist: $entry" >&2
      exit 1
      ;;
  esac
done

if command -v sha256sum >/dev/null 2>&1; then
  (cd "$dist_dir" && sha256sum -c SHA256SUMS >/dev/null)
else
  (cd "$dist_dir" && shasum -a 256 -c SHA256SUMS >/dev/null)
fi
echo "ok: SHA256SUMS covers 6 archives"

host_os=$(uname -s)
host_arch=$(uname -m)
case "$host_os" in
  Linux) host_os=linux ;;
  Darwin) host_os=darwin ;;
  MINGW*|MSYS*|CYGWIN*) host_os=windows ;;
  *) host_os=unknown ;;
esac
case "$host_arch" in
  x86_64|amd64) host_arch=amd64 ;;
  arm64|aarch64) host_arch=arm64 ;;
  *) host_arch=unknown ;;
esac

work_root=$(mktemp -d "${TMPDIR:-/tmp}/groundwork-verify-release.XXXXXX")
cleanup() {
  rm -rf "$work_root"
}
trap cleanup 0 1 2 3 15

for target in $targets; do
  os=${target%/*}
  arch=${target#*/}
  if [ "$os" = "windows" ]; then
    archive="$dist_dir/groundwork-$version-$os-$arch.zip"
    ext=".exe"
  else
    archive="$dist_dir/groundwork-$version-$os-$arch.tar.gz"
    ext=""
  fi
  extract="$work_root/$os-$arch"
  mkdir -p "$extract"
  if [ "$os" = "windows" ]; then
    if command -v unzip >/dev/null 2>&1; then
      unzip -q "$archive" -d "$extract"
    else
      tar -xf "$archive" -C "$extract"
    fi
  else
    tar -xzf "$archive" -C "$extract"
  fi

  for required in BOOTSTRAP.md README.md LICENSE.md harness/manifest.json \
    harness/README.md docs groundwork$ext groundwork-ci-watch$ext
  do
    if [ ! -e "$extract/$required" ]; then
      echo "verify-release: $archive is missing $required" >&2
      exit 1
    fi
  done

  for forbidden in review .git scripts tools openspec .github .githooks .opencode \
    .groundwork CHANGELOG.md VERSION REVIEW_REPORT.md
  do
    if [ -e "$extract/$forbidden" ]; then
      echo "verify-release: $archive must not contain $forbidden" >&2
      exit 1
    fi
  done

  bad=$(find "$extract" \( -name '*.ps1' -o -name '*.psm1' -o -name '*.psd1' \
    -o -name '*.tmp' -o -name '*.log' -o -name '.DS_Store' -o -name 'REVIEW_REPORT.md' \) -print)
  if [ -n "$bad" ]; then
    echo "verify-release: $archive contains forbidden files: $bad" >&2
    exit 1
  fi

  if grep -R -n -E '[A-Za-z]:\\' \
    "$extract/BOOTSTRAP.md" "$extract/README.md" "$extract/harness" "$extract/docs" \
    | grep -q .; then
    echo "verify-release: $archive contains absolute Windows machine paths" >&2
    grep -R -n -E '[A-Za-z]:\\' \
      "$extract/BOOTSTRAP.md" "$extract/README.md" "$extract/harness" "$extract/docs" >&2 || true
    exit 1
  fi

  if [ "$os" = "windows" ]; then
    if [ ! -s "$extract/groundwork.exe" ] || [ ! -s "$extract/groundwork-ci-watch.exe" ]; then
      echo "verify-release: $archive has empty Windows binaries" >&2
      exit 1
    fi
  else
    if [ ! -x "$extract/groundwork" ] || [ ! -x "$extract/groundwork-ci-watch" ]; then
      echo "verify-release: $archive Unix binaries must be executable" >&2
      exit 1
    fi
  fi
  if [ ! -x "$extract/harness/ci-watcher/hooks/pre-push" ]; then
    echo "verify-release: $archive pre-push hook must be executable" >&2
    exit 1
  fi

  if [ -n "$commit" ]; then
    (cd "$repo_root" && go run ./tools/harness-validate \
      --root "$extract" \
      --version "$version" \
      --commit "$commit" \
      --bootstrap BOOTSTRAP.md \
      harness/manifest.json)
  else
    (cd "$repo_root" && go run ./tools/harness-validate \
      --root "$extract" \
      --version "$version" \
      --bootstrap BOOTSTRAP.md \
      harness/manifest.json)
  fi

  if [ "$os" = "$host_os" ] && [ "$arch" = "$host_arch" ]; then
    sh "$script_dir/verify-standalone.sh" "$extract" "$version" "$os"
  fi
  echo "ok: $archive"
done

echo "verify-release: all 6 archives verified"
