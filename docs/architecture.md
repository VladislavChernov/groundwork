# Состав проекта groundwork

`groundwork` состоит из нескольких независимых по назначению частей. Не каждый
потребитель обязан использовать весь проект.

**Статус ADR-0007:** принято
**Статус ADR-0008:** принято
**Статус ADR-0009:** принято

## Архитектурный SSOT

Этот файл является **архитектурным SSOT**: здесь зафиксированы состав
компонентов, границы слоёв и варианты независимого использования в пределах
инвариантов верхнеуровневого SSOT — [`PROJECT.md`](../PROJECT.md). Иерархия
источников и делегирование зафиксированы ADR-0004
([`decisions/0004-project-ssot.md`](decisions/0004-project-ssot.md)), а
выделение дорожной карты в делегированный SSOT планов — ADR-0009
([`decisions/0009-roadmap-ssot.md`](decisions/0009-roadmap-ssot.md)). История
почему решения были приняты хранится в [`decisions/`](decisions/).

Границы переносимого harness, агентского bootstrap, модуля `docs-links` и
настраиваемого CI watcher зафиксированы ADR-0002
([`decisions/0002-portable-harness-bootstrap.md`](decisions/0002-portable-harness-bootstrap.md)).
Поведенческий контракт этих частей сведён в канонические specs
[`openspec/specs/harness-bootstrap/spec.md`](../openspec/specs/harness-bootstrap/spec.md),
[`harness-docs-links-setup`](../openspec/specs/harness-docs-links-setup/spec.md),
[`ci-watcher`](../openspec/specs/ci-watcher/spec.md) и
[`harness-release`](../openspec/specs/harness-release/spec.md); bundle
`add-portable-harness` принят и перенесён в
[`openspec/changes/archive/2026-12-21-add-portable-harness/`](../openspec/changes/archive/2026-12-21-add-portable-harness/).

