# История изменений

## 0.5.0 — 2026-12-30

Релиз опубликован:
https://github.com/VladislavChernov/groundwork/releases/tag/v0.5.0.

Tag `v0.5.0` указывает на `aae144e` (merge evidence-PR #53); ассеты собраны
push-run `52732138519` из `4280458` (merge PR #52), разница — только release
record, evidence и документация. Verify CI прошёл все 14 jobs, включая
`release-package`, `release-verify` и bootstrap-матрицу Linux/Windows/macOS.
Опубликованы 6 архивов и `SHA256SUMS`; скачанные ассеты сверены с
контрольными суммами (6/6). Финальная приёмка поставки `docs.asbuilt` получена
2026-12-29; release bundle перенесён в
`openspec/changes/archive/2026-12-30-add-release-v0.5.0/`.

### 2026-12-29

- Реализована подкоманда `groundwork docs.asbuilt [--config] [--root]
  [--output] [--pretty]` в существующем едином checks CLI без нового бинарника,
  слоя, релизного артефакта или отдельного CI job. Конфиг
  `groundwork-docs-asbuilt-config-v1` строго валидируется (UTF-8 JSON без BOM,
  закрытые поля, уникальные члены, `root`, `documents` и `source_suffixes`);
  по умолчанию используется `.groundwork/docs-asbuilt.json`, discovery и
  встроенных предметных значений нет.
- Реализованы preflight стадий CLI и защита `--output` от конфига →
  конфиг (`config_unreadable`, `invalid_configuration`) → защита `--output` от
  объявленных документов → корень (`root_invalid`) → чтение документов
  (`input_unreadable`) → лексическое извлечение кандидатов ссылок
  `<path>:<line>`/`<path>:<line>-<line>` → нормализация путей и защита
  `--output` от целей → проверка существования обычного читаемого файла без
  обхода символических ссылок и диапазона строк по `\n`. Findings (4):
  `invalid_asbuilt_reference`, `missing_asbuilt_target`,
  `unreadable_asbuilt_target`, `invalid_asbuilt_range`; errors (4):
  `config_unreadable`, `invalid_configuration`, `root_invalid`,
  `input_unreadable`.
- Результат `groundwork-docs-asbuilt-result-v1` детерминирован: JSON с
  `status`, `findings`, `errors`, `summary`, коды завершения `0`/`1`/`2`,
  детерминированная сортировка, отсутствие временных меток, секретов и
  машинных путей; `--output` пишется атомарно через временный файл-сосед.
  Проверка read-only: без Markdown AST, code fences, LLM, сети, git, mtime,
  внешних команд и зависимости от harness; смысл ссылок не проверяется.
- Добавлены пакет `internal/checks/docsasbuilt/` с тестами и fixtures,
  CLI-тесты `cmd/groundwork/docs_asbuilt_test.go`, проектный конфиг
  `.groundwork/docs-asbuilt.json`, публичное описание
  [`docs/docs-asbuilt.md`](docs/docs-asbuilt.md) и шаг `Check docs asbuilt` в
  существующем CI job `build, vet, test`. Обновлены `README.md`,
  `docs/architecture.md`, ADR-0008, `PROJECT.md`, `docs/concept.md`,
  `docs/goals.md` и `openspec/project.md`.
- Локальные проверки: `gofmt -l .` — пусто, `go vet ./...`, `go build ./...`
  и `go test ./... -count=1` — успешно; dogfood `./bin/groundwork docs.asbuilt`
  — `status: clean`, exit `0`; `agents.static`, `docs.consistency`,
  `docs.freshness`, `adr.status` (8 ADR), `self-check` — успешно.
- CI verification: PR #51, run `52509227721` (head `7236384`, повторный запуск
  после отмен `bootstrap macos` без назначения runner) — все 14 jobs `success`,
  включая `bootstrap macos` и шаг `Check docs asbuilt`; watcher —
  `state: success`, exit `0`. Implementation review: первый проход —
  `REQUEST-CHANGES` только по bookkeeping задачам 5/6 (evidence и отметки), без
  поведенческих блокеров; после исправления evidence в `bde4ff1` повторный
  review — `APPROVE-WITH-NITS`, блокеров нет (nits: пустые значения
  `--config ""`/`--root ""`/`--output ""` трактуются как «не задано», TOCTOU
  между `os.Lstat` и `os.ReadFile`, dogfood-тест проверяет `> 0`, а не точные
  4/1).
- CI verification на head `bde4ff1`: PR #51, push run `52516197047` (attempt 1)
  и PR run `52516207305` (attempt 2 после отмены `bootstrap macos`) — все 14
  jobs `success`, watcher — `state: success`, exit `0`.
- Финальная приёмка поставки `docs.asbuilt` получена 2026-12-29: delta
  сведена в
  [`openspec/specs/docs-asbuilt/spec.md`](openspec/specs/docs-asbuilt/spec.md),
  bundle перенесён в
  [`openspec/changes/archive/2026-12-29-add-docs-asbuilt/`](openspec/changes/archive/2026-12-29-add-docs-asbuilt/proposal.md);
  статус `docs.asbuilt` переведён в `implemented` в статусных документах.

### 2026-12-27

- Интегрированы подтверждённые исправления senior+ ревью и двух review-bundle
  через PR #50 (`integrate/review-fixes`):
  `fix-senior-review-findings` (транзакционная публикация release-архивов,
  symlink-границы `agents.static`, fenced code blocks в реестрах `adr.status`,
  линейные byte offsets `docs.links`, пагинация run discovery в watcher, отказ
  bootstrap при неподдерживаемом `merge`) и
  `fix-ciwatch-response-and-report-persistence` (автоматическая загрузка только
  failed/timed_out step logs, `--step-log <job-id>:<step-number>`, метаданные
  `job_id`/`steps` в отчёте, лимит 32 MiB без частичных файлов, exit `2` при
  ошибке записи hook-отчёта).
- Implementation review PR #50 — `APPROVE-WITH-NITS`, блокеров нет; nits
  неблокирующие. Вне объёма bundle остаются рекомендации F-03 (права логов),
  F-04 (Windows/arm64 runtime CI), F-05 (локальный тестовый цикл в README) и
  архитектурные риски TOCTOU/read budgets/API retry.
- CI verification: PR #50, runs `52095460358` (head `6905510`) и `52101749671`
  (head `a361ddf`) — все 14 обязательных jobs `success`; watcher на обоих head
  — `state: success`, exit `0`.
- Финальная приёмка поставки получена 2026-12-27: delta сведена в канонические
  [`openspec/specs/agents-static/spec.md`](openspec/specs/agents-static/spec.md),
  [`ci-watcher/spec.md`](openspec/specs/ci-watcher/spec.md),
  [`docs-links/spec.md`](openspec/specs/docs-links/spec.md),
  [`harness-bootstrap/spec.md`](openspec/specs/harness-bootstrap/spec.md) и
  [`harness-release/spec.md`](openspec/specs/harness-release/spec.md); bundles
  перенесены в
  [`openspec/changes/archive/2026-12-27-fix-senior-review-findings/`](openspec/changes/archive/2026-12-27-fix-senior-review-findings/proposal.md)
  и
  [`openspec/changes/archive/2026-12-27-fix-ciwatch-response-and-report-persistence/`](openspec/changes/archive/2026-12-27-fix-ciwatch-response-and-report-persistence/proposal.md).
  Публичное описание `docs/docs-adr-status.md` и `BOOTSTRAP.md` синхронизированы
  с действующим контрактом.

### 2026-12-26

- Завершена поставка `adr.status`: implementation review PR #48 выявил blocker
  перезаписи `--output` нормализованной цели реестра при `registry_invalid`;
  исправление `48e722b` (`fix(adrstatus): guard registry targets before error
  return`) с regression-тестами закрыло blocker, повторный review —
  `APPROVE-WITH-NITS`, блокеров нет. CI verification: run `51927309094`
  (head `48e722b`) и run `51927731559` (head `7cf6f6b`) — все 14 jobs
  `success`, включая `bootstrap macos`; watcher на обоих head —
  `state: success`, exit `0`.
- Финальная приёмка поставки получена 2026-12-26: delta `adr.status` сведена
  в [`openspec/specs/adr-status/spec.md`](openspec/specs/adr-status/spec.md),
  bundle перенесён в
  [`openspec/changes/archive/2026-12-26-add-adr-status/`](openspec/changes/archive/2026-12-26-add-adr-status/proposal.md);
  статус `adr status` переведён в `implemented` в статусных документах.

### 2026-12-25

- Реализована подкоманда `groundwork adr.status [--config] [--root]
  [--output] [--pretty]` в существующем едином checks CLI без нового бинарника,
  слоя или релизного артефакта. Конфиг `groundwork-adr-status-config-v1`
  строго валидируется (UTF-8 JSON без BOM, закрытые поля, уникальные члены,
  root-relative `root` и объявленные пути, префиксы, словарь статусов, ADR,
  реестры и статусные утверждения); по умолчанию используется
  `.groundwork/adr-status.json`, discovery и встроенных предметных значений
  нет.
- Реализованы preflight стадий конфиг → корень → объявленные входы → ADR →
  структурный разбор реестров → findings с перечислением всех ошибок стадии,
  проверки статуса и строки замены, цепочек замены, реестров решений и
  статусных утверждений. Findings (11):
  `stale_adr_status_claim`, `superseded_adr_missing_successor`,
  `unexpected_adr_successor`, `self_adr_successor`, `dangling_adr_successor`,
  `incomplete_superseded_chain`, `superseded_chain_cycle`,
  `missing_registry_entry`, `duplicate_registry_entry`,
  `unexpected_registry_entry`, `registry_entry_target_mismatch`; ошибки (7):
  `config_unreadable`, `invalid_configuration`, `root_invalid`,
  `input_unreadable`, `adr_document_invalid`, `unknown_adr_status`,
  `registry_invalid`.
- Результат `groundwork-adr-status-result-v1` детерминирован: JSON с
  `status`, `findings`, `errors`, `summary`, коды завершения `0`/`1`/`2`,
  детерминированная сортировка, отсутствие временных меток и машинных путей;
  `--output` не может перезаписать конфиг, объявленный вход или нормализованную
  локальную цель ссылки реестра для объявленного ADR, включая алиасы путей,
  жёсткие и символические ссылки. Проверка read-only: без LLM, сети, git,
  mtime, внешних команд и зависимости от harness; цели ссылок реестра не
  читаются и не исполняются.
- Добавлены unit/CLI-тесты и fixtures `clean`, `claims`, `supersession`,
  `registry`, `status`, `errors`, `missing-input`, проектный конфиг
  `.groundwork/adr-status.json`, публичное описание
  [`docs/docs-adr-status.md`](docs/docs-adr-status.md) и шаг
  `Check adr status` (`./bin/groundwork adr.status`) в существующем CI job
  `build, vet, test`; список 14 jobs и `.groundwork/ci-watch.json` не
  изменялись. CI verification пройдена в PR #48: run `51784494666`
  (attempt 2), head `b4c8a59`, все 14 jobs `success`, включая
  `bootstrap macos`; детерминированный watcher вернул `state: success`,
  exit `0`. Статус `adr status` остаётся `accepted` до финальной приёмки
  поставки и архивирования bundle.
- Завершена поставка `docs.freshness`: CI verification пройдена в run
  `51770214927` (head `82e82a4`, все 14 jobs `success`, включая
  `bootstrap macos`; run `51545108612` на `70ee62f` также все 14 jobs
  `success`), watcher на обоих head вернул `state: success`, exit `0`.
  Финальная приёмка поставки получена 2026-12-25: delta сведена в
  [`openspec/specs/docs-freshness/spec.md`](openspec/specs/docs-freshness/spec.md),
  bundle перенесён в
  [`openspec/changes/archive/2026-12-25-add-docs-freshness/`](openspec/changes/archive/2026-12-25-add-docs-freshness/proposal.md);
  статус `docs.freshness` — `implemented`.

### 2026-12-24

- Реализована подкоманда `groundwork docs.freshness [--config] [--root]
  [--output] [--pretty]` в существующем едином checks CLI без нового бинарника,
  слоя или релизного артефакта. Конфиг `groundwork-docs-freshness-config-v1`
  строго валидируется (UTF-8 JSON без BOM, закрытые поля, уникальные члены,
  root-relative `root` и объявленные пути, источники, утверждения,
  навигационные таблицы); по умолчанию используется
  `.groundwork/docs-freshness.json`, discovery и встроенных предметных значений
  нет.
- Реализованы preflight стадий конфиг → корень → объявленные входы → источники
  → структура таблиц → findings с перечислением всех ошибок стадии, источники
  `trimmed_file`, `first_heading_date` и `matching_line_count`, проверка
  шаблонных утверждений `{value}` и разбор навигационных pipe-таблиц с
  извлечением и нормализацией локальных root-relative целей. Findings:
  `stale_header_claim`, `invalid_navigation_target`,
  `missing_navigation_target`; ошибки: `config_unreadable`,
  `invalid_configuration`, `root_invalid`, `input_unreadable`,
  `source_value_unavailable`, `navigation_table_invalid`.
- Результат `groundwork-docs-freshness-result-v1` детерминирован: JSON с
  `status`, `findings`, `errors`, `summary`, коды завершения `0`/`1`/`2`,
  детерминированная сортировка, отсутствие временных меток и машинных путей;
  `--output` не может перезаписать конфиг, объявленный вход или нормализованную
  цель навигационной таблицы, включая алиасы путей, жёсткие и символические
  ссылки. Проверка read-only: без LLM, сети, git, mtime, внешних команд и
  зависимости от harness.
- Добавлены unit/CLI-тесты и fixtures `clean`, `stale-claim`, `navigation`,
  `sources`, `missing-input`, `source-unavailable`, `bad-table`, проектный
  конфиг `.groundwork/docs-freshness.json`, реестр
  [`docs/decisions/README.md`](docs/decisions/README.md), публичное описание
  [`docs/docs-freshness.md`](docs/docs-freshness.md) и шаг
  `Check docs freshness` (`./bin/groundwork docs.freshness`) в существующем CI
  job `build, vet, test`; список 14 jobs и `.groundwork/ci-watch.json` не
  изменялись.

### 2026-12-23

- Реализована подкоманда `groundwork docs.consistency [--config] [--root]
  [--output] [--pretty]` в существующем едином checks CLI без нового бинарника,
  слоя или релизного артефакта. Конфиг `groundwork-docs-consistency-config-v1`
  строго валидируется (UTF-8 JSON без BOM, закрытые поля, уникальные члены,
  root-relative `root` и селекторы, реестр `retired`, probes, исключения);
  по умолчанию используется `.groundwork/docs-consistency.json`, discovery и
  встроенных предметных значений нет.
- Реализованы preflight конфига, meta-guard probes, выбора корня, области с
  объединением include-селекторов и приоритетом exclude-селекторов, чтения
  выбранных файлов, побайтового поиска `substring`/`word` с ASCII-границами и
  ASCII-only case folding, подавления исключениями и обнаружения
  неиспользованных исключений. Findings: `retired_term_found`,
  `unused_exception`; ошибки: `config_unreadable`, `invalid_configuration`,
  `probe_not_matched`, `root_invalid`, `include_selector_no_match`,
  `exclude_selector_no_match`, `empty_scope`, `input_unreadable`.
- Результат `groundwork-docs-consistency-result-v1` детерминирован: JSON с
  `status`, `findings`, `errors`, `excluded_sources`, `summary`, коды
  завершения `0`/`1`/`2`, детерминированная сортировка, инвариант счётчиков,
  отсутствие временных меток и машинных путей; `--output` не может
  перезаписать конфиг или выбранный/исключённый исходный файл. Проверка
  read-only: без LLM, сети, внешних команд и зависимости от harness.
- Добавлены unit/CLI-тесты, fixtures `clean`, `retired`, `unused-exception`,
  проектный конфиг `.groundwork/docs-consistency.json`, публичное описание
  [`docs/docs-consistency.md`](docs/docs-consistency.md) и шаг `Check docs
  consistency` (`./bin/groundwork docs.consistency`) в существующем CI job
  `build, vet, test`; список 14 jobs и `.groundwork/ci-watch.json` не
  изменялись. CI verification пройдена в run `51341749429`
  (https://github.com/VladislavChernov/groundwork/actions/runs/51341749429,
  коммит `c839ce4`, PR #47): все 14 jobs `success`, включая `bootstrap macos`;
  watcher вернул `state: success`, exit `0`. Финальная приёмка поставки
  получена 2026-12-23: delta сведена в
  [`openspec/specs/docs-consistency/spec.md`](openspec/specs/docs-consistency/spec.md),
  bundle перенесён в
  [`openspec/changes/archive/2026-12-23-add-docs-consistency/`](openspec/changes/archive/2026-12-23-add-docs-consistency/proposal.md);
  статус `docs.consistency` — `implemented`.

### 2026-12-22

- Реализована подкоманда `groundwork agents.static [--config] [--root]
  [--output] [--pretty]` в существующем едином checks CLI без нового бинарника
  или слоя. Конфиг `groundwork-agents-static-config-v1` строго валидируется
  (UTF-8 JSON, закрытые поля, уникальные члены, root-relative пути, маркеры);
  по умолчанию используется `.groundwork/agents-static.json`, discovery и
  встроенных значений предметной области нет.
- Реализованы preflight `canonical_source`/`targets`, разбор управляемого
  блока с нормализацией `CRLF`/`CR` и маркерами полной строки, сравнение с
  каноническим источником (значимы внутренние пустые строки, пробелы, табы и
  регистр; незначимы переводы строк и пустые строки нулевой длины по краям),
  findings `missing_block`, `duplicate_block`, `malformed_block`,
  `block_drift`, `missing_reference`, а также закрытые ошибки
  `config_unreadable`, `invalid_configuration`, `root_invalid`,
  `input_unreadable`.
- Результат `groundwork-agents-static-result-v1` детерминирован: JSON с
  `status`, `findings`, `errors`, `summary`, коды завершения `0`/`1`/`2`,
  сортировка без временных меток и машинных путей, `--output` не может
  перезаписать вход. Проверка read-only: не вызывает LLM, сеть, генераторы
  или harness и не читает/не исполняет `references`, а только проверяет
  существование обычного файла.
- Добавлены unit/CLI-тесты и fixtures, проектный конфиг репозитория
  `.groundwork/agents-static.json`, публичное описание
  [`docs/agents-static.md`](docs/agents-static.md) и шаг `Check managed agent
  rules` (`./bin/groundwork agents.static`) в существующем CI job
  `build, vet, test`; список 14 jobs и `.groundwork/ci-watch.json` не
  изменялись.
- CI verification: PR #45, pull_request runs
  [`51015213432`](https://github.com/VladislavChernov/groundwork/actions/runs/51015213432)
  (коммит `a7ab24b`) и
  [`51015904401`](https://github.com/VladislavChernov/groundwork/actions/runs/51015904401)
  (коммит `1217f4f`) — все 14 jobs `success`, `groundwork-ci-watch` подтвердил
  терминальный `success` с exit `0`.
- Финальная приёмка поставки `agents.static` получена 2026-12-22; в ходе
  implementation review ужесточена проверка JSON-пробелов вокруг конфига.
  Delta сведена в каноническую
  [`openspec/specs/agents-static/spec.md`](openspec/specs/agents-static/spec.md),
  bundle перенесён в
  [`openspec/changes/archive/2026-12-22-add-agents-static/`](openspec/changes/archive/2026-12-22-add-agents-static/proposal.md).

## 0.4.0 — 2026-12-21

Релиз опубликован:
https://github.com/VladislavChernov/groundwork/releases/tag/v0.4.0.

Tag `v0.4.0` указывает на `f4d132b` (merge evidence-PR #43); ассеты собраны
push-run `50765203732` из `a4621ab` (merge PR #42), разница — только release
record, evidence и документация. Verify CI прошёл все 14 jobs, включая
`release-package`, `release-verify` и bootstrap-матрицу Linux/Windows/macOS.
Опубликованы 6 архивов и `SHA256SUMS`; скачанные ассеты сверены с
контрольными суммами (6/6). Финальная приёмка поставки получена 2026-12-21:
delta specs сведены в канонические `openspec/specs/`, bundle перенесён в
`openspec/changes/archive/2026-12-21-add-portable-harness/`.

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
  (commit `2fb2db0`), push run
  [`50765203732`](https://github.com/VladislavChernov/groundwork/actions/runs/50765203732)
  после merge PR #42 (merge-коммит `a4621ab`, `main`), PR #43 verify run
  [`50766039114`](https://github.com/VladislavChernov/groundwork/actions/runs/50766039114)
  и push run
  [`50766606622`](https://github.com/VladislavChernov/groundwork/actions/runs/50766606622)
  (merge-коммит `f4d132b`, `main`); все 14 jobs зелёные, watcher подтвердил
  `success`. Локально на Go 1.26.0: `gofmt`, `go build ./...`, `go vet ./...`,
  `go test ./... -count=1`, self-check, валидатор каталога и POSIX `sh`
  проверки прошли.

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
