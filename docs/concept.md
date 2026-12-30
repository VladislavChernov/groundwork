# Концепт и глобальный план groundwork

**Статус:** обзорный продуктовый документ. Актуально на 2026-12-30, в период
подготовки релиза v0.5.0, после приёмки поставок `docs.consistency`,
`docs.freshness`, `adr status` (принята 2026-12-26) и `docs.asbuilt` (принята
2026-12-29); релиз v0.4.0 опубликован ранее.
**Верхнеуровневый SSOT:** [`PROJECT.md`](../PROJECT.md).
**Не является:** верхнеуровневым SSOT, архитектурным SSOT, поведенческим
контрактом или обязательством реализовать всё перечисленное.

Этот документ отвечает на вопросы «зачем существует проект», «из каких частей
он может состоять» и «в каком порядке мы двигаемся». Нормативные ответы
находятся в других источниках:

- верхнеуровневый SSOT проекта — [`PROJECT.md`](../PROJECT.md);
- состав и границы компонентов — [`architecture.md`](architecture.md);
- история архитектурных решений — [`decisions/`](decisions/);
- принятое поведение — [`openspec/specs/`](../openspec/specs/);
- предлагаемые изменения — [`openspec/changes/`](../openspec/changes/);
- детальная карта восьми проверок и их статусов — [`goals.md`](goals.md).

## Проблема

LLM ускоряет написание кода и документов, но добавляет новый класс тихого
рассогласования:

- документ ссылается на перемещённый файл или запись, а ссылка выглядит
  правдоподобно;
- правило для агента скопировано в несколько файлов и постепенно расходится с
  каноническим источником;
- архитектурное решение, README и фактический код описывают разные системы;
- изменённые файлы не связаны с областями и тестами, которые действительно
  нужно прогнать;
- измерительный артефакт показывает `unknown`, `n=1` или неполный знаменатель,
  но подаётся как результат;
- процесс работы с агентом существует только в голове человека или в
  исторических заметках и не воспроизводится на новой машине.

Обычные тесты и линтеры не ловят эти дефекты: они проверяют код, а не
согласованность инженерных артефактов и процесса. Нужен отдельный
детерминированный слой проверок и переносимый workflow, которые не пытаются
заменить человеческое решение.

## Куда идёт проект

`groundwork` — независимый MIT-проект, который собирает переносимые практики
работы с LLM в инженерной разработке в двух раздельных слоях:

1. **Workflow harness** — правила, skills, human gates, review gate, SDD и
   настраиваемый CI watcher. Агент устанавливает нужные части по
   [`BOOTSTRAP.md`](../BOOTSTRAP.md) под конкретный проект и агента.
2. **Machine-checkable layer** — checks, profiles, конфиги и evidence. Проверки
   запускаются автономно из CLI или CI и не зависят от harness.

Целевое состояние — **переносимый anti-drift toolkit**: набор независимых
вертикальных срезов, каждый из которых обнаруживает свой класс
рассогласования, имеет явный контракт, стабильный JSON, коды завершения и
проверку в CI. Проект не стремится стать универсальной платформой, фреймворком
или заменой штатным инструментам проекта.

### Принципы

- **Domain-agnostic ядро.** Пути, маркеры, семейства ссылок, реестры и правила
  проекта задаются профилем или конфигом, а не встроены в исходники.
- **Детерминизм и read-only.** Проверки не вызывают LLM, не ходят в сеть и не
  исправляют файлы скрытно; единственный допустимый вывод — результат проверки
  или явно указанный `--output`.
- **Human gates.** Профили, архитектурные решения, контракты, merge и релиз
  подтверждает человек; проверка не выдаёт себя за approval.
- **Evidence вместо заявлений.** Утверждение о готовности подкрепляется
  фактическим запуском, CI run, артефактом или точной ссылкой.
- **Честные границы.** Проверка заявляет только то, что действительно
  проверила; `clean` не означает семантическую правильность текста.