Статическая проверка `agents.static` реализована в едином checks CLI. Её
граница принята ADR-0003
([`decisions/0003-agents-static-check.md`](decisions/0003-agents-static-check.md)),
контракт подтверждён 2026-12-22
([`contract-acceptance.md`](../openspec/changes/archive/2026-12-22-add-agents-static/contract-acceptance.md)).
Реализация проверена в CI (PR #45, коммит `a7ab24b`, run
[`51015213432`](https://github.com/VladislavChernov/groundwork/actions/runs/51015213432),
все 14 jobs зелёные) и принята в поставке 2026-12-22. Каноническая
спецификация — [`openspec/specs/agents-static/spec.md`](../openspec/specs/agents-static/spec.md);
bundle перенесён в
[`openspec/changes/archive/2026-12-22-add-agents-static/`](../openspec/changes/archive/2026-12-22-add-agents-static/proposal.md).

Проверка `docs.consistency` принята ADR-0005
([`decisions/0005-docs-consistency-check.md`](decisions/0005-docs-consistency-check.md),
статус: принято); контракт принят 2026-12-23
([`contract-acceptance.md`](../openspec/changes/archive/2026-12-23-add-docs-consistency/contract-acceptance.md)),
реализация, тесты, fixtures и проектный конфиг проверены в CI (PR #47, run
`51341749429`, все 14 jobs зелёные) и приняты в поставке 2026-12-23.
Каноническая спецификация —
[`openspec/specs/docs-consistency/spec.md`](../openspec/specs/docs-consistency/spec.md);
bundle перенесён в
[`openspec/changes/archive/2026-12-23-add-docs-consistency/`](../openspec/changes/archive/2026-12-23-add-docs-consistency/proposal.md).
CLI, релизный пакет и набор CI jobs не меняются. Граница — подкоманда
существующего checks CLI для read-only проверки явного реестра снятых
символов/лексики, probes и исключений без нового бинарника, слоя или
зависимости от harness.

Проверка `docs.freshness` принята ADR-0006
([`decisions/0006-docs-freshness-check.md`](decisions/0006-docs-freshness-check.md),
статус: принято); контракт принят 2026-12-24
([`contract-acceptance.md`](../openspec/changes/archive/2026-12-25-add-docs-freshness/contract-acceptance.md)),
реализация добавлена 2026-12-24 в существующий `groundwork` и проверена в CI
(run `51770214927`, head `82e82a4`, все 14 jobs зелёные, включая
`bootstrap macos`), поставка принята 2026-12-25. Каноническая спецификация —
[`openspec/specs/docs-freshness/spec.md`](../openspec/specs/docs-freshness/spec.md);
bundle перенесён в
[`openspec/changes/archive/2026-12-25-add-docs-freshness/`](../openspec/changes/archive/2026-12-25-add-docs-freshness/proposal.md).
В поставке: подкоманда `docs.freshness`, проектный конфиг
`.groundwork/docs-freshness.json`, тесты, fixtures, публичное описание
`docs/docs-freshness.md` и шаг `Check docs freshness` в CI job
`build, vet, test`. Новый бинарник, слой, релизный пакет и набор CI jobs не
вводятся. Граница — подкоманда существующего checks CLI для read-only проверки
объявленных детерминированных источников значений, утверждений в шапках и
существования локальных целей навигационных таблиц по явному проектному
конфигу без зависимости от harness.

Проверка `adr status` принята ADR-0007
([`decisions/0007-adr-status-check.md`](decisions/0007-adr-status-check.md),
статус: принято); контракт принят 2026-12-25
([`contract-acceptance.md`](../openspec/changes/archive/2026-12-26-add-adr-status/contract-acceptance.md));
OpenSpec bundle —
[`openspec/changes/archive/2026-12-26-add-adr-status/`](../openspec/changes/archive/2026-12-26-add-adr-status/proposal.md).
Реализация добавлена 2026-12-25 в существующий `groundwork`: подкоманда
`adr.status`, пакет `internal/checks/adrstatus/`, тесты и fixtures, проектный
конфиг `.groundwork/adr-status.json`, публичное описание
`docs/docs-adr-status.md` и шаг `Check adr status` в CI job
`build, vet, test`. Implementation review PR #48 выявил blocker перезаписи
`--output` нормализованной цели реестра при `registry_invalid`; blocker закрыт
коммитом `48e722b` с regression-тестами, повторный review —
`APPROVE-WITH-NITS`. CI verification пройдена (PR #48, runs `51927309094` на
`48e722b` и `51927731559` на `7cf6f6b`, все 14 jobs зелёные, включая
`bootstrap macos`; watcher — `state: success`, exit `0`), финальная приёмка
поставки получена 2026-12-26; статус — `implemented`. Каноническая
спецификация — [`openspec/specs/adr-status/spec.md`](../openspec/specs/adr-status/spec.md),
bundle перенесён в архив. Новый бинарник, слой, релизный пакет и набор CI
jobs не вводятся. Граница — подкоманда существующего checks CLI для
read-only проверки жизненного цикла ADR (статусов и словаря, цепочек замен,
реестров решений и статусных утверждений) по явному проектному конфигу без
нового бинарника, слоя или зависимости от harness.

Проверка `docs.asbuilt` принята ADR-0008
([`decisions/0008-docs-asbuilt-check.md`](decisions/0008-docs-asbuilt-check.md),
статус: принято); контракт bundle `add-docs-asbuilt` принят 2026-12-27
([`contract-acceptance.md`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/contract-acceptance.md));
OpenSpec bundle —
[`openspec/changes/archive/2026-12-29-add-docs-asbuilt/`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/proposal.md).
Реализация добавлена 2026-12-29 в существующий `groundwork`: подкоманда
`docs.asbuilt`, пакет `internal/checks/docsasbuilt/`, тесты и fixtures,
проектный конфиг `.groundwork/docs-asbuilt.json`, публичное описание
[`docs/docs-asbuilt.md`](docs-asbuilt.md) и шаг `Check docs asbuilt` в
существующем CI job `build, vet, test`. Implementation review выявил только
bookkeeping-замечания по evidence в задачах 5/6 (исправлены в `bde4ff1`);
повторный review — `APPROVE-WITH-NITS`, блокеров нет. CI verification
пройдена (PR #51, push run `52516197047` и PR run `52516207305`, head
`bde4ff1`, attempt 2 после отмены `bootstrap macos`; все 14 jobs `success`;
watcher — `state: success`, exit `0`), финальная приёмка поставки получена
2026-12-29; статус — `implemented`. Каноническая спецификация —
[`openspec/specs/docs-asbuilt/spec.md`](../openspec/specs/docs-asbuilt/spec.md),
bundle перенесён в архив. Новый бинарник, слой, релизный пакет и набор CI
jobs не вводятся. Граница — подкоманда существующего checks CLI для
read-only проверки as-built ссылок на диапазоны строк по явному проектному
конфигу без нового бинарника, слоя или зависимости от harness.

Если описание в README, отдельной инструкции или change bundle расходится с
этим файлом, сначала уточняется архитектурный SSOT, а затем обновляются
производные документы. Канонический контракт поведения при этом хранится не
здесь, а в `openspec/specs/<capability>/spec.md`.

## Жизненный цикл архитектурного решения

```text
reconnaissance → architecture SSOT/ADR → OpenSpec bundle → contract acceptance
→ implementation → delivery acceptance → canonical spec/archive
```

Архитектурное решение не требуется писать до того, как проблема стала понятна,
но оно MUST быть зафиксировано до создания OpenSpec bundle, который выбирает
новую архитектурную границу или dependency. Если OpenSpec review обнаружил
изменение архитектуры, сначала обновляются SSOT/ADR, затем delta bundle.

## Иерархия источников истины

| Вопрос | SSOT | Что не является SSOT |
|---|---|---|
| Назначение, границы проекта, инварианты, словарь статусов, текущее состояние уровня проекта и релиза, правила приоритета | `PROJECT.md` | README, `concept.md`, `goals.md`, `roadmap.md`, старые заметки |
| Планы частей, их статусы в плане, evidence статусов, этапы и порядок работ | `docs/roadmap.md` — не контракт | README, `concept.md`, `goals.md`, принятый контракт или обещание реализации |
| Текущий состав и границы компонентов, dependency boundaries | `docs/architecture.md` в пределах `PROJECT.md` | README, примеры, старые bundle |
| История архитектурных решений | `docs/decisions/*.md` | commit message без ADR |
| Принятый machine-checkable contract | `openspec/specs/<capability>/spec.md` | active delta и proposal |
| Предлагаемое изменение | `openspec/changes/<slug>/` | код до contract acceptance |
| Фактическое реализованное поведение | код и CI evidence | design/proposal без evidence |
| Публичное объяснение для пользователя | `README.md` и `docs/` | внутренние notes и ignored `review/` |

## Карта компонентов

Пометка «реализовано» означает, что код и проверки добавлены; после финальной
приёмки поставки bundle компонента перенесён в архив, а контракт сведён в
каноническую спецификацию.

```text
groundwork
├── machine-checkable layer
│   └── groundwork CLI (единый бинарник)
│       ├── docs.links
│       ├── profiles and approval bindings
│       ├── self-check (внутренний/опциональный)
│       ├── agents.static (реализовано и принято 2026-12-22, ADR-0003)
│       ├── docs.consistency (реализовано и принято 2026-12-23, ADR-0005)
│       ├── docs.freshness (реализовано и принято 2026-12-25, ADR-0006)
│       ├── adr.status (реализовано и принято 2026-12-26, ADR-0007)
│       └── docs.asbuilt (реализовано и принято 2026-12-29, ADR-0008)
├── portable harness (ADR-0002)
│   ├── BOOTSTRAP.md — агентская инструкция первичной установки
│   ├── каталог частей + manifest.json
│   │   ├── core-rules (обязательный минимум)
│   │   ├── agent adapters (нейтральный baseline + OpenCode)
│   │   ├── docs-links setup skill
│   │   ├── ci-watcher (skill/команда + POSIX hook + бинарник)
│   │   ├── review gate
│   │   └── optional SDD module / presets / examples
│   └── groundwork-ci-watch (отдельный Go-бинарник)
├── authoring guidance
│   └── human/LLM profile authoring
├── repository contract
│   └── OpenSpec proposals, canonical specs and archive
└── delivery/verification
    ├── GitHub Actions CI
    └── per-platform release archives
```

## Части и расположение

| Часть | Назначение | Основные пути | Статус и runtime |
|---|---|---|---|
| **`groundwork` CLI** | Единый checks CLI: подкоманды `docs.links`, `agents.static`, `docs.consistency`, `docs.freshness`, `adr.status`, `docs.asbuilt`, `self-check`, `version`, `help` | `cmd/groundwork/`, `internal/checks/docslinks/`, `internal/checks/agentsstatic/`, `internal/checks/docsconsistency/`, `internal/checks/docsfreshness/`, `internal/checks/adrstatus/`, `internal/checks/docsasbuilt/`, `internal/profile/`, `internal/contract/`, `internal/links/`, `internal/scope/`, `internal/output/`, `internal/selfcheck/` | Реализовано; Go-бинарник, для пользователя portable binary |
| **`docs.links`** | Машинная проверка profile-defined ссылок в документации | `internal/checks/docslinks/`, `docs/docs-links.md`, `docs/profile-schema.md` | Реализовано; вызов `groundwork docs.links` |
| **Profile authoring** | Инструкции человеку и LLM по подготовке draft profile и evidence | `docs/llm-profile-authoring.md`, `docs/profile-schema.md`, `docs/docs-links.md` | Вне runtime; core LLM не вызывает |
| **Self-check** | Регрессионная проверка собственных profiles, fixtures и expected results | `internal/selfcheck/`, `internal/testdata/selfcheck/`, `docs/self-check.md`, CI job `self-check` | Внутренний/опциональный инструмент; подкоманда `groundwork self-check`, не отдельный бинарник |
| **`agents.static`** | Read-only статическая проверка управляемого блока правил в файлах инструкций агента и существования объявленных ссылок по явному проектному конфигу | `internal/checks/agentsstatic/`, `cmd/groundwork/`, `.groundwork/agents-static.json`, `docs/agents-static.md`, CI job `build, vet, test` | Реализовано, проверено в CI и принято 2026-12-22; контракт сведён в [`openspec/specs/agents-static/spec.md`](../openspec/specs/agents-static/spec.md), bundle [`add-agents-static`](../openspec/changes/archive/2026-12-22-add-agents-static/proposal.md) архивирован. Вызов `groundwork agents.static`; без LLM, сети и harness runtime |
| **`docs.consistency`** | Read-only проверка реестра снятых символов/лексики в одном месте, возврата снятого символа, meta-guard «правило ещё ловит» через probes и явных исключений с обнаружением неиспользованных | `internal/checks/docsconsistency/`, `cmd/groundwork/`, `.groundwork/docs-consistency.json`, `docs/docs-consistency.md`, CI job `build, vet, test` | Реализовано, проверено в CI и принято 2026-12-23: ADR-0005 и контракт приняты 2026-12-23 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-23-add-docs-consistency/contract-acceptance.md)); контракт сведён в [`openspec/specs/docs-consistency/spec.md`](../openspec/specs/docs-consistency/spec.md), bundle [`add-docs-consistency`](../openspec/changes/archive/2026-12-23-add-docs-consistency/proposal.md) архивирован |
| **`docs.freshness`** | Read-only проверка объявленных детерминированных источников значений, утверждений в шапках и существования локальных целей навигационных таблиц | `internal/checks/docsfreshness/`, `cmd/groundwork/`, `.groundwork/docs-freshness.json`, `docs/docs-freshness.md`, CI job `build, vet, test` | Реализовано, проверено в CI и принято 2026-12-25: ADR-0006 и контракт приняты 2026-12-24 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-25-add-docs-freshness/contract-acceptance.md)); контракт сведён в [`openspec/specs/docs-freshness/spec.md`](../openspec/specs/docs-freshness/spec.md), bundle [`add-docs-freshness`](../openspec/changes/archive/2026-12-25-add-docs-freshness/proposal.md) архивирован. Вызов `groundwork docs.freshness`; без LLM, сети, git, mtime и harness runtime |
| **`adr.status`** | Read-only проверка жизненного цикла ADR: статусы и словарь, цепочки замен, реестры решений и статусные утверждения по явному проектному конфигу | `internal/checks/adrstatus/`, `cmd/groundwork/`, `.groundwork/adr-status.json`, `docs/docs-adr-status.md`, CI job `build, vet, test` | Реализовано, проверено в CI и принято 2026-12-26: ADR-0007 и контракт приняты 2026-12-25 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-26-add-adr-status/contract-acceptance.md)); контракт сведён в [`openspec/specs/adr-status/spec.md`](../openspec/specs/adr-status/spec.md), bundle [`add-adr-status`](../openspec/changes/archive/2026-12-26-add-adr-status/proposal.md) архивирован. Вызов `groundwork adr.status`; read-only, без LLM, сети, git, mtime, внешних команд и harness runtime |
| **`docs.asbuilt`** | Read-only проверка as-built ссылок на диапазоны строк исходников как evidence по явному проектному конфигу; смысл ссылки не проверяется | `internal/checks/docsasbuilt/`, `cmd/groundwork/`, `.groundwork/docs-asbuilt.json`, `docs/docs-asbuilt.md`, CI job `build, vet, test` | Реализовано, проверено в CI и принято 2026-12-29: ADR-0008 ([`0008-docs-asbuilt-check.md`](decisions/0008-docs-asbuilt-check.md)) и контракт приняты 2026-12-27 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/contract-acceptance.md)); контракт сведён в [`openspec/specs/docs-asbuilt/spec.md`](../openspec/specs/docs-asbuilt/spec.md), bundle [`add-docs-asbuilt`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/proposal.md) архивирован. Вызов `groundwork docs.asbuilt`; read-only, без LLM, сети, git, mtime, внешних команд и harness runtime; CLI, релизный пакет и набор CI jobs не меняются |
| **`core-rules`** | Обязательный минимум обобщённых переносимых правил | каталог частей harness (`harness/core-rules/…`) | Реализовано в v0.4.0 (ADR-0002) |
| **Agent adapters** | Нейтральный baseline и OpenCode-адаптер; честное описание ограничений | `harness/adapters/…`, `.opencode/` | Реализовано в v0.4.0 (ADR-0002) |
| **`docs-links` setup skill** | Агентская настройка `docs.links` под проект: поиск семейств, черновик `profile.json`, запуск проверки и помощь с approval | `harness/docs-links/…` (Markdown + шаблон профиля), `.opencode/skills/docs-links/` | Реализовано в v0.4.0 (ADR-0002) |
| **`ci-watcher`** | Отдельный скилл/модуль работы с репозиторием: skill/команда + POSIX hook + бинарник watcher + проектный конфиг | `harness/ci-watcher/…`, `cmd/groundwork-ci-watch/`, `internal/ciwatch/`, `.groundwork/ci-watch.json`, `.githooks/pre-push` | Реализовано в v0.4.0 (ADR-0002) |
| **`BOOTSTRAP.md` и каталог частей** | Agent-facing первичная установка/настройка выбранных частей; `manifest.json` для валидации | `BOOTSTRAP.md`, `harness/manifest.json`, `internal/harnesscatalog/`, `tools/harness-validate/` | Реализовано в v0.4.0 (ADR-0002) |
| **Review gate** | Опциональное явное консультативное ревью OpenSpec change bundle | `harness/review-gate/…`, `.opencode/commands/review-change.md`, `.opencode/agents/gate-reviewer.md`, `docs/harness/` | Реализовано для OpenCode; входит в harness-части как `review-gate`, не влияет на checks core |
| **OpenSpec contract** | Предложения, канонические требования, acceptance и архив bundle | `openspec/project.md`, `openspec/changes/`, `openspec/specs/` | Процесс проекта; не runtime-зависимость |
| **CI и delivery** | Форматирование, build, vet, tests, self-check, cross-build, релизные архивы, SHA256SUMS и bootstrap-матрица | `.github/workflows/verify.yml`, `scripts/*.sh`, `VERSION`, `CHANGELOG.md`, release records | GitHub Actions; локальный Go нужен только для разработки/сборки из исходников |

