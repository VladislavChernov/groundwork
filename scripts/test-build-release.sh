#!/bin/sh
# Regression test: a failed release build must leave prior outputs untouched.
set -eu

script_dir=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
build_script="$script_dir/build-release.sh"
repo_root=$(CDPATH= cd -- "$script_dir/.." && pwd)
version=$(tr -d '\r\n' < "$repo_root/VERSION")
work=$(mktemp -d "${TMPDIR:-/tmp}/groundwork-test-release.XXXXXX")
cleanup() {
  rm -rf "$work"
}
trap cleanup 0 1 2 3 15

dist="$work/dist"
bin="$work/bin"
mkdir -p "$dist" "$bin"
archive="$dist/groundwork-$version-linux-amd64.tar.gz"
old_archive="$dist/groundwork-previous-version-windows-amd64.zip"
printf 'previous release archive\n' > "$archive"
printf 'older release archive\n' > "$old_archive"
printf 'previous checksum manifest\n' > "$dist/SHA256SUMS"
archive_before=$(cksum "$archive")
old_archive_before=$(cksum "$old_archive")
sums_before=$(cksum "$dist/SHA256SUMS")

status=0
sh "$build_script" "$dist" "$bin" "$version" regression-test > "$work/build.log" 2>&1 || status=$?
if [ "$status" -eq 0 ]; then
  echo "test-build-release: expected missing-binary build to fail" >&2
  exit 1
fi

[ "$(cksum "$archive")" = "$archive_before" ] || {
  echo "test-build-release: current archive changed after failed build" >&2
  exit 1
}
[ "$(cksum "$old_archive")" = "$old_archive_before" ] || {
  echo "test-build-release: older archive changed after failed build" >&2
  exit 1
}
[ "$(cksum "$dist/SHA256SUMS")" = "$sums_before" ] || {
  echo "test-build-release: SHA256SUMS changed after failed build" >&2
  exit 1
}
if find "$dist" -maxdepth 1 -name '.stage-*' -print | grep -q .; then
  echo "test-build-release: staging directory leaked after failure" >&2
  exit 1
fi
echo "test-build-release: failed build preserves prior archives and checksums"

# Inject a one-shot failure during publication and verify rollback restores the
# complete previous distribution rather than leaving a mixed release.
publish="$work/publish"
publish_dist="$publish/dist"
publish_bin="$publish/bin"
fake_bin="$publish/fake-bin"
mkdir -p "$publish_dist" "$publish_bin" "$fake_bin"
targets='linux/amd64 linux/arm64 windows/amd64 windows/arm64 darwin/amd64 darwin/arm64'
for target in $targets; do
  os=${target%/*}
  arch=${target#*/}
  ext=''
  [ "$os" != windows ] || ext=.exe
  archive="groundwork-$version-$os-$arch"
  if [ "$os" = windows ]; then archive="$archive.zip"; else archive="$archive.tar.gz"; fi
  printf 'previous artifact %s\n' "$target" > "$publish_dist/$archive"
  printf 'fake groundwork %s\n' "$target" > "$publish_bin/groundwork-$os-$arch$ext"
  printf 'fake watcher %s\n' "$target" > "$publish_bin/groundwork-ci-watch-$os-$arch$ext"
done
stale_archive="$publish_dist/groundwork-previous-version-linux-amd64.tar.gz"
printf 'stale release artifact\n' > "$stale_archive"
printf 'previous checksum manifest\n' > "$publish_dist/SHA256SUMS"
: > "$publish/before.cksum"
for artifact in "$publish_dist"/groundwork-* "$publish_dist/SHA256SUMS"; do
  cksum "$artifact" >> "$publish/before.cksum"
done
cat > "$fake_bin/mv" <<'FAKE_MV'
#!/bin/sh
src=$2
dest=$3
case "$src:$dest" in
  */archives/groundwork-*:*groundwork-*)
    count=0
    [ ! -f "$MV_COUNTER" ] || count=$(cat "$MV_COUNTER")
    count=$((count + 1))
    printf '%s\n' "$count" > "$MV_COUNTER"
    if [ "$count" -eq 3 ]; then
      echo "test-build-release: injected mid-publish mv failure" >&2
      exit 73
    fi
    ;;
esac
exec /bin/mv "$@"
FAKE_MV
chmod 755 "$fake_bin/mv"
status=0
PATH="$fake_bin:$PATH" MV_COUNTER="$publish/mv-count" \
  sh "$build_script" "$publish_dist" "$publish_bin" "$version" regression-test \
  > "$publish/build.log" 2>&1 || status=$?
if [ ! -f "$publish/mv-count" ]; then
  echo "test-build-release: injected mv failure was not triggered" >&2
  cat "$publish/build.log" >&2
  exit 1
fi
if [ "$status" -eq 0 ] || [ "$(cat "$publish/mv-count")" != "3" ]; then
  echo "test-build-release: expected injected failure on the third published archive" >&2
  cat "$publish/build.log" >&2
  exit 1
fi
: > "$publish/after.cksum"
for artifact in "$publish_dist"/groundwork-* "$publish_dist/SHA256SUMS"; do
  cksum "$artifact" >> "$publish/after.cksum"
done
if ! cmp -s "$publish/before.cksum" "$publish/after.cksum"; then
  echo "test-build-release: partial publication did not restore previous distribution" >&2
  exit 1
fi
if find "$publish_dist" -maxdepth 1 -name '.stage-*' -print | grep -q .; then
  echo "test-build-release: staging directory leaked after interrupted publication" >&2
  exit 1
fi
echo "test-build-release: mid-publish failure restores prior archives and checksums"

# A successful build keeps the established clean-dist contract and removes old versions.
sh "$build_script" "$publish_dist" "$publish_bin" "$version" regression-test \
  > "$publish/success.log" 2>&1
if [ -e "$stale_archive" ]; then
  echo "test-build-release: successful build left a stale archive in dist" >&2
  exit 1
fi
archive_count=$(find "$publish_dist" -maxdepth 1 -type f \
  -name "groundwork-$version-*" | wc -l | tr -d ' ')
if [ "$archive_count" -ne 6 ] || [ "$(wc -l < "$publish_dist/SHA256SUMS" | tr -d ' ')" -ne 6 ]; then
  echo "test-build-release: successful build did not leave exactly six current archives and checksums" >&2
  exit 1
fi
echo "test-build-release: successful build removes stale archives and publishes six current archives"