- **Переносимость.** Пользовательский runtime — portable binaries без Go,
  Python, Docker, Node и PowerShell; hooks — POSIX `sh`.
- **Сначала архитектура и контракт.** Новый компонент или dependency boundary
  фиксируется в ADR/architecture SSOT до OpenSpec bundle; код не предшествует
  принятому контракту.

## Общая карта частей

Статусы означают:

| Статус | Значение |
|---|---|
| `implemented` | Реализовано и проверено; runtime-части входят в поставку v0.5.0, процессные части действуют в репозитории. |
| `proposed` | Подготовлены ADR и/или OpenSpec bundle; ожидается подтверждение и contract acceptance, код не менялся. |
| `accepted` | Контракт принят пользователем (contract acceptance зафиксирован); реализация может быть добавлена, но финальная приёмка поставки ещё не получена. |
| `planned` | Названо в глобальном плане, но отдельного ADR/bundle ещё нет. |
| `candidate` | Возможное расширение; решение не принято и обязательств нет. |
| `non-goal` | Сознательно не входит в проект. |

### Machine-checkable layer

| Часть | Статус | Назначение и граница |
|---|---|---|
| `groundwork` CLI | `implemented` | Единый checks CLI с подкомандами `docs.links`, `agents.static`, `docs.consistency`, `docs.freshness`, `adr.status`, `docs.asbuilt`, `self-check`, `version`, `help`. |
| `docs.links` | `implemented` | Profile-defined структурные ссылки и разрешение по каталогам записей; approval bindings, стабильный JSON и exit codes. |
| `self-check` | `implemented` | Внутренний/опциональный регрессионный прогон собственных profiles, fixtures и expected results; не одна из восьми исходных проверок. |
| Модель profile/approval | `implemented` | Контракт профиля и человеческого approval для `docs.links`; переиспользуемый образец, а не обещание универсального framework. |
| `agents.static` | `implemented` | Управляемый блок правил агента не дублируется, совпадает с каноническим источником, объявленные references существуют. ADR-0003 принято, контракт подтверждён 2026-12-22 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-22-add-agents-static/contract-acceptance.md)); реализация проверена в CI (run [`51015213432`](https://github.com/VladislavChernov/groundwork/actions/runs/51015213432)) и принята в поставке 2026-12-22. Каноническая спецификация — [`openspec/specs/agents-static/spec.md`](../openspec/specs/agents-static/spec.md), bundle архивирован. |
| `docs.consistency` | `implemented` | Реестр снятых символов/лексики в одном месте, возврат снятого символа, meta-guard «правило ещё ловит» через probes и явные исключения с обнаружением неиспользованных. ADR-0005 ([`0005-docs-consistency-check.md`](decisions/0005-docs-consistency-check.md), статус: принято) и контракт приняты 2026-12-23 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-23-add-docs-consistency/contract-acceptance.md)); реализация проверена в CI (PR #47, run `51341749429`, все 14 jobs зелёные) и принята в поставке 2026-12-23. Каноническая спецификация — [`openspec/specs/docs-consistency/spec.md`](../openspec/specs/docs-consistency/spec.md), bundle [`add-docs-consistency`](../openspec/changes/archive/2026-12-23-add-docs-consistency/proposal.md) архивирован. |
| `docs.freshness` | `implemented` | Версии/даты/счётчики в шапках против объявленных детерминированных источников и существование локальных целей навигационных таблиц. ADR-0006 ([`0006-docs-freshness-check.md`](decisions/0006-docs-freshness-check.md), статус: принято) и контракт приняты 2026-12-24 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-25-add-docs-freshness/contract-acceptance.md)); реализация проверена в CI (run `51770214927`, head `82e82a4`, все 14 jobs зелёные) и принята в поставке 2026-12-25. Каноническая спецификация — [`openspec/specs/docs-freshness/spec.md`](../openspec/specs/docs-freshness/spec.md), bundle [`add-docs-freshness`](../openspec/changes/archive/2026-12-25-add-docs-freshness/proposal.md) архивирован. |
| `adr status` | `implemented` | Жизненный цикл ADR: статусы и словарь, цепочки замен, реестры решений и статусные утверждения. ADR-0007 ([`0007-adr-status-check.md`](decisions/0007-adr-status-check.md), статус: принято) и контракт приняты 2026-12-25 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-26-add-adr-status/contract-acceptance.md)); реализация проверена в CI (PR #48, runs `51927309094` и `51927731559`, все 14 jobs зелёные, включая `bootstrap macos`; watcher — `state: success`, exit `0`) и принята в поставке 2026-12-26. Каноническая спецификация — [`openspec/specs/adr-status/spec.md`](../openspec/specs/adr-status/spec.md), bundle [`add-adr-status`](../openspec/changes/archive/2026-12-26-add-adr-status/proposal.md) архивирован. |
| `docs.asbuilt` | `implemented` | Ссылки `file.py:line-range` указывают на существующий диапазон строк; смысл ссылки не проверяется. ADR-0008 ([`0008-docs-asbuilt-check.md`](decisions/0008-docs-asbuilt-check.md), статус: принято) и контракт OpenSpec bundle `add-docs-asbuilt` приняты 2026-12-27 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/contract-acceptance.md)). Реализация добавлена 2026-12-29 в единый `groundwork`: подкоманда `docs.asbuilt`, пакет `internal/checks/docsasbuilt/`, тесты и fixtures, проектный конфиг `.groundwork/docs-asbuilt.json`, публичное описание [`docs-asbuilt.md`](docs-asbuilt.md) и шаг `Check docs asbuilt` в существующем CI job `build, vet, test`. CI verification пройдена (PR #51, run `52516207305`, все 14 jobs `success`), финальная приёмка поставки получена 2026-12-29; каноническая спецификация — [`openspec/specs/docs-asbuilt/spec.md`](../openspec/specs/docs-asbuilt/spec.md), bundle архивирован в [`openspec/changes/archive/2026-12-29-add-docs-asbuilt/`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/proposal.md); CLI, релизный пакет и набор CI jobs не меняются. |
| `gate` | `planned` | Изменённые файлы → области → тесты; неизвестная область → полный прогон; пустой список файлов не успех; frozen-зависимости из lock-файла. |
| `instrument check` | `planned` | Честность измерительных артефактов: `unknown ≠ 0`, `n=1` не результат, числитель со знаменателем, `--check` ничего не перезаписывает, `seen_in_raw` для констант. |
| Aggregate `groundwork check` | `candidate` | Единая команда запуска нескольких проверок; сейчас подкоманды вызываются отдельно. |
| Публичный Go-библиотечный API | `candidate` | Сейчас проект CLI-only, пакеты находятся в `internal/`; вынос наружу не решён. |

### Workflow harness

| Часть | Статус | Назначение и граница |
|---|---|---|
| `BOOTSTRAP.md` и каталог частей | `implemented` | Агентская первичная установка без Go-установщика и lifecycle; `harness/manifest.json` для валидации. |
| `core-rules` | `implemented` | Обязательный минимум обобщённых переносимых правил. |
| Адаптеры агентов | `implemented` | Нейтральный baseline и OpenCode-адаптер с честным описанием ограничений. |
| `docs-links` setup skill | `implemented` | Агентская настройка `docs.links` под проект без self-approval. |
| `ci-watcher` | `implemented` | Skill/команда, POSIX hook и отдельный бинарник `groundwork-ci-watch` с проектным конфигом. |
| Review gate | `implemented` | Явное advisory-ревью OpenSpec bundle для OpenCode; не approval и не автоматическое ревью. |
| SDD-модуль и presets | `implemented` | Опциональные материалы для change bundle и типовых процессов. |
| Дополнительные адаптеры агентов | `candidate` | Появляются только при реальной потребности и проверенной совместимости. |
| Другие CI-провайдеры | `candidate` | Первая версия watcher поддерживает только GitHub Actions; abstractions «про запас» не вводятся. |
| Go-установщик и lifecycle | `non-goal` | Нет `doctor`, `update`, `uninstall` и манифеста установленного состояния. |

### Delivery и процесс

| Часть | Статус | Назначение и граница |
|---|---|---|
| CI verification | `implemented` | GitHub Actions: `gofmt`, build, vet, tests, self-check, валидация harness, cross-build, release и bootstrap-матрица. |
| Release package | `implemented` | 6 целей × 2 бинарника, архивы `.tar.gz`/`.zip`, `SHA256SUMS`, документация и harness. |
| OpenSpec/ADR-процесс | `implemented` | Reconnaissance → architecture/ADR → bundle → contract acceptance → implementation → CI evidence → delivery acceptance → canonical spec/archive. |

## Глобальный план по срезам

План — последовательность вертикальных срезов, а не большой релиз. Каждый срез
получает отдельный OpenSpec bundle, contract acceptance до реализации,
CI evidence и финальную приёмку до архивации. Порядок может уточняться, если
реальная практика покажет другую ценность или зависимость.

| Этап | Срез | Что даёт | Текущий статус |
|---|---|---|---|
| 0 | Общий концепт и карта проверок | Единая картина цели, частей и порядка работ | Документы `concept.md` и `goals.md` подготовлены; документационное ревью выполнено 2026-12-22, ADR-0003 и контракт `agents.static` приняты |
| 1 | `agents.static` | Ловит дубли, дрейф и отсутствующие references управляемого блока правил агента | `implemented`: контракт подтверждён 2026-12-22; реализация проверена в CI, поставка принята 2026-12-22, delta сведена в [`openspec/specs/agents-static/spec.md`](../openspec/specs/agents-static/spec.md), bundle архивирован |
| 2 | `docs.consistency` | Реестр снятой лексики и защита от её возврата; переиспользует profile/JSON/exit-code patterns | `implemented`: контракт принят 2026-12-23 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-23-add-docs-consistency/contract-acceptance.md)), реализация проверена в CI (run `51341749429`, все 14 jobs зелёные), поставка принята 2026-12-23, delta сведена в [`openspec/specs/docs-consistency/spec.md`](../openspec/specs/docs-consistency/spec.md), bundle архивирован |
| 3 | `docs.freshness` + `adr status` | Гигиена шапок/навигации и жизненного цикла ADR | `docs.freshness` — `implemented`: контракт принят 2026-12-24 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-25-add-docs-freshness/contract-acceptance.md)), реализация проверена в CI (run `51770214927`, все 14 jobs зелёные), поставка принята 2026-12-25, delta сведена в [`openspec/specs/docs-freshness/spec.md`](../openspec/specs/docs-freshness/spec.md), bundle архивирован; `adr status` — `implemented`: контракт принят 2026-12-25 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-26-add-adr-status/contract-acceptance.md)), реализация проверена в CI (PR #48, runs `51927309094` и `51927731559`, все 14 jobs зелёные, включая `bootstrap macos`) и review fix `48e722b`, поставка принята 2026-12-26, delta сведена в [`openspec/specs/adr-status/spec.md`](../openspec/specs/adr-status/spec.md), bundle архивирован. |
| 4 | `docs.asbuilt` | Ссылки на диапазоны строк исходников как evidence | `implemented`: контракт принят 2026-12-27 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/contract-acceptance.md)), реализация добавлена 2026-12-29 (подкоманда, конфиг, тесты, fixtures, [`docs-asbuilt.md`](docs-asbuilt.md) и шаг CI), CI verification пройдена (PR #51, run `52516207305`, все 14 jobs `success`), поставка принята 2026-12-29, delta сведена в [`openspec/specs/docs-asbuilt/spec.md`](../openspec/specs/docs-asbuilt/spec.md), bundle архивирован в [`openspec/changes/archive/2026-12-29-add-docs-asbuilt/`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/proposal.md) |
| 5 | `gate` | Связь изменённых файлов, областей и тестов; интеграция с CI | `planned`: требует отдельного архитектурного решения |
| 6 | `instrument check` | Честность измерительных артефактов и отчётов | `planned`: требует решения о формате instrument-данных |
| 7 | Кандидаты | Aggregate CLI, библиотечный API, дополнительные адаптеры и CI-провайдеры | `candidate`: решения нет |

Детальное назначение каждой проверки и её текущее состояние ведутся в
[`goals.md`](goals.md). После финальной приёмки среза статус в `goals.md`
меняется на `implemented`, а этот документ обновляется только в части
глобальной картины и порядка этапов.

## Как часть становится частью проекта

Само перечисление в этом документе ничего не реализует и не резервирует
архитектуру. Путь от идеи до принятой части:

1. **Reconnaissance.** Понять проблему, потребителей, существующие компоненты
   и ограничения.
2. **Architecture/ADR.** Если появляется новый компонент, слой, dependency
   boundary или способ использования — зафиксировать решение в
   [`architecture.md`](architecture.md) и [`decisions/`](decisions/).
3. **OpenSpec bundle.** Описать proposal, design, delta spec и tasks в
   [`openspec/changes/<slug>/`](../openspec/changes/).
4. **Contract acceptance.** Человек явно принимает поведенческий контракт до
   реализации.
5. **Implementation и CI evidence.** Реализация, тесты, фикстуры и проверка в
   CI; отсутствие проверки не компенсируется описанием.
6. **Delivery acceptance.** Человек принимает поставку по принятому контракту
   и критериям задач.
7. **Canonical spec/archive.** Delta сводится в каноническую спецификацию, а
   bundle переносится в архив.

Часть, которая не прошла эти границы, остаётся `planned`, `proposed` или
`candidate` и не заявляется как реализованная.

## Сознательные не-цели

- семантическая проверка прозы, оценка качества текста и вызовы LLM;
- проверка внешних URL;
- замена `pytest`, `ruff`, `mypy`, сборщиков или иных штатных инструментов;
- встроенные в ядро предметные семейства, реестры, промпты, доменные
  контракты и машинные пути;
- автоматическое одобрение профилей, автоматическое ревью или merge;
- скрытое автоисправление документов, блоков и кода;
- сетевые запросы в runtime проверок;
- универсальная платформа, плагинная экосистема или lifecycle-менеджер
  установки без подтверждённой потребности.

## Открытые продуктовые вопросы

Это не обязательства и не скрытый backlog; решения принимаются отдельно:

- нужен ли aggregate `groundwork check` и в какой форме;
- нужен ли публичный Go-библиотечный API или CLI остаётся единственным
  интерфейсом;
- какие дополнительные адаптеры агентов и CI-провайдеры действительно
  востребованы;
- как расширять внешнюю portability validation новых проверок без заявления о
  поддержке произвольных проектов;
- какие instrument-форматы и источники данных должны поддерживаться;
- когда выпускать следующую версию и какие срезы включать в один релиз.

## Карта документов

| Вопрос | Документ |
|---|---|
| Единый SSOT проекта: цель, границы, инварианты, статусы и приоритет источников | [`PROJECT.md`](../PROJECT.md) |
| Что это за проект и как начать | [`README.md`](../README.md) |
| Куда идёт проект и какие части возможны | этот документ |
| Детальная карта восьми проверок и порядок работ | [`goals.md`](goals.md) |
| Текущий состав и границы компонентов | [`architecture.md`](architecture.md) |
| Почему принято архитектурное решение | [`decisions/`](decisions/) |
| Принятый поведенческий контракт | [`openspec/specs/`](../openspec/specs/) |
| Предлагаемое изменение и его задачи | [`openspec/changes/`](../openspec/changes/) |
| Что уже поставлено и чем подтверждено | [`CHANGELOG.md`](../CHANGELOG.md), release records |
| Как установить harness | [`BOOTSTRAP.md`](../BOOTSTRAP.md), [`harness/README.md`](../harness/README.md) |