## Машиночитаемый слой: единый `groundwork`

`groundwork` остаётся одним исполняемым файлом с подкомандами. Разделение
`cmd/groundwork` на отдельные бинарники `docs.links` и `self-check` не
планируется и отменено (ADR-0002). Внутренние пакеты (`internal/checks/docslinks`,
`internal/checks/agentsstatic`, `internal/checks/docsconsistency`,
`internal/checks/docsfreshness`, `internal/checks/adrstatus`,
`internal/checks/docsasbuilt`, `internal/selfcheck`, `internal/profile`,
`internal/links`, `internal/scope`, `internal/output`) остаются модульными, но
это внутренняя структура, а не публичный контракт отдельных бинарников.

- `groundwork docs.links` — основной пользовательский сценарий проверки
  профиля; не зависит от harness.
- `groundwork self-check` — явная регрессионная проверка repository-owned
  manifest/фикстур. Это внутренний/опциональный инструмент владельца профиля
  или продвинутого пользователя; он не является отдельным релизным бинарником
  и не запускается автоматически из `docs.links`.
- `groundwork agents.static` (реализовано и принято 2026-12-22) —
  статическая проверка управляемого блока правил в `targets` против
  `canonical_source` и существования `references` по явному конфигу проекта.
  Read-only, без LLM, сети, запуска генераторов и зависимости от harness.
