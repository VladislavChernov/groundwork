# Релиз v0.4.0

**Статус:** подготовлен, ожидает публикации после явной финальной приёмки
**Версия:** `0.4.0` (из `VERSION`)
**Tag:** будет создан после финальной приёмки
**Коммит сборки (PR run):** `9aa99bf7d0c30ccb8c581ef67367b3d369a85449`
**Synthetic merge commit PR run:** `43c2de3723ee606520b1c313d6b39e744162201e`

Релизные архивы из PR run используют `GITHUB_SHA` merge-коммита pull request
(`43c2de3`). Финальные ассеты GitHub Release будут взяты из push-run в `main`
после merge PR #42; release record будет дополнен его run ID, размерами,
`SHA256SUMS` и delivery acceptance.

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
`groundwork-ci-watch` со состоянием `success` (exit `0`); все 14 jobs:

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

## Артефакты PR run `50763689122`

`release-dist` artifact скачан через GitHub API, контрольные суммы сверены
локально с `SHA256SUMS` (6/6 совпали):

| Файл | Размер | SHA-256 |
|---|---:|---|
| `groundwork-0.4.0-linux-amd64.tar.gz` | 7722273 | `1e15d66fe9331b0b9195e399801d932930e7ce2043844b0ed84ce384b085b353` |
| `groundwork-0.4.0-linux-arm64.tar.gz` | 7051472 | `f9eaeccce2787dabb0806106d6b7b9638fde57132e3bf2d09d228bebc9b7ee02` |
| `groundwork-0.4.0-windows-amd64.zip` | 7822081 | `7740aac556f60a9a56e020b8c023b829843e07d94439e1effa671073df056b1b` |
| `groundwork-0.4.0-windows-arm64.zip` | 7109151 | `4cf1d9c44304d77c46207764f29036c222930d45eeaddd556a184406d6647c5b` |
| `groundwork-0.4.0-darwin-amd64.tar.gz` | 7889404 | `475f76eba378370bac7f0de5a6f2ce9810f73e6cd598cc478e7f04d7cbd8ba83` |
| `groundwork-0.4.0-darwin-arm64.tar.gz` | 7371960 | `4e0e9f14643dcb66ae7c69e616b49225f8cc85d1e82757cb4d78dd2fc5e1c8a7` |
| `SHA256SUMS` | 612 | содержит шесть строк выше |

Манифест внутри архивов PR run: `harness_version: 0.4.0`, `commit:
43c2de3723ee606520b1c313d6b39e744162201e` (synthetic merge commit GitHub
Actions для PR). Tar-список Unix-архивов подтверждает режим `755` для
бинарников; Windows-архивы содержат `groundwork.exe` и
`groundwork-ci-watch.exe`.

## Ожидает выполнения

- merge PR #42 в `main` после watcher `success`;
- push-run `verify` в `main` и фиксация финальных ассетов/`SHA256SUMS`;
- явная финальная приёмка пользователя;
- tag `v0.4.0`, публикация GitHub Release с 6 архивами и `SHA256SUMS`,
  проверка скачивания из GitHub Releases;
- сведение delta specs и архивирование bundle `add-portable-harness`.
