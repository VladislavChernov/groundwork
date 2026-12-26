#!/bin/sh
# Build six release archives (two native binaries per target) and SHA256SUMS.
set -eu

usage() {
  echo "usage: scripts/build-release.sh <dist-dir> <binaries-dir> <version> <commit>" >&2
}

if [ "$#" -ne 4 ]; then
  usage
  exit 2
fi

script_dir=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/.." && pwd)

dist_arg=$1
binaries_arg=$2
version=$3
commit=$4

[ -n "$version" ] || { echo "build-release: version must not be empty" >&2; exit 2; }
[ -n "$commit" ] || { echo "build-release: commit must not be empty" >&2; exit 2; }

version_file=$(tr -d '\r\n' < "$repo_root/VERSION")
if [ "$version" != "$version_file" ]; then
  echo "build-release: version $version does not match VERSION $version_file" >&2
  exit 2
fi

mkdir -p "$dist_arg" "$binaries_arg"
dist_dir=$(CDPATH= cd -- "$dist_arg" && pwd)
binaries_dir=$(CDPATH= cd -- "$binaries_arg" && pwd)

command -v go >/dev/null 2>&1 || {
  echo "build-release: go is required to stamp harness/manifest.json" >&2
  exit 2
}
command -v zip >/dev/null 2>&1 || {
  echo "build-release: zip is required for Windows archives" >&2
  exit 2
}
command -v tar >/dev/null 2>&1 || {
  echo "build-release: tar is required for Unix archives" >&2
  exit 2
}

targets="linux/amd64 linux/arm64 windows/amd64 windows/arm64 darwin/amd64 darwin/arm64"

stage_root="$dist_dir/.stage-$$"
archive_stage="$stage_root/archives"
backup_stage="$stage_root/backup"
publishing=0
rollback_outputs() {
  for archive in "$dist_dir"/groundwork-*.tar.gz "$dist_dir"/groundwork-*.zip; do
    if [ -e "$archive" ] || [ -L "$archive" ]; then
      rm -f "$archive" || true
    fi
  done
  for archive in "$backup_stage"/groundwork-*.tar.gz "$backup_stage"/groundwork-*.zip; do
    if [ -e "$archive" ] || [ -L "$archive" ]; then
      mv -f "$archive" "$dist_dir/" || true
    fi
  done
  rm -f "$dist_dir/SHA256SUMS" || true
  if [ -f "$backup_stage/SHA256SUMS" ]; then
    mv -f "$backup_stage/SHA256SUMS" "$dist_dir/SHA256SUMS" || true
  fi
}
cleanup() {
  result=$?
  trap - 0 1 2 3 15
  if [ "$publishing" -eq 1 ]; then
    rollback_outputs
  fi
  rm -rf "$stage_root"
  exit "$result"
}
trap cleanup 0
trap 'exit 1' 1 2 3 15
mkdir -p "$archive_stage" "$backup_stage"

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  else
    echo "build-release: sha256sum or shasum is required" >&2
    return 1
  fi
}

for target in $targets; do
  os=${target%/*}
  arch=${target#*/}
  stage="$stage_root/$os-$arch"
  ext=""
  if [ "$os" = "windows" ]; then
    ext=".exe"
  fi
  archive_name="groundwork-$version-$os-$arch"
  if [ "$os" = "windows" ]; then
    archive_file="$archive_stage/$archive_name.zip"
  else
    archive_file="$archive_stage/$archive_name.tar.gz"
  fi

  exe_name="groundwork$ext"
  watch_name="groundwork-ci-watch$ext"
  built_exe="$binaries_dir/groundwork-$os-$arch$ext"
  built_watch="$binaries_dir/groundwork-ci-watch-$os-$arch$ext"

  for built in "$built_exe" "$built_watch"; do
    if [ ! -f "$built" ] || [ ! -s "$built" ]; then
      echo "build-release: missing built binary $built" >&2
      exit 1
    fi
  done

  mkdir -p "$stage"
  cp "$repo_root/BOOTSTRAP.md" "$stage/BOOTSTRAP.md"
  cp "$repo_root/README.md" "$stage/README.md"
  cp "$repo_root/LICENSE.md" "$stage/LICENSE.md"
  cp -R "$repo_root/harness" "$stage/harness"
  cp -R "$repo_root/docs" "$stage/docs"
  cp "$built_exe" "$stage/$exe_name"
  cp "$built_watch" "$stage/$watch_name"
  if [ "$os" != "windows" ]; then
    chmod 755 "$stage/$exe_name" "$stage/$watch_name"
  fi
  chmod 755 "$stage/harness/ci-watcher/hooks/pre-push"

  (cd "$repo_root" && go run ./tools/harness-validate \
    --root "$stage" \
    --stamp \
    --version "$version" \
    --commit "$commit" \
    harness/manifest.json)

  if [ "$os" = "windows" ]; then
    (cd "$stage" && zip -q -r "$archive_file" \
      BOOTSTRAP.md README.md LICENSE.md harness docs "$exe_name" "$watch_name")
  else
    (cd "$stage" && tar -czf "$archive_file" \
      BOOTSTRAP.md README.md LICENSE.md harness docs "$exe_name" "$watch_name")
  fi
  echo "built $archive_name"
done

sums="$archive_stage/SHA256SUMS"
: > "$sums"
for target in $targets; do
  os=${target%/*}
  arch=${target#*/}
  archive_name="groundwork-$version-$os-$arch"
  if [ "$os" = "windows" ]; then
    archive_name="$archive_name.zip"
  else
    archive_name="$archive_name.tar.gz"
  fi
  hash=$(sha256_file "$archive_stage/$archive_name")
  printf '%s  %s\n' "$hash" "$archive_name" >> "$sums"
done

# Back up the existing distribution archives and checksum manifest. The prior
# distribution stays in place until every new archive and checksum is ready.
for archive in "$dist_dir"/groundwork-*.tar.gz "$dist_dir"/groundwork-*.zip; do
  if [ -e "$archive" ] || [ -L "$archive" ]; then
    cp -Pp "$archive" "$backup_stage/"
  fi
done
if [ -e "$dist_dir/SHA256SUMS" ]; then
  cp -p "$dist_dir/SHA256SUMS" "$backup_stage/SHA256SUMS"
fi

publishing=1
rm -f "$dist_dir"/groundwork-*.tar.gz "$dist_dir"/groundwork-*.zip "$dist_dir/SHA256SUMS"
for target in $targets; do
  os=${target%/*}
  arch=${target#*/}
  archive_name="groundwork-$version-$os-$arch"
  if [ "$os" = "windows" ]; then
    archive_name="$archive_name.zip"
  else
    archive_name="$archive_name.tar.gz"
  fi
  mv -f "$archive_stage/$archive_name" "$dist_dir/$archive_name"
done
mv -f "$sums" "$dist_dir/SHA256SUMS"
publishing=0

echo "wrote $dist_dir/SHA256SUMS"