- `groundwork docs.consistency` (реализовано и принято 2026-12-23, ADR-0005)
  — подкоманда для проверки реестра снятых символов/лексики, probes и
  исключений по явному проектному конфигу. Read-only, без LLM, сети и
  зависимости от harness.
- `groundwork docs.freshness` (реализовано и принято 2026-12-25, ADR-0006) —
  подкоманда для проверки объявленных источников значений, утверждений в
  шапках и существования локальных целей навигационных таблиц по явному
  проектному конфигу. Read-only, без LLM, сети, git, mtime, внешних команд и
  зависимости от harness.
- `groundwork adr.status` (реализовано и принято 2026-12-26, ADR-0007) —
  подкоманда для проверки статусов и словаря ADR, цепочек замен, реестров
  решений и статусных утверждений по явному проектному конфигу. Read-only, без
  LLM, сети, git, mtime, внешних команд и зависимости от harness.
- `groundwork docs.asbuilt` (реализовано и принято 2026-12-29, ADR-0008) —
  подкоманда для проверки as-built ссылок на диапазоны строк по явному
  проектному конфигу. Read-only, без LLM, сети, git, mtime, внешних команд и
  зависимости от harness; цель читается как байты для подсчёта строк, смысл
  ссылок не проверяется.

## Переносимый harness

