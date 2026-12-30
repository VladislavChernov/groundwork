# Релиз v0.5.0

**Статус:** опубликован; финальная приёмка поставки `docs.asbuilt` получена
2026-12-29
**Версия:** `0.5.0` (из `VERSION`)
**Дата подготовки:** 2026-12-30
**Tag:** [`v0.5.0`](https://github.com/VladislavChernov/groundwork/releases/tag/v0.5.0)
**Коммит tag:** `aae144e49f318aedf794cdc25a0f69eef1d46256`
**Коммит сборки (release push run):** `4280458ee95139666b3f66aab8529e1d2f067d50`

Tag указывает на merge-коммит evidence-PR #53; финальные релизные ассеты
собраны push-run в `main` для merge-коммита PR #52 (`4280458`). Разница между
коммитами — только release record, evidence и документация.

## Состав

- Единый checks CLI `groundwork` с подкомандами `docs.links`, `agents.static`,
  `docs.consistency`, `docs.freshness`, `adr.status`, `docs.asbuilt`,
  `self-check`, `version` и `help`; принятая поставка `docs.asbuilt` включает
  read-only проверку as-built ссылок на диапазоны строк по явному проектному
  конфигу.
- Переносимый harness: `BOOTSTRAP.md`, каталог частей `harness/` с
  `manifest.json` (`groundwork-harness-manifest-v1`), `core-rules`, адаптеры
  `neutral`/`opencode`, модуль `docs-links` setup skill, `ci-watcher`,
  `review-gate`, `sdd` и `presets`.
- Отдельный самодостаточный бинарник `groundwork-ci-watch` и интегрированные
  исправления review: транзакционная публикация релиза, symlink-границы
  `agents.static`, fenced code blocks в реестрах `adr.status`, линейные byte
  offsets `docs.links`, пагинация run discovery и выборочные step logs в
  watcher, безопасный отказ bootstrap при неподдерживаемом `merge`.
- Релизные архивы для 6 целей (`linux/amd64`, `linux/arm64`,
  `windows/amd64`, `windows/arm64`, `darwin/amd64`, `darwin/arm64`): два
  бинарника на цель, `BOOTSTRAP.md`, `harness/` (`manifest.json`), `README.md`,
  `docs/`, `LICENSE.md`; Windows — `.zip` с `.exe`, Unix — `.tar.gz` с
  исполняемыми битами; `SHA256SUMS`.

## CI evidence

Release PR #52:
https://github.com/VladislavChernov/groundwork/pull/52

Verify run
[`52731360045`](https://github.com/VladislavChernov/groundwork/actions/runs/52731360045)
для commit `febf404e3ca116ff6b41e318a2a1bcdbb15b4439` (PR head) завершён
watcher `groundwork-ci-watch` со состоянием `success` (exit `0`), все 14 jobs
успешны.

После merge PR #52 в `main` push-run
[`52732138519`](https://github.com/VladislavChernov/groundwork/actions/runs/52732138519)
для merge-коммита `4280458ee95139666b3f66aab8529e1d2f067d50` (attempt 2 после
отмены зависшего в очереди `bootstrap macos` и `rerun-failed-jobs`) завершён
watcher `groundwork-ci-watch` со состоянием `success` (exit `0`).

Evidence PR #53:
https://github.com/VladislavChernov/groundwork/pull/53

Verify run
[`52733450951`](https://github.com/VladislavChernov/groundwork/actions/runs/52733450951)
для commit `7d64ca9ac3560b5bfc608770d69c3730c359c958` (PR head, attempt 2
после отмены зависшего в очереди `bootstrap macos` и `rerun-failed-jobs`)
завершён watcher `groundwork-ci-watch` со состоянием `success` (exit `0`). Во
всех перечисленных run все 14 jobs успешны:

| Job | Результат |
|---|---|
| `gofmt` | success |
| `build, vet, test` | success |
| `self-check` | success |
| `cross-compile linux/amd64` | success |
| `cross-compile linux/arm64` | success |
| `cross-compile windows/amd64` | success |
| `cross-compile windows/arm64` | success |
| `cross-compile darwin/amd64` | success |
| `cross-compile darwin/arm64` | success |
| `release-package` | success |
| `release-verify` | success |
| `bootstrap linux` | success |
| `bootstrap windows` | success |
| `bootstrap macos` | success |

`release-verify` проверяет состав архивов, stamping манифеста, отсутствие
`review/`, `.git/ci-watch/`, временных файлов и машинных путей, `SHA256SUMS` и
standalone-запуск `groundwork` без harness и `groundwork-ci-watch` без
`BOOTSTRAP.md`. Bootstrap jobs распаковывают host-архив и запускают
`verify-standalone.sh` и `test-bootstrap.sh release-target`.

Локально на Go 1.26.0 также прошли: `gofmt -l .` (чисто), `go build ./...`,
`go vet ./...`, `go test ./... -count=1`, `groundwork version`
(`groundwork 0.5.0`), `groundwork self-check --manifest
internal/testdata/selfcheck/manifest.json` (15 cases, `passed`),
dogfood-проверки `docs.freshness`, `docs.consistency`, `adr.status` (8/8),
`docs.asbuilt` (4 документа, 1 ссылка), `agents.static` — `clean`/exit `0`;
`harness-validate --root . --version 0.5.0 --bootstrap BOOTSTRAP.md
harness/manifest.json` (`8 parts`, `harness_version=0.5.0`) и
`harness-validate --root . --ci-watch-config .groundwork/ci-watch.json`;
POSIX-проверки `check-harness-sync.sh`, `check-no-powershell.sh`,
`test-hooks.sh` и `test-bootstrap.sh`.

## Артефакты release push run `52732138519`

`release-dist` artifact (`18232447705`) скачан через GitHub API, контрольные
суммы сверены локально с `SHA256SUMS` (6/6 совпали). Манифест внутри архивов:
`harness_version: 0.5.0`, `commit:
4280458ee95139666b3f66aab8529e1d2f067d50`.

| Файл | Размер | SHA-256 |
|---|---:|---|
| `groundwork-0.5.0-linux-amd64.tar.gz` | 8125218 | `7d814af236b360927a088faa28800b6b96ed933a1a6da3d724e4d57675c87e0b` |
| `groundwork-0.5.0-linux-arm64.tar.gz` | 7434512 | `947f3e94f6355252458bded2458d2594695f471f4b50b531c258faabe0e0363e` |
| `groundwork-0.5.0-windows-amd64.zip` | 8269621 | `847bf2366623d1df1250eb48a6eaee0fa35bdaf2bc583fab22e97016abeeba80` |
| `groundwork-0.5.0-windows-arm64.zip` | 7530037 | `d4cbba6987ac21423a3637c1de2ece7b0f282a9c23c4aee908f51ce18a06ae91` |
| `groundwork-0.5.0-darwin-amd64.tar.gz` | 8307007 | `f8768d8ba35edcf70f709494e42fd114da679e189af577770ba60d4d520b3420` |
| `groundwork-0.5.0-darwin-arm64.tar.gz` | 7772445 | `4d8ef3a9eba5a832280df627e12b9e7e5e6e505404454c6c9f18500bcdfbf0b0` |
| `SHA256SUMS` | 612 | содержит шесть строк выше |

Распакованный Windows-архив `groundwork-0.5.0-windows-amd64.zip` прошёл
`groundwork.exe version` (`groundwork 0.5.0`, exit `0`) и
`verify-standalone.sh` (`windows binaries work without installed harness`,
exit `0`).

## Публикация, приёмка и архивирование

- Финальная приёмка поставки `docs.asbuilt` получена пользователем 2026-12-29
  формулировкой: «1. поставку принимаю. выпускай.»; этой же формулировкой
  поручён выпуск релиза `v0.5.0`.
- Tag `v0.5.0` создан на merge-коммите evidence-PR #53
  `aae144e49f318aedf794cdc25a0f69eef1d46256` и запушен в `origin`.
- GitHub Release `groundwork v0.5.0` опубликован 2026-12-30:
  https://github.com/VladislavChernov/groundwork/releases/tag/v0.5.0.
- Загружены 7 ассетов: 6 архивов и `SHA256SUMS`; размеры и SHA-256 совпадают
  с таблицей release push run `52732138519`.
- Все ассеты скачаны по `browser_download_url`; контрольные суммы 6/6 совпали
  с опубликованным `SHA256SUMS`. Распакованный Windows-архив прошёл
  `groundwork.exe version` (`groundwork 0.5.0`) и `verify-standalone.sh`
  (`windows binaries work without installed harness`, exit `0`).
- Delta specs поставок `docs.asbuilt`, `agents.static`, `docs.consistency`,
  `docs.freshness` и `adr.status` сведены в канонические `openspec/specs/`;
  их bundles архивированы ранее.
- Release bundle перенесён в
  `openspec/changes/archive/2026-12-30-add-release-v0.5.0/`.
