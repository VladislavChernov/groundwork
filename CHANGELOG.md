# История изменений

## 0.4.0 — 2026-12-21

Релиз v0.4.0 подготовлен: verify CI run `50764742446` для PR #42 (commit
`2fb2db0`) и push run `50765203732` в `main` (merge-коммит `a4621ab`, PR #42)
прошли все 14 jobs, включая `release-package`, `release-verify` и
bootstrap-матрицу Linux/Windows/macOS. Публикация tag/GitHub Release и
финальная запись о delivery acceptance будут добавлены после явной приёмки
пользователем.

### 2026-12-21

- Добавлен переносимый harness: `BOOTSTRAP.md` для агентской первичной
  установки без Go-установщика и lifecycle, каталог частей `harness/` с
  `manifest.json` (`groundwork-harness-manifest-v1`), частями `core-rules`,
  адаптерами `neutral`/`opencode`, модулем `docs-links` setup skill,
  `ci-watcher`, `review-gate`, `sdd` и `presets`.
- Реализован строгий валидатор каталога и проектного конфига в
  `internal/harnesscatalog` и `tools/harness-validate`: root-relative пути,
  уникальные id/файлы, существование README/файлов, зависимости и циклы,
  симметричные конфликты, ровно один обязательный `core-rules`, соответствие
  `required_jobs` фактическим display names workflow, проверка `BOOTSTRAP.md`.
- Добавлен модуль `docs-links`: Markdown skill/инструкция и шаблон draft
  профиля; агент сканирует `docs/` и `.md`, показывает семейства и реестры,
  готовит черновик `profile.json` без self-approval, запускает
  `groundwork docs.links` и помогает с human approval. `--profile` теперь
  опционален: default-профиль `.groundwork/profile.json`.
- Реализован отдельный самодостаточный Go-бинарник `groundwork-ci-watch`:
  проектный конфиг `groundwork-ci-watch-config-v1`, провайдер только
  `github-actions` (`provider not supported`, exit `2`), configurable
  workflow/required jobs/event/remote/timeouts/report_dir/logs_dir, точный
  выбор run по workflow/head_sha/event, PR head wait, state machine
  `success`/`failure`/`cancelled`/`timeout`/`error`, стабильный JSON-отчёт,
  redaction token, загрузка логов только failed jobs и только при явном
  `logs_dir`, идемпотентное повторное чтение, hook-режим и mock-API тесты.
- Проектный конфиг `.groundwork/ci-watch.json` отражает все 14 jobs
  `verify.yml`, включая 6 целей cross-compile, release-package,
  release-verify и bootstrap-матрицу Linux/Windows/macOS.
- PowerShell-скрипты и PS-hook удалены; добавлены POSIX `sh` hook и
  harness-скрипты, проверки их синтаксиса/режима и запрета PowerShell,
  `curl`, `jq`, `python`. Проверки покрывают dry-run/конфликты/bootstrap
  fixture, управляемый блок `<!-- harness:start -->`/`<!-- harness:end -->`,
  merge/refuse, идемпотентность, пост-проверку, watcher и standalone запуск.
- Релизная сборка расширена до 6 целей × 2 бинарника (12 артефактов):
  `groundwork-<version>-<os>-<arch>.tar.gz`/`.zip` с `groundwork`,
  `groundwork-ci-watch`, `BOOTSTRAP.md`, `harness/` (`manifest.json`),
  `README.md`, `docs/` и `LICENSE.md`; версия из `VERSION`, stamping манифеста
  из CI SHA, `SHA256SUMS` и проверка состава/исключений/standalone бинарников.
- Исправления checks-слоя: default-профиль `.groundwork/profile.json`,
  инвариант `invalid_profile` при nil-profile результате preflight, атомарная
  запись output и `--report` через `internal/atomicfile`, лимит обхода 100000
  файлов с `invalid_configuration`.
- Обновлены `README.md`, `CHANGELOG.md`, `docs/architecture.md`,
  `docs/docs-links.md`, `docs/self-check.md`,
  `docs/harness/ci-watcher.md`, `docs/harness/review-gate.md`,
  `openspec/project.md`; ADR-0002 фиксирует границы переносимого harness.
- CI evidence: PR #42 verify runs
  [`50763689122`](https://github.com/VladislavChernov/groundwork/actions/runs/50763689122)
  (commit `9aa99bf`),
  [`50764742446`](https://github.com/VladislavChernov/groundwork/actions/runs/50764742446)
  (commit `2fb2db0`) и push run
  [`50765203732`](https://github.com/VladislavChernov/groundwork/actions/runs/50765203732)
  после merge PR #42 (merge-коммит `a4621ab`, `main`); все 14 jobs зелёные,
  watcher подтвердил `success`. Локально на Go 1.26.0: `gofmt`,
  `go build ./...`, `go vet ./...`, `go test ./... -count=1`, self-check,
  валидатор каталога и POSIX `sh` проверки прошли.

## 0.3.0 — 2026-12-16

Релиз опубликован:
https://github.com/VladislavChernov/groundwork/releases/tag/v0.3.0.

### 2026-12-16

- Реализован детерминированный CI watcher: выбор `pull_request` run по
  `head_sha`, ожидание обязательных и matrix jobs до `completed`, bounded
  timeouts, JSON-отчёт, состояния `success`/`failure`/`cancelled`/`timeout` и
  загрузка логов упавших jobs.
- Добавлены команда `/ci-watch`, skill `ci-watcher`,
  `scripts/install-hooks.ps1` и `pre-push` hook, который запускает watcher
  фоновым процессом и пишет отчёты в `.git/ci-watch/`.
- Harness требует watcher для любых CI-зависимых решений: merge, delivery,
  release и подтверждение регрессии.
- Архивирован `add-release-v0.2.0`.
- Подготовлен release record `v0.3.0`.
- CI evidence: PR #34 run `49572552579`, PR #35 run `49573325802`, PR #36 run
  `49574681440`, PR #37 run `49740706340`, PR #38 run `49741560242`.

### 2026-12-15

- Принят контракт и реализован Markdown-aware source parsing для `docs.links`:
  optional `source_scope.source_types` (`plain`/`markdown`), фильтрация fenced
  code blocks и same-line inline code spans, `invalid_configuration` с полем
  `selector` при несовпавшем selector.
- Непустой `source_types` входит в `scope_binding` и требует повторного
  human approval; отсутствие поля сохраняет прежнее поведение.
- Delta сведена в `openspec/specs/docs-links/spec.md`; bundle перенесён в
  `openspec/changes/archive/2026-12-15-add-docs-links-markdown-source-parsing/`.
- Зафиксирована политика расширения error kinds в `docs/error-kinds.md`;
  вариант `source_type_selector_no_match` отложен как отдельное изменение
  требования `stable-json-result`.
- CI evidence реализации: commit `79d1bc6`, verify runs `49567768102` и
  `49567756298`; архивный PR #33 — runs `49572043585` и `49572009457`.

## 0.2.0 — 2026-12-15

Релиз опубликован:
https://github.com/VladislavChernov/groundwork/releases/tag/v0.2.0.

### 2026-12-14

- Добавлена каноническая спецификация `docs.links` в
  `openspec/specs/docs-links/spec.md`.
- Оба bundle `docs.links` перенесены в
  `openspec/changes/archive/2026-12-14-*`.
- Исправлены ссылки, затронутые архивацией, включая ссылку на отчёт о релизе.
- Архивирован принятый review-gate bundle; каноническая спецификация добавлена в
  `openspec/specs/review-gate/spec.md`.
- Проверка `verify` для архивного коммита прошла успешно:
  [CI run 49263001432](https://github.com/VladislavChernov/groundwork/actions/runs/49263001432).
- Архивирован принятый docs.links token-boundary bundle; delta сведена в openspec/specs/docs-links/spec.md.
- Архивирован принятый self-check bundle; canonical spec добавлена в `openspec/specs/self-check/spec.md`.
- Архивирован architecture-aware review bundle; review-gate получил правило `architecture-context-recorded`.
- Подготовлен release record `v0.2.0`; CI run `49484367162` и portable artifacts проверены.