Harness — это набор частей, из которых агент по инструкции `BOOTSTRAP.md`
собирает рабочую конфигурацию под проект и агента. Отдельного Go-установщика,
CLI-движка установки и мастера-бинарника нет.

### `BOOTSTRAP.md` и каталог частей

- `BOOTSTRAP.md` лежит в корне репозитория и релизного пакета; на него
  ссылается `README.md`.
- Каталог частей состоит из папок частей с `README.md` (что это, зачем нужно,
  зависимости, конфликты, устанавливаемые файлы, параметры) и одного общего
  `manifest.json` для валидации путей, зависимостей и конфликтов в CI.
- Агент молча определяет окружение и выводит короткую сводку с рекомендованным
  набором по умолчанию; одним сообщением показывает список частей с «зачем
  нужно» и выбранным по умолчанию и спрашивает подтверждение или корректировку.
  Пошагового опроса по каждому файлу нет.
- До записи агент показывает план (dry-run): выбранные части, зависимости и
  конфликты, целевые пути и коллизии. Затем применяет выбранное файловыми,
  git- и shell-командами, настраивает адаптер/конфиг/hooks, выполняет
  пост-проверку и выдаёт итоговый отчёт.
- Обязательный минимум установки — только `core-rules`. Остальные части
  опциональны и не выбираются молча.
