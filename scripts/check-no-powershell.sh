#!/bin/sh
# Fail if any PowerShell script/hook remains or if harness scripts/workflows
# invoke PowerShell instead of POSIX sh. This script itself is excluded from
# the content scan because it contains the forbidden command name patterns.
set -eu

script_dir=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/.." && pwd)
cd "$repo_root"

failures=0

ps_files=$(find . -path './.git' -prune -o -path './dist' -prune -o -path './review' -prune \
  -o \( -name '*.ps1' -o -name '*.psm1' -o -name '*.psd1' \) -print)
if [ -n "$ps_files" ]; then
  echo "check-no-powershell: PowerShell files must be removed:" >&2
  printf '%s\n' "$ps_files" >&2
  failures=$((failures + 1))
fi

for file in scripts/*.sh; do
  [ -f "$file" ] || continue
  first_line=$(head -n 1 "$file")
  if [ "$first_line" != "#!/bin/sh" ]; then
    echo "check-no-powershell: $file must start with #!/bin/sh" >&2
    failures=$((failures + 1))
  fi
  if [ ! -x "$file" ]; then
    echo "check-no-powershell: $file must be executable" >&2
    failures=$((failures + 1))
  fi
done

for file in .githooks/* harness/ci-watcher/hooks/*; do
  [ -f "$file" ] || continue
  first_line=$(head -n 1 "$file")
  if [ "$first_line" != "#!/bin/sh" ]; then
    echo "check-no-powershell: $file must start with #!/bin/sh" >&2
    failures=$((failures + 1))
  fi
  if [ ! -x "$file" ]; then
    echo "check-no-powershell: $file must be executable" >&2
    failures=$((failures + 1))
  fi
done

for file in scripts/*.sh .githooks/* harness/ci-watcher/hooks/* .github/workflows/*.yml .github/workflows/*.yaml; do
  [ -f "$file" ] || continue
  if [ "$file" = "scripts/check-no-powershell.sh" ]; then
    continue
  fi
  if grep -n -i -E '(^|[^A-Za-z0-9_-])(pwsh|powershell)([^A-Za-z0-9_-]|$)' "$file" >/dev/null; then
    echo "check-no-powershell: $file must not invoke PowerShell" >&2
    grep -n -i -E '(^|[^A-Za-z0-9_-])(pwsh|powershell)([^A-Za-z0-9_-]|$)' "$file" >&2 || true
    failures=$((failures + 1))
  fi
done

for hook in .githooks/pre-push harness/ci-watcher/hooks/pre-push; do
  [ -f "$hook" ] || continue
  if grep -n -E '(^|[^A-Za-z0-9_-])(curl|jq|python|python3)([^A-Za-z0-9_-]|$)' "$hook" >/dev/null; then
    echo "check-no-powershell: $hook must not depend on curl, jq or python" >&2
    failures=$((failures + 1))
  fi
done

if [ "$failures" -ne 0 ]; then
  echo "check-no-powershell: $failures problem(s)" >&2
  exit 1
fi
echo "check-no-powershell: POSIX sh only"
