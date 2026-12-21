# Релиз v0.4.0

**Статус:** опубликован; финальная приёмка поставки получена 2026-12-21
**Версия:** `0.4.0` (из `VERSION`)
**Tag:** [`v0.4.0`](https://github.com/VladislavChernov/groundwork/releases/tag/v0.4.0)
**Коммит tag:** `f4d132b762c2df997a220efe8161644a2d5ed615`
**Коммит сборки (release push run):** `a4621ab7f6201dea0823b1cc6fb1fb680833e698`

Tag указывает на merge-коммит evidence-PR #43; финальные релизные ассеты
собраны push-run в `main` для merge-коммита PR #42 (`a4621ab`). Разница между
коммитами — только release record, evidence и документация. Предварительный PR
run и его `release-dist` сохраняются ниже как часть истории CI evidence.

## Состав

- Единый checks CLI `groundwork` (`docs.links`, `self-check`, `version`,
  `help`); default-профиль `docs.links` — `.groundwork/profile.json`;
  атомарная запись output/отчёта, лимит обхода файлов, инвариант
  `invalid_profile`.
- Переносимый harness: `BOOTSTRAP.md` (агентский bootstrap без Go-установщика
  и lifecycle), каталог частей `harness/` с `manifest.json`
  (`groundwork-harness-manifest-v1`), `core-rules`, адаптеры
  `neutral`/`opencode`, модуль `docs-links` setup skill, `ci-watcher`,
  `review-gate`, `sdd` и `presets`.
- Строгий валидатор каталога и проектного конфига
  (`internal/harnesscatalog`, `tools/harness-validate`): root-relative пути,
  уникальные id/файлы, зависимости/циклы/конфликты, ровно один обязательный
  `core-rules`, соответствие `required_jobs` display names workflow, проверка
  путей `BOOTSTRAP.md`.
- Отдельный самодостаточный бинарник `groundwork-ci-watch`: конфиг
  `groundwork-ci-watch-config-v1`, только провайдер `github-actions`
  (`provider not supported`, exit `2`), настраиваемые workflow/jobs/event/
  timeouts/remote/report paths, state machine, стабильный JSON-отчёт,
  redaction токена, логи только failed jobs при явном `logs_dir`, POSIX `sh`
  hook.
- Релизные архивы для 6 целей (`linux/amd64`, `linux/arm64`,
  `windows/amd64`, `windows/arm64`, `darwin/amd64`, `darwin/arm64`): два
  бинарника на цель, `BOOTSTRAP.md`, `harness/` (`manifest.json`), `README.md`,
  `docs/`, `LICENSE.md`; Windows — `.zip` с `.exe`, Unix — `.tar.gz` с
  исполняемыми битами; `SHA256SUMS`.

## CI evidence

PR #42:
https://github.com/VladislavChernov/groundwork/pull/42

Verify run
[`50763689122`](https://github.com/VladislavChernov/groundwork/actions/runs/50763689122)
для commit `9aa99bf` (PR head) и synthetic merge `43c2de3` завершён watcher
`groundwork-ci-watch` со состоянием `success` (exit `0`), а после обновления
evidence-документов run
[`50764742446`](https://github.com/VladislavChernov/groundwork/actions/runs/50764742446)
для commit `2fb2db0` также завершён watcher `success` (exit `0`).

После merge PR #42 в `main` push-run
[`50765203732`](https://github.com/VladislavChernov/groundwork/actions/runs/50765203732)
для merge-коммита `a4621ab` завершён watcher `success` (exit `0`). Во всех
перечисленных run все 14 jobs успешны:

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

Job URLs:
- `release-package`:
  https://github.com/VladislavChernov/groundwork/actions/runs/50763689122/job/156649483754
- `release-verify`:
  https://github.com/VladislavChernov/groundwork/actions/runs/50763689122/job/156649841099
- `bootstrap linux`:
  https://github.com/VladislavChernov/groundwork/actions/runs/50763689122/job/156649841244
- `bootstrap windows`:
  https://github.com/VladislavChernov/groundwork/actions/runs/50763689122/job/156649841135
- `bootstrap macos`:
  https://github.com/VladislavChernov/groundwork/actions/runs/50763689122/job/156649841147

`release-verify` проверяет состав архивов, stamping манифеста, отсутствие
`review/`, `.git/ci-watch/`, временных файлов и машинных путей, `SHA256SUMS` и
standalone-запуск `groundwork` без harness и `groundwork-ci-watch` без
`BOOTSTRAP.md`. Bootstrap jobs распаковывают host-архив и запускают
`verify-standalone.sh` и `test-bootstrap.sh release-target`.

Локально на Go 1.26.0 также прошли: `gofmt -l .` (чисто), `go build ./...`,
`go vet ./...`, `go test ./... -count=1`, `groundwork self-check --manifest
internal/testdata/selfcheck/manifest.json` (15 cases, `passed`),
`harness-validate` (каталог и `.groundwork/ci-watch.json`), POSIX-проверки
`check-harness-sync.sh`, `check-no-powershell.sh`, `test-hooks.sh`,
`test-bootstrap.sh` и `verify-standalone.sh` на распакованном Windows-архиве.

## Артефакты release push run `50765203732`

`release-dist` artifact скачан через GitHub API, контрольные суммы сверены
локально с `SHA256SUMS` (6/6 совпали). Манифест внутри архивов:
`harness_version: 0.4.0`, `commit:
a4621ab7f6201dea0823b1cc6fb1fb680833e698`.

| Файл | Размер | SHA-256 |
|---|---:|---|
| `groundwork-0.4.0-linux-amd64.tar.gz` | 7722317 | `3a82a517def688723b4302c450107520c43935d041f2b90faf631b27deeb08cf` |
| `groundwork-0.4.0-linux-arm64.tar.gz` | 7051403 | `db9dabfeff61bd83f6c57db00223298174df4ef2704e85c603c020846d6b9296` |
| `groundwork-0.4.0-windows-amd64.zip` | 7822173 | `a6d0a843964ff639667a3ba5d79c6c975efa47072947ddb87bdeab21f86ab45e` |
| `groundwork-0.4.0-windows-arm64.zip` | 7109245 | `a2b7e1104f1cc89bbefa292309e13f22774f699ad6bd7571d1d58f1825756669` |
| `groundwork-0.4.0-darwin-amd64.tar.gz` | 7889979 | `374612e49559591e6f7a7b5930dd8672576f95708b3338a5da8c3e858d9900af` |
| `groundwork-0.4.0-darwin-arm64.tar.gz` | 7373538 | `205d9248f9aa5ba70f68f975a120552dfe8e7b4e6f33508690b09d9591572671` |
| `SHA256SUMS` | 612 | содержит шесть строк выше |

Tar-список Unix-архивов подтверждает режим `755` для `groundwork`,
`groundwork-ci-watch` и `harness/ci-watcher/hooks/pre-push`; Windows-архивы
содержат `groundwork.exe` и `groundwork-ci-watch.exe`.

## Артефакты PR run `50763689122`

Предварительный `release-dist` этого run был скачан и сверен локально (6/6
совпали); его манифест проштампован synthetic merge commit
`43c2de3723ee606520b1c313d6b39e744162201e`:

| Файл | Размер | SHA-256 |
|---|---:|---|
| `groundwork-0.4.0-linux-amd64.tar.gz` | 7722273 | `1e15d66fe9331b0b9195e399801d932930e7ce2043844b0ed84ce384b085b353` |
| `groundwork-0.4.0-linux-arm64.tar.gz` | 7051472 | `f9eaeccce2787dabb0806106d6b7b9638fde57132e3bf2d09d228bebc9b7ee02` |
| `groundwork-0.4.0-windows-amd64.zip` | 7822081 | `7740aac556f60a9a56e020b8c023b829843e07d94439e1effa671073df056b1b` |
| `groundwork-0.4.0-windows-arm64.zip` | 7109151 | `4cf1d9c44304d77c46207764f29036c222930d45eeaddd556a184406d6647c5b` |
| `groundwork-0.4.0-darwin-amd64.tar.gz` | 7889404 | `475f76eba378370bac7f0de5a6f2ce9810f73e6cd598cc478e7f04d7cbd8ba83` |
| `groundwork-0.4.0-darwin-arm64.tar.gz` | 7371960 | `4e0e9f14643dcb66ae7c69e616b49225f8cc85d1e82757cb4d78dd2fc5e1c8a7` |
| `SHA256SUMS` | 612 | содержит шесть строк выше |

## Публикация, приёмка и архивирование

- GitHub Release `groundwork v0.4.0` опубликован 2026-12-21:
  https://github.com/VladislavChernov/groundwork/releases/tag/v0.4.0.
- Загружены 7 ассетов: 6 архивов и `SHA256SUMS`; размеры и SHA-256 совпадают
  с таблицей release push run `50765203732`.
- Все ассеты скачаны по `browser_download_url`; контрольные суммы 6/6 совпали
  с опубликованным `SHA256SUMS`. Распакованный Windows-архив прошёл
  `groundwork.exe version` (`groundwork 0.4.0`) и `verify-standalone.sh`
  (`windows binaries work without installed harness`, exit `0`).
- Watcher-confirmed CI: PR #42 runs `50763689122`/`50764742446`; push run
  `50765203732` (`a4621ab`); PR #43 run `50766039114`; push run `50766606622`
  (`f4d132b`) — все 14 jobs зелёные.
- Явная финальная приёмка поставки пользователем получена 2026-12-21.
- Delta specs сведены в `openspec/specs/harness-bootstrap/spec.md`,
  `harness-docs-links-setup/spec.md`, `ci-watcher/spec.md`,
  `harness-release/spec.md`; MODIFIED-требование `docs-links-cli-contract`
  сведено в `openspec/specs/docs-links/spec.md`.
- Bundle перенесён в
  `openspec/changes/archive/2026-12-21-add-portable-harness/`.