- Lifecycle отсутствует: нет `doctor`, `update`, `uninstall`, манифеста
  установленного состояния и управления установленными частями после
  первичной установки. Повторный запуск — новая первичная установка с тем же
  контрактом конфликтов.
- Молчаливая перезапись запрещена. При существующих файлах агент показывает
  конфликт/diff и предлагает управляемый блок
  (`<!-- harness:start --> ... <!-- harness:end -->`), слияние или отказ.
  Если безопасное семантическое слияние типа/формата файла не поддерживается,
  bootstrap отказывает до записи, не заменяя файл целиком. Повторный запуск с
  совпадающими файлами идемпотентен.

### Части harness

- **`core-rules`** — обязательный минимум обобщённых, проверенных на практике
  правил. Стеко- и процессо-специфичные правила вынесены в опциональные части
  и presets; машинные пути и учебный контекст не входят.
- **Адаптеры агентов** — нейтральное ядро не зависит от OpenCode;
  OpenCode-адаптер даёт максимальную интеграцию, другие агенты получают
  нейтральный baseline с явным описанием ограничений. В документации указано,
  что harness изначально проектировался под OpenCode.
- **`docs-links` setup skill** — Markdown-скилл/инструкция для агента и шаблон
  `profile.json`. Отдельного Go-конфигуратора нет. Агент сканирует `docs/` и
  `.md`-файлы проекта, находит паттерны внутренних ссылок и файлы-реестры,
  показывает семейства ссылок человеку и предлагает сгенерировать
  `profile.json`, запускает `groundwork docs.links`, помогает разобраться с
  первыми `unscanned_reference` и порядком approval, а с согласия человека
  добавляет шаг проверки в CI. Скилл не одобряет профиль сам.
- **`ci-watcher`** — отдельный скилл/модуль работы с репозиторием: Markdown
  skill/команда + POSIX-обёртка hook + отдельный Go-бинарник
  `groundwork-ci-watch` + проектный конфиг. Workflow, обязательные jobs,
  remote, polling/таймауты и пути отчётов задаются проектным конфигом/CLI;
  hook и команда только передают параметры/конфиг. Зашитых workflow `verify`
  и списка jobs нет. Для репозитория `groundwork` проектный конфиг
  `.groundwork/ci-watch.json` воспроизводит актуальные display names всех 14
  jobs `verify.yml`, включая cross-compile, release и bootstrap jobs.
- **SDD-модуль** — опциональный модуль с настраиваемым layout change bundle;
  ядро не привязано к `openspec/`.
- **Review gate** — существующая harness-часть для OpenCode; может входить в
  каталог частей как опциональный модуль, но checks core от неё не зависит.

## Релизный пакет и цели

Поддерживаются 6 целей: `linux/amd64`, `linux/arm64`, `windows/amd64`,
`windows/arm64`, `darwin/amd64`, `darwin/arm64`.

На каждую цель публикуется один архив
`groundwork-<version>-<os>-<arch>.tar.gz` (для Windows — `.zip`). Внутри:
бинарники `groundwork` и `groundwork-ci-watch`, `BOOTSTRAP.md`, каталог частей
с `manifest.json`, документация и лицензия. Версия единая для всего релиза
(checks CLI, watcher и harness-материалы). Итого на 6 целей — 12 бинарных
артефактов до `SHA256SUMS`; lifecycle-бинарников и Go-установщика нет.

Пакет должен работать без Go, Python, Docker, Node и PowerShell. Если агент
работает из распакованного архива, бинарники берутся локально из пакета. Если
из клона репозитория и бинарников нет в `PATH`, агент скачивает готовые
бинарники под текущую ОС/архитектуру из GitHub Releases доступным ему
HTTP-способом; при отсутствии сети выдаётся явная инструкция для ручной
загрузки.

## Минимальные варианты использования

### Нужен только `docs.links`

Используйте portable binary `groundwork` и профиль по `docs/profile-schema.md`:

```sh
./groundwork docs.links --profile path/to/profile.json
```

Для разработки или сборки из исходников нужны `cmd/groundwork/` и
`internal/`-пакеты checks-слоя. Harness не является runtime-зависимостью
`docs.links`.

### Нужен только self-check

`groundwork self-check --manifest path/to/manifest.json` — явная проверка
repository-owned manifest и фикстур. Это внутренний/опциональный инструмент
владельца репозитория или продвинутого пользователя; отдельного бинарника и
универсального пользовательского сканера без собственного manifest нет.
Обычный `docs.links` scan не запускает self-check автоматически.

### Нужна только статическая проверка `agents.static`

Достаточно того же portable binary `groundwork` и явного проектного конфига
(по умолчанию `.groundwork/agents-static.json`):

```sh
./groundwork agents.static --config path/to/agents-static.json
```

