# groundwork

`groundwork` — независимый MIT-проект, собирающий переносимые практики работы с
любой LLM: workflow harness (правила, skills, human gates) и machine-checkable
слой (checks, profiles, evidence).

В v0.5.0 machine-checkable слой дополнен подкомандой `docs.asbuilt` —
read-only проверкой as-built ссылок на диапазоны строк. В v0.4.0 добавлен
переносимый harness с каталогом частей [`harness/`](harness/README.md),
агентской инструкцией первичной установки [`BOOTSTRAP.md`](BOOTSTRAP.md),
модулем настройки `docs.links`, адаптерами агентов, SDD/presets и отдельным
настраиваемым бинарником `groundwork-ci-watch`. Machine-checkable слой остаётся
единым checks CLI
`groundwork` с подкомандами [`docs.links`](docs/docs-links.md),
[`agents.static`](docs/agents-static.md), [`docs.consistency`](docs/docs-consistency.md),
[`docs.freshness`](docs/docs-freshness.md), [`adr.status`](docs/docs-adr-status.md),
[`docs.asbuilt`](docs/docs-asbuilt.md), `self-check`, `version` и `help`.

**Статус ADR-0007:** принято
**Статус ADR-0008:** принято

## Статус

- Релиз `v0.5.0` опубликован 2026-12-30: версия `0.5.0` включает принятую
  поставку `docs.asbuilt`, а также `agents.static`, `docs.consistency`,
  `docs.freshness`, `adr.status` и интегрированные исправления review.
  GitHub Release:
  [`v0.5.0`](https://github.com/VladislavChernov/groundwork/releases/tag/v0.5.0)
  — 6 архивов и `SHA256SUMS`; сборка — push run `52732138519` (merge PR #52
  `4280458`, все 14 jobs зелёные); tag `v0.5.0` указывает на `aae144e`.
- Реализация v0.4.0 проверена в GitHub Actions: `gofmt`, `go vet`,
  `go test ./...`, self-check, валидация каталога частей, кросс-сборка двух
  бинарников под 6 целей, проверка релизных архивов и bootstrap-матрица
  Linux/Windows/macOS (PR #42, PR #43 и push-прогоны в `main`, все 14 jobs
  зелёные). Релиз опубликован:
  [`v0.4.0`](https://github.com/VladislavChernov/groundwork/releases/tag/v0.4.0).
- Подкоманда `agents.static` добавлена в единый `groundwork` и CI job
  `build, vet, test`; pull_request run
  [`51015213432`](https://github.com/VladislavChernov/groundwork/actions/runs/51015213432)
  (PR #45, коммит `a7ab24b`) прошёл все 14 jobs, watcher подтвердил `success`.
  Финальная приёмка поставки получена 2026-12-22: delta сведена в
  [`openspec/specs/agents-static/spec.md`](openspec/specs/agents-static/spec.md),
  bundle перенесён в
  [`openspec/changes/archive/2026-12-22-add-agents-static/`](openspec/changes/archive/2026-12-22-add-agents-static/proposal.md).
- Подкоманда `docs.consistency` добавлена в единый `groundwork`: реализация,
  тесты, fixtures, проектный конфиг `.groundwork/docs-consistency.json` и шаг
  `Check docs consistency` в существующем CI job `build, vet, test`.
  CI-прогон run `51341749429` (PR #47, коммит `c839ce4`) завершён успешно:
  все 14 jobs зелёные, включая `bootstrap macos`; watcher вернул
  `state: success`, exit `0`. Финальная приёмка поставки получена 2026-12-23:
  delta сведена в
  [`openspec/specs/docs-consistency/spec.md`](openspec/specs/docs-consistency/spec.md),
  bundle перенесён в
  [`openspec/changes/archive/2026-12-23-add-docs-consistency/`](openspec/changes/archive/2026-12-23-add-docs-consistency/proposal.md);
  статус — `implemented`.
- Подкоманда `docs.freshness` добавлена в единый `groundwork`: реализация,
  тесты, fixtures, проектный конфиг `.groundwork/docs-freshness.json`, реестр
  [`docs/decisions/README.md`](docs/decisions/README.md), публичное описание
  [`docs/docs-freshness.md`](docs/docs-freshness.md) и шаг
  `Check docs freshness` в существующем CI job `build, vet, test`.
  CI-прогон run `51770214927` (head `82e82a4`) завершён успешно: все 14 jobs
  зелёные, включая `bootstrap macos`; watcher вернул `state: success`, exit
  `0`. Финальная приёмка поставки получена 2026-12-25: delta сведена в
  [`openspec/specs/docs-freshness/spec.md`](openspec/specs/docs-freshness/spec.md),
  bundle перенесён в
  [`openspec/changes/archive/2026-12-25-add-docs-freshness/`](openspec/changes/archive/2026-12-25-add-docs-freshness/proposal.md);
  статус — `implemented`.
- Подкоманда `adr.status` добавлена в единый `groundwork`: реализация, тесты,
  fixtures, проектный конфиг `.groundwork/adr-status.json`, публичное описание
  [`docs/docs-adr-status.md`](docs/docs-adr-status.md) и шаг `Check adr status`
  в существующем CI job `build, vet, test`. Implementation review PR #48
  выявил blocker: `--output` мог перезаписать нормализованную цель ссылки
  реестра при `registry_invalid`; исправлено коммитом `48e722b` с
  regression-тестами, повторный review — `APPROVE-WITH-NITS`, блокеров нет.
  CI-прогоны: run `51927309094` (head `48e722b`) и run `51927731559` (head
  `7cf6f6b`) завершены успешно — все 14 jobs зелёные, включая
  `bootstrap macos`; watcher вернул `state: success`, exit `0`. Финальная
  приёмка поставки получена 2026-12-26: delta сведена в
  [`openspec/specs/adr-status/spec.md`](openspec/specs/adr-status/spec.md),
  bundle перенесён в
  [`openspec/changes/archive/2026-12-26-add-adr-status/`](openspec/changes/archive/2026-12-26-add-adr-status/proposal.md);
  статус — `implemented`. Новый бинарник, слой, релизный артефакт и набор CI
  jobs не вводятся.
- `docs.asbuilt` — `implemented`: ADR-0008
  ([`docs/decisions/0008-docs-asbuilt-check.md`](docs/decisions/0008-docs-asbuilt-check.md),
  статус: принято) и контракт bundle `add-docs-asbuilt` приняты 2026-12-27
  ([`contract-acceptance.md`](openspec/changes/archive/2026-12-29-add-docs-asbuilt/contract-acceptance.md)).
  Реализация добавлена 2026-12-29 в единый `groundwork`: подкоманда
  `docs.asbuilt`, пакет `internal/checks/docsasbuilt/`, тесты и fixtures,
  проектный конфиг `.groundwork/docs-asbuilt.json`, публичное описание
  [`docs/docs-asbuilt.md`](docs/docs-asbuilt.md) и шаг `Check docs asbuilt` в
  существующем CI job `build, vet, test`. Implementation review выявил только
  bookkeeping-замечания по evidence в задачах 5/6 (исправлены в `bde4ff1`),
  повторный review — `APPROVE-WITH-NITS`, блокеров нет. CI verification
  пройдена (PR #51, push run `52516197047` и PR run `52516207305`, head
  `bde4ff1`, attempt 2 после отмены `bootstrap macos`; все 14 jobs `success`;
  watcher — `state: success`, exit `0`), финальная приёмка поставки получена
  2026-12-29: delta сведена в
  [`openspec/specs/docs-asbuilt/spec.md`](openspec/specs/docs-asbuilt/spec.md),
  bundle перенесён в
  [`openspec/changes/archive/2026-12-29-add-docs-asbuilt/`](openspec/changes/archive/2026-12-29-add-docs-asbuilt/proposal.md).
  Новый бинарник, слой, релизный артефакт и набор CI jobs не вводятся.
- Пользовательский runtime поставляется как portable binaries: устанавливать
  Go, Python, Docker, Node, `curl` или `jq` не требуется. Hooks и harness-скрипты
  используют POSIX `sh`, включая `sh` из Git for Windows.
- Поддерживаются цели `linux/amd64`, `linux/arm64`, `windows/amd64`,
  `windows/arm64`, `darwin/amd64`, `darwin/arm64`.
- На каждую цель релиз содержит один архив
  `groundwork-<version>-<os>-<arch>.tar.gz` (для Windows — `.zip`) с двумя
  бинарниками `groundwork` и `groundwork-ci-watch`, `BOOTSTRAP.md`, каталогом
  `harness/` (`manifest.json`), `README.md`, `docs/` и `LICENSE.md`; рядом
  публикуется `SHA256SUMS`. Итого 12 бинарных артефактов до контрольных сумм.
- Разработка ведётся на Go; локальный Go нужен только для сборки из исходников.
- Лицензия — **MIT**.

## Концепт и глобальный план

Единый SSOT проекта — [`PROJECT.md`](PROJECT.md): назначение, границы,
инварианты, статусы и иерархия источников истины. Общая картина проекта,
возможные части и порядок вертикальных срезов зафиксированы в
[`docs/concept.md`](docs/concept.md). Детальная карта исходных проверок и их
статусов — в [`docs/goals.md`](docs/goals.md). Выбран путь
развития полного anti-drift toolkit: `docs.links` реализован глубоко,
`agents.static` реализован, проверен в CI и принят в поставке 2026-12-22;
`docs.consistency` — `implemented`: ADR-0005 и контракт приняты 2026-12-23
([`contract-acceptance.md`](openspec/changes/archive/2026-12-23-add-docs-consistency/contract-acceptance.md)),
реализация проверена в CI (PR #47, run `51341749429`, все 14 jobs зелёные) и
принята в поставке 2026-12-23; каноническая спецификация —
[`openspec/specs/docs-consistency/spec.md`](openspec/specs/docs-consistency/spec.md),
bundle перенесён в
[`openspec/changes/archive/2026-12-23-add-docs-consistency/`](openspec/changes/archive/2026-12-23-add-docs-consistency/proposal.md).
`docs.freshness` — `implemented`: контракт зафиксирован 2026-12-24
([`contract-acceptance.md`](openspec/changes/archive/2026-12-25-add-docs-freshness/contract-acceptance.md)),
ADR-0006 (статус: принято), реализация проверена в CI (run `51770214927`, head
`82e82a4`, все 14 jobs зелёные) и принята в поставке 2026-12-25; каноническая
спецификация —
[`openspec/specs/docs-freshness/spec.md`](openspec/specs/docs-freshness/spec.md),
bundle перенесён в
[`openspec/changes/archive/2026-12-25-add-docs-freshness/`](openspec/changes/archive/2026-12-25-add-docs-freshness/proposal.md).
`adr status` — `implemented`: ADR-0007
([`docs/decisions/0007-adr-status-check.md`](docs/decisions/0007-adr-status-check.md),
статус: принято) и контракт приняты 2026-12-25
([`contract-acceptance.md`](openspec/changes/archive/2026-12-26-add-adr-status/contract-acceptance.md)),
реализация добавлена в единый `groundwork` (подкоманда `adr.status`, проектный
конфиг, тесты, fixtures, публичное описание
[`docs/docs-adr-status.md`](docs/docs-adr-status.md) и шаг в существующем CI job
`build, vet, test`), review fix `48e722b` и CI-прогоны `51927309094`/`51927731559`
(все 14 jobs зелёные, включая `bootstrap macos`) подтвердили поставку, финальная
приёмка получена 2026-12-26; каноническая спецификация —
[`openspec/specs/adr-status/spec.md`](openspec/specs/adr-status/spec.md), bundle
перенесён в
[`openspec/changes/archive/2026-12-26-add-adr-status/`](openspec/changes/archive/2026-12-26-add-adr-status/proposal.md).
`docs.asbuilt` — `implemented`: ADR-0008
([`docs/decisions/0008-docs-asbuilt-check.md`](docs/decisions/0008-docs-asbuilt-check.md),
статус: принято) и контракт bundle `add-docs-asbuilt` приняты 2026-12-27
([`contract-acceptance.md`](openspec/changes/archive/2026-12-29-add-docs-asbuilt/contract-acceptance.md));
реализация добавлена 2026-12-29 (подкоманда, конфиг, тесты, fixtures,
[`docs/docs-asbuilt.md`](docs/docs-asbuilt.md) и шаг CI), CI verification
пройдена (PR #51, run `52516207305`, все 14 jobs `success`), финальная приёмка
поставки получена 2026-12-29; каноническая спецификация —
[`openspec/specs/docs-asbuilt/spec.md`](openspec/specs/docs-asbuilt/spec.md),
bundle перенесён в
[`openspec/changes/archive/2026-12-29-add-docs-asbuilt/`](openspec/changes/archive/2026-12-29-add-docs-asbuilt/proposal.md).
Остальные две проверки (`gate`,
`instrument check`) запланированы. Контракт `agents.static` принят
пользователем 2026-12-22
(ADR-0003, bundle
[`openspec/changes/archive/2026-12-22-add-agents-static/`](openspec/changes/archive/2026-12-22-add-agents-static/proposal.md)).

## Слои

- **Harness** — workflow, правила, skills, reviewer и human gates. Он может
  вызывать проверки и watcher как отдельные процессы, но не является их
  runtime-зависимостью.
- **Machine-checkable слой** — checks, profiles и evidence. Проверки
  запускаются автономно: из CLI, CI или другого harness.

Запуск review gate выполняется только по явной команде
[`/review-change`](docs/harness/review-gate.md); автоматического ревью всех
изменений нет. `groundwork-ci-watch` не зависит от `BOOTSTRAP.md`, а checks core
не зависит от harness.

Ядро не содержит встроенных предметных семейств. Всё, что относится к
конкретному репозиторию, задаётся его профилем.

## Первичная установка harness

Отдельного Go-установщика, мастера установки и lifecycle-команд (`doctor`,
`update`, `uninstall`) нет. Агент читает [`BOOTSTRAP.md`](BOOTSTRAP.md),
показывает рекомендованный набор (обязательный минимум — `core-rules` и один
адаптер), согласует выбор одним сообщением, выполняет dry-run и применяет
выбранные части файловыми, git- и shell-командами. Опциональные части:
`docs-links` setup skill, `ci-watcher`, review gate, SDD-модуль и presets.
Каталог частей, их зависимости и конфликты описаны в
[`harness/manifest.json`](harness/manifest.json) и
[`harness/README.md`](harness/README.md).

Harness изначально проектировался под OpenCode. OpenCode-адаптер даёт
максимальную интеграцию (слэш-команды `/ci-watch`, `/review-change`, skills и
ограниченные permissions субагента `gate-reviewer`); нейтральный адаптер
поставляет общий baseline и прямые запуски CLI с явно описанными ограничениями.

## Быстрый старт

Собрать бинарники из исходников:

```sh
go build -o groundwork ./cmd/groundwork
go build -o groundwork-ci-watch ./cmd/groundwork-ci-watch
```

В релизном архиве оба бинарника уже лежат в корне рядом с `BOOTSTRAP.md`; на
Windows используйте `groundwork.exe` и `groundwork-ci-watch.exe`.

Запустить проверку по профилю:

```sh
./groundwork docs.links --profile path/to/profile.json
```

Без `--profile` используется `.groundwork/profile.json` относительно текущего
каталога. Результат — JSON в stdout. Флаги:

| Флаг | Смысл |
|---|---|
| `--profile <path>` | Профиль проверки (по умолчанию `.groundwork/profile.json`). |
| `--root <path>` | Явный корень; приоритетнее корня из профиля и discovery. |
| `--output <path>` | Записать JSON в файл вместо stdout. |
| `--pretty` | Отступ в два пробела. |

Exit codes: `0` — clean, `1` — findings, `2` — ошибка входа или конфигурации.
Служебные команды: `groundwork version`, `groundwork help`.

Проверка управляемого блока правил агента по явному конфигу проекта:

```sh
./groundwork agents.static --config path/to/agents-static.json
```

Без `--config` используется `.groundwork/agents-static.json` относительно
текущего каталога. Проверка read-only: не вызывает LLM, не обращается к сети,
не запускает генераторы и не зависит от harness. Флаги `--root`, `--output`,
`--pretty` и формат результата описаны в
[`docs/agents-static.md`](docs/agents-static.md).

Проверка реестра снятых символов и лексики по явному конфигу проекта:

```sh
./groundwork docs.consistency --config path/to/docs-consistency.json
```

Без `--config` используется `.groundwork/docs-consistency.json` относительно
текущего каталога. Проверка read-only: сканирует объявленную область как байты,
проверяет meta-guard probes и явные исключения, не вызывает LLM, не обращается
к сети и не зависит от harness. Флаги `--root`, `--output`, `--pretty`, формат
конфига, результат и границы описаны в
[`docs/docs-consistency.md`](docs/docs-consistency.md).

Проверка объявленных утверждений в шапках и целей навигационных таблиц по
явному конфигу проекта:

```sh
./groundwork docs.freshness --config path/to/docs-freshness.json
```

Без `--config` используется `.groundwork/docs-freshness.json` относительно
текущего каталога. Проверка read-only: не вызывает LLM, не обращается к сети,
не запускает `git` и внешние команды и не зависит от harness. Флаги `--root`,
`--output`, `--pretty`, формат конфига, источники, результат и границы описаны в
[`docs/docs-freshness.md`](docs/docs-freshness.md).

Проверка жизненного цикла ADR, цепочек замен, реестров решений и статусных
утверждений по явному конфигу проекта:

```sh
./groundwork adr.status --config path/to/adr-status.json
```

Без `--config` используется `.groundwork/adr-status.json` относительно
текущего каталога. Проверка read-only: не вызывает LLM, не обращается к сети,
не запускает `git` и внешние команды, не исполняет содержимое целей ссылок
реестра и не зависит от harness. Флаги `--root`, `--output`, `--pretty`,
формат конфига, статусы и цепочки замены, реестры, status claims, результат и
границы описаны в [`docs/docs-adr-status.md`](docs/docs-adr-status.md).

Проверка объявленных as-built ссылок на диапазоны строк по явному конфигу
проекта:

```sh
./groundwork docs.asbuilt --config path/to/docs-asbuilt.json
```

Без `--config` используется `.groundwork/docs-asbuilt.json` относительно
текущего каталога. Проверка read-only: не вызывает LLM, не обращается к сети,
не запускает `git` и внешние команды, не исполняет содержимое целей и не
зависит от harness. Флаги `--root`, `--output`, `--pretty`, формат конфига,
извлечение ссылок, проверка целей и диапазонов, результат и границы описаны в
[`docs/docs-asbuilt.md`](docs/docs-asbuilt.md).

Настроить профиль под проект помогает агентский skill модуля `docs-links`:
он сканирует `docs/` и Markdown-файлы, находит семейства ссылок и реестры,
предлагает черновик профиля и запускает `groundwork docs.links`, не одобряя
профиль за человека. Отдельного Go-конфигуратора нет.

## `docs.links`

Проверка структурно разрешает ссылки, которые проект явно описал в профиле:
находит их по объявленному шаблону и сверяет с каталогами записей. Она не
угадывает синтаксис по тексту и не оценивает смысл утверждения.

Профиль задаёт:

- стабильный identifier семейства;
- syntax в нотации `template-v1`;
- режим `enabled`, `disabled` или `detection_only`;
- для enabled-семейства — `records`-каталог и правило точного сопоставления.

Draft-профиль не запускает scan. Для clean-результата нужен approved-профиль с
человеческой approval-записью, привязанной к версии профиля, scope и
scan-affecting определениям семейств. Правка этих полей делает approval stale
и блокирует scan до повторного ревью.

Подробности:

- [`PROJECT.md`](PROJECT.md) — единый SSOT проекта: назначение, границы,
  инварианты, статусы и иерархия источников истины;
- [`docs/docs-links.md`](docs/docs-links.md) — поведение, режимы, CLI и exit
  codes;
- [`docs/profile-schema.md`](docs/profile-schema.md) — формат профиля v1;
- [`docs/examples/links-profile.example.json`](docs/examples/links-profile.example.json)
  — пример структуры профиля;
- [`docs/llm-profile-authoring.md`](docs/llm-profile-authoring.md) — optional
  authoring workflow: LLM готовит draft и evidence, человек утверждает профиль.
  Runtime никогда не вызывает LLM и не меняет профиль сам.
- [`docs/harness/review-gate.md`](docs/harness/review-gate.md) — явное advisory-ревью
  OpenSpec change bundle.
- [`docs/harness/ci-watcher.md`](docs/harness/ci-watcher.md) — детерминированный
  watcher GitHub Actions после push, его проектный конфиг и обязательное правило.
- [`docs/self-check.md`](docs/self-check.md) — явная проверка собственных
  profiles и fixtures в CI.
- [`docs/agents-static.md`](docs/agents-static.md) — статическая проверка
  управляемого блока правил агента, проектный конфиг, результат и границы.
- [`docs/docs-consistency.md`](docs/docs-consistency.md) — проверка реестра
  снятых символов и лексики, config, probes, исключения, результат и границы.
- [`docs/docs-freshness.md`](docs/docs-freshness.md) — проверка утверждений в
  шапках и целей навигационных таблиц, config, источники, результат и границы.
- [`docs/docs-adr-status.md`](docs/docs-adr-status.md) — проверка жизненного
  цикла ADR, цепочек замены, реестров решений и статусных утверждений, config,
  результат и границы.
- [`docs/docs-asbuilt.md`](docs/docs-asbuilt.md) — проверка as-built ссылок на
  диапазоны строк, config, извлечение, нормализация целей, проверка диапазонов,
  результат и границы.
- [`docs/error-kinds.md`](docs/error-kinds.md) — стабильность error kinds,
  плюсы и минусы решений и отложенные расширения.
- [`docs/architecture.md`](docs/architecture.md) — состав компонентов и
  варианты использования только нужной части проекта.
- [`docs/decisions/`](docs/decisions/) — история архитектурных решений,
  включая ADR-0002 о переносимом harness и bootstrap, ADR-0003 о
  `agents.static`, ADR-0004 о едином проектном SSOT, принятый ADR-0005 о
  `docs.consistency`, принятый ADR-0006 о `docs.freshness`, принятый ADR-0007
  о `adr.status` и принятый ADR-0008
  ([`0008-docs-asbuilt-check.md`](docs/decisions/0008-docs-asbuilt-check.md)) о
  `docs.asbuilt`.

## Проверка на внешних репозиториях

`docs.links` проверен на двух несвязанных репозиториях с закреплёнными
коммитами: [`nodejs/node`](https://github.com/nodejs/node) на `51647dd`
(ссылки `DEP{digits}`) и [`python/peps`](https://github.com/python/peps) на
`fdd929a` (ссылки `PEP {digits}`). Для обоих проверены чистый scan и
искусственно внесённые unresolved/ambiguous дефекты. Метод, результаты и
известные ограничения — в
[отчёте о проверке](openspec/changes/archive/2026-12-14-add-docs-links/portability/report.md).

Это evidence для проверенных профилей, а не заявление о поддержке
произвольных синтаксисов ссылок.

## Вне scope `docs.links`

- семантическая правильность прозы и того, что ссылка ведёт к нужному по смыслу
  месту;
- проверка внешних URL;
- ссылки на строки исходников вида `file.py:line` — для этого есть отдельная
  подкоманда `docs.asbuilt`;
- consistency/freshness и статусы документов;
- оценка текста LLM;
- автоматическое или ambient-ревью всех задач и автоматическое выполнение OpenSpec;
- иные workflow harness за пределами явного review gate.

## Разработка

OpenSpec-контракт проекта находится в [`openspec/`](openspec/). Изменения
проходят через change bundle: proposal, design, delta spec и tasks. Единая
версия релиза задаётся файлом [`VERSION`](VERSION); сборка релизных архивов и
их проверка выполняются скриптами `scripts/build-release.sh` и
`scripts/verify-release.sh` в CI. Проверки выполняются в GitHub Actions;
локальный toolchain не обязателен.