Проверка читает только объявленные конфигом файлы, не зависит от harness,
bootstrap, watcher или сети и не запускает генераторы. Границы зафиксированы в
ADR-0003 и `contract-acceptance.md`, детали — в
[`docs/agents-static.md`](agents-static.md); CI verification пройдена,
поставка принята 2026-12-22, canonical spec —
[`openspec/specs/agents-static/spec.md`](../openspec/specs/agents-static/spec.md),
bundle архивирован.

### Нужна только проверка `docs.consistency`

Достаточно того же portable binary `groundwork` и явного проектного конфига
(по умолчанию `.groundwork/docs-consistency.json`):

```sh
./groundwork docs.consistency --config path/to/docs-consistency.json
```

Проверка читает только конфиг, каталоги под эффективным корнем и выбранные
исходные файлы; она не зависит от harness, bootstrap, watcher или сети и не
запускает внешние команды. Границы зафиксированы в ADR-0005 и
`contract-acceptance.md`, детали — в
[`docs/docs-consistency.md`](docs-consistency.md). Поставка принята 2026-12-23;
canonical spec —
[`openspec/specs/docs-consistency/spec.md`](../openspec/specs/docs-consistency/spec.md),
bundle архивирован в
[`openspec/changes/archive/2026-12-23-add-docs-consistency/`](../openspec/changes/archive/2026-12-23-add-docs-consistency/proposal.md).

### Нужна только проверка `docs.freshness`

Достаточно того же portable binary `groundwork` и явного проектного конфига
(по умолчанию `.groundwork/docs-freshness.json`):

```sh
./groundwork docs.freshness --config path/to/docs-freshness.json
```

Проверка читает только конфиг и объявленные им источники, утверждения и
навигационные таблицы; она не зависит от harness, bootstrap, watcher, сети, git
и mtime и не запускает внешние команды. Границы зафиксированы в ADR-0006 и
`contract-acceptance.md`, детали — в
[`docs/docs-freshness.md`](docs-freshness.md). Поставка принята 2026-12-25;
canonical spec —
[`openspec/specs/docs-freshness/spec.md`](../openspec/specs/docs-freshness/spec.md),
bundle архивирован в
[`openspec/changes/archive/2026-12-25-add-docs-freshness/`](../openspec/changes/archive/2026-12-25-add-docs-freshness/proposal.md).

### Нужна только проверка `adr.status`

Достаточно того же portable binary `groundwork` и явного проектного конфига
(по умолчанию `.groundwork/adr-status.json`):

```sh
./groundwork adr.status --config path/to/adr-status.json
```

Проверка читает только конфиг, эффективный корень и объявленные им ADR,
реестры решений и файлы статусных утверждений; она не читает и не исполняет
содержимое целей ссылок реестра, не зависит от harness, bootstrap, watcher,
сети, git и mtime и не запускает внешние команды. Границы зафиксированы в
ADR-0007 и `contract-acceptance.md`, детали — в
[`docs/docs-adr-status.md`](docs-adr-status.md). Поставка принята 2026-12-26;
canonical spec —
[`openspec/specs/adr-status/spec.md`](../openspec/specs/adr-status/spec.md),
bundle архивирован в
[`openspec/changes/archive/2026-12-26-add-adr-status/`](../openspec/changes/archive/2026-12-26-add-adr-status/proposal.md).

### Нужна только проверка `docs.asbuilt`

Достаточно того же portable binary `groundwork` и явного проектного конфига
(по умолчанию `.groundwork/docs-asbuilt.json`):

```sh
./groundwork docs.asbuilt --config path/to/docs-asbuilt.json
```

Проверка читает только конфиг, эффективный корень, объявленные документы и
цели найденных ссылок; содержимое целей читается как байты для подсчёта строк
и не исполняется. Она не зависит от harness, bootstrap, watcher, сети и git и
не запускает внешние команды. Границы зафиксированы в ADR-0008
([`decisions/0008-docs-asbuilt-check.md`](decisions/0008-docs-asbuilt-check.md),
статус: принято); контракт bundle `add-docs-asbuilt` принят 2026-12-27
([`contract-acceptance.md`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/contract-acceptance.md)).
Реализация добавлена 2026-12-29: подкоманда `docs.asbuilt`, пакет
`internal/checks/docsasbuilt/`, тесты и fixtures, проектный конфиг
`.groundwork/docs-asbuilt.json`, публичное описание
[`docs/docs-asbuilt.md`](docs-asbuilt.md) и шаг `Check docs asbuilt` в
существующем CI job `build, vet, test`. Поставка принята 2026-12-29; canonical
spec —
[`openspec/specs/docs-asbuilt/spec.md`](../openspec/specs/docs-asbuilt/spec.md),
bundle архивирован в
[`openspec/changes/archive/2026-12-29-add-docs-asbuilt/`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/proposal.md).
Новый бинарник, слой, релизный пакет и набор CI jobs не вводятся.

### Нужен только `ci-watcher`

Модуль `ci-watcher` можно взять/установить отдельно от остальных частей
harness: он состоит из skill/команды, POSIX hook (опционально) и отдельного
бинарника `groundwork-ci-watch` с проектным конфигом. Watcher не вызывает
`BOOTSTRAP.md` и не зависит от него; bootstrap может поставить модуль как
набор файлов. Требуются GitHub Actions, сеть/GitHub и credentials; для
не-GitHub CI возвращается явный отказ `provider not supported`.

### Нужен переносимый harness

Агент читает `BOOTSTRAP.md`, определяет окружение, показывает рекомендованный
набор (минимум — `core-rules`) и устанавливает выбранные части: адаптер
агента, `docs-links` setup skill, `ci-watcher`, SDD и/или presets. Установка —
это файлы и инструкции; исполняемого движка установки и lifecycle нет.

### Нужны инструкции для authoring

Достаточно читать:

```text
docs/llm-profile-authoring.md
docs/profile-schema.md
docs/docs-links.md
```

Это workflow подготовки draft/evidence. Он не вызывает LLM из Go runtime и не
выставляет human approval самостоятельно.

## Границы независимости

- Checks core (`groundwork`: `docs.links`, `agents.static`, `docs.consistency`,
  `docs.freshness`, `adr.status`, `docs.asbuilt`, `self-check`) не зависит от
  harness, bootstrap-материалов, watcher или адаптеров.
- `agents.static` (реализовано) не зависит от harness runtime, OpenCode, сети
  или LLM; `canonical_source`, `markers`, `targets` и `references` задаются
  только проектным конфигом, а не значениями по умолчанию ядра.
- `docs.consistency` (реализовано и принято 2026-12-23, ADR-0005) —
  read-only подкоманда того же checks CLI без зависимости
  от harness runtime, сети, LLM и внешних команд; реестр, область, селекторы и
  исключения задаются только проектным конфигом.
- `docs.freshness` (реализовано и принято 2026-12-25, ADR-0006) — read-only
  подкоманда того же checks CLI без зависимости от harness runtime, сети, LLM,
  git, mtime и внешних команд; источники, утверждения и навигационные таблицы
  задаются только проектным конфигом.
- `adr.status` (реализовано и принято 2026-12-26, ADR-0007) — read-only
  подкоманда того же checks CLI без зависимости от harness runtime, сети, LLM,
  git, mtime и внешних команд; префиксы, словарь, ADR, реестры и статусные
  утверждения задаются только проектным конфигом, а содержимое целей ссылок
  реестра не читается и не исполняется.
- `docs.asbuilt` (реализовано и принято 2026-12-29, ADR-0008) — read-only
  подкоманда того же checks CLI без зависимости от harness runtime, сети, LLM,
  git, mtime и внешних команд; объявленные документы, суффиксы источников и
  корень задаются только проектным конфигом, а цели читаются как байты для
  подсчёта строк.
- Harness может вызывать checks CLI или watcher как отдельные процессы, но
  checks core не вызывает harness.
- `groundwork-ci-watch` не зависит от bootstrap-инструкции; bootstrap может
  поставить его как файл, но не является его runtime-зависимостью.
- `docs-links` setup skill использует `groundwork docs.links` как отдельный
  процесс и не заменяет approval-контракт профиля.
- Profile-defined families, syntax, catalogs и resolution rules не являются
  hardcoded defaults core.
- Portable binary — основной способ использования machine-checkable слоя без
  локального Go.
- OpenSpec и release evidence описывают процесс проекта; они не являются
  runtime-зависимостями CLI.
- GitHub Actions — первый и единственный поддерживаемый CI-провайдер первой
  версии; других провайдеров и абстракций над ними нет.

## Runtime-предпосылки

- `git` и POSIX `sh` (включая `sh` из Git for Windows) проверяются на preflight
  всегда.
- Сеть, доступ к GitHub и credentials (`GH_TOKEN`/`GITHUB_TOKEN` или
  `git credential fill`) проверяются только при выборе `ci-watcher`.
- Go-бинарники самодостаточны: не требуют Go, Python, Docker, Node, `curl` или
  `jq` во время работы. Hooks — POSIX `sh`; PowerShell не используется в
  harness-скриптах и hooks.

## Что не является отдельным runtime-компонентом

- `PROJECT.md` — верхнеуровневый SSOT проекта; не runtime-компонент;
- `README.md` и `docs/` — документация;
- `openspec/` — контракт и история изменений;
- `.github/workflows/` — CI automation;
- `review/` — локальные ignored process reports, не публикуемый продуктовый
  каталог;
- внешняя portability validation — evidence для ограниченного claim, а не
  обязательная runtime-функция;
- Go-установщик, CLI-движок установки, `doctor`/`update`/`uninstall` и
  манифест установленного состояния — отсутствуют по решению (ADR-0002).
