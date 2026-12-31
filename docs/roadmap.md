# Дорожная карта groundwork

**Статус:** SSOT планов частей, статусов частей, этапов и порядка работ
(введён 2026-12-30, ADR-0009).
**Актуально на:** 2026-12-30.
**Верхнеуровневый SSOT:** [`PROJECT.md`](../PROJECT.md).
**Не является:** принятым поведенческим контрактом, архитектурным SSOT или
обязательством реализовать перечисленное.

Этот документ отвечает на вопросы «какие части проекта есть в плане», «в каком
они статусе», «чем статус подтверждён» и «в каком порядке идут работы».
Словарь статусов `implemented`, `proposed`, `accepted`, `planned`, `candidate`
и `non-goal` и правила его применения заданы в [`PROJECT.md`](../PROJECT.md);
здесь статусы только применяются к частям и этапам. Перечисление в дорожной
карте ничего не реализует и не резервирует: принятое поведение находится в
[`openspec/specs/`](../openspec/specs/), состав и границы — в
[`architecture.md`](architecture.md), история архитектурных решений — в
[`decisions/`](decisions/), намерения и определения проверок — в
[`concept.md`](concept.md) и [`goals.md`](goals.md).

## Карта частей

Статусы и evidence приведены по состоянию на 2026-12-30. Ссылки на specs,
contract acceptance и архивы подтверждают текущий статус, но не заменяют
принятый контракт и не расширяют его на новые границы.

### Machine-checkable layer

| Часть | Статус | Назначение, граница и evidence |
|---|---|---|
| `groundwork` CLI | `implemented` | Единый checks CLI с подкомандами `docs.links`, `agents.static`, `docs.consistency`, `docs.freshness`, `adr.status`, `docs.asbuilt`, `self-check`, `version`, `help`. Границы и расположение — в [`architecture.md`](architecture.md). |
| `docs.links` | `implemented` | Profile-defined структурные ссылки и разрешение по каталогам записей; approval bindings, стабильный JSON и exit codes; guard собственного покрытия через `self-check`. Контракт — [`openspec/specs/docs-links/spec.md`](../openspec/specs/docs-links/spec.md), описание — [`docs-links.md`](docs-links.md), bundle [`2026-12-14-add-docs-links`](../openspec/changes/archive/2026-12-14-add-docs-links/proposal.md) архивирован; внешняя проверка — [`report.md`](../openspec/changes/archive/2026-12-14-add-docs-links/portability/report.md). |
| `self-check` | `implemented` | Внутренний/опциональный регрессионный прогон собственных profiles, fixtures и expected results; не одна из восьми исходных проверок. Контракт — [`openspec/specs/self-check/spec.md`](../openspec/specs/self-check/spec.md), описание — [`self-check.md`](self-check.md), bundle [`2026-12-15-add-self-check`](../openspec/changes/archive/2026-12-15-add-self-check/proposal.md) архивирован. |
| Модель profile/approval | `implemented` | Контракт профиля и человеческого approval для `docs.links`; переиспользуемый образец, а не обещание универсального framework. Описание — [`profile-schema.md`](profile-schema.md), optional authoring workflow — [`llm-profile-authoring.md`](llm-profile-authoring.md). |
| `agents.static` | `implemented` | Управляемый блок правил агента не дублируется, совпадает с каноническим источником, объявленные references существуют. ADR-0003 и контракт приняты 2026-12-22 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-22-add-agents-static/contract-acceptance.md)); реализация проверена в CI (run [`51015213432`](https://github.com/VladislavChernov/groundwork/actions/runs/51015213432)) и принята в поставке 2026-12-22. Спецификация — [`openspec/specs/agents-static/spec.md`](../openspec/specs/agents-static/spec.md), описание — [`agents-static.md`](agents-static.md), bundle [`2026-12-22-add-agents-static`](../openspec/changes/archive/2026-12-22-add-agents-static/proposal.md) архивирован. |
| `docs.consistency` | `implemented` | Реестр снятых символов/лексики в одном месте, обнаружение возврата снятого символа, meta-guard «правило ещё ловит» через probes и явные исключения с обнаружением неиспользованных. ADR-0005 ([`0005-docs-consistency-check.md`](decisions/0005-docs-consistency-check.md), статус: принято) и контракт приняты 2026-12-23 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-23-add-docs-consistency/contract-acceptance.md)); реализация проверена в CI (PR #47, run `51341749429`, все 14 jobs зелёные) и принята в поставке 2026-12-23. Контракт — [`openspec/specs/docs-consistency/spec.md`](../openspec/specs/docs-consistency/spec.md), описание — [`docs-consistency.md`](docs-consistency.md), bundle [`2026-12-23-add-docs-consistency`](../openspec/changes/archive/2026-12-23-add-docs-consistency/proposal.md) архивирован. |
| `docs.freshness` | `implemented` | Версии/даты/счётчики в шапках против объявленных детерминированных источников и существование локальных целей навигационных таблиц. ADR-0006 ([`0006-docs-freshness-check.md`](decisions/0006-docs-freshness-check.md), статус: принято) и контракт приняты 2026-12-24 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-25-add-docs-freshness/contract-acceptance.md)); реализация проверена в CI (run `51770214927`, head `82e82a4`, все 14 jobs зелёные) и принята в поставке 2026-12-25. Контракт — [`openspec/specs/docs-freshness/spec.md`](../openspec/specs/docs-freshness/spec.md), описание — [`docs-freshness.md`](docs-freshness.md), bundle [`2026-12-25-add-docs-freshness`](../openspec/changes/archive/2026-12-25-add-docs-freshness/proposal.md) архивирован. |
| `adr.status` | `implemented` | Жизненный цикл ADR: статусы и словарь, цепочки замен, реестры решений и статусные утверждения. ADR-0007 ([`0007-adr-status-check.md`](decisions/0007-adr-status-check.md), статус: принято) и контракт приняты 2026-12-25 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-26-add-adr-status/contract-acceptance.md)); реализация проверена в CI (PR #48, runs `51927309094` и `51927731559`, все 14 jobs зелёные, включая `bootstrap macos`; watcher — `state: success`, exit `0`) и принята в поставке 2026-12-26. Контракт — [`openspec/specs/adr-status/spec.md`](../openspec/specs/adr-status/spec.md), описание — [`docs-adr-status.md`](docs-adr-status.md), bundle [`2026-12-26-add-adr-status`](../openspec/changes/archive/2026-12-26-add-adr-status/proposal.md) архивирован. |
| `docs.asbuilt` | `implemented` | Ссылки `file.py:line-range` указывают на существующий диапазон строк; смысл ссылки не проверяется. ADR-0008 ([`0008-docs-asbuilt-check.md`](decisions/0008-docs-asbuilt-check.md), статус: принято) и контракт OpenSpec bundle `add-docs-asbuilt` приняты 2026-12-27 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/contract-acceptance.md)); реализация добавлена 2026-12-29 в единый `groundwork` (подкоманда `docs.asbuilt`, пакет `internal/checks/docsasbuilt/`, тесты и fixtures, проектный конфиг `.groundwork/docs-asbuilt.json`, описание [`docs-asbuilt.md`](docs-asbuilt.md) и шаг `Check docs asbuilt` в существующем CI job `build, vet, test`). Implementation review выявил только bookkeeping-замечания по evidence в задачах 5/6 (исправлены в `bde4ff1`), повторный review — `APPROVE-WITH-NITS`, блокеров нет. CI verification пройдена (PR #51, push run `52516197047` и PR run `52516207305`, head `bde4ff1`, attempt 2 после отмены `bootstrap macos`; все 14 jobs `success`; watcher — `state: success`, exit `0`), финальная приёмка поставки получена 2026-12-29. Контракт — [`openspec/specs/docs-asbuilt/spec.md`](../openspec/specs/docs-asbuilt/spec.md), bundle [`2026-12-29-add-docs-asbuilt`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/proposal.md) архивирован; новый бинарник, слой, релизный пакет и набор CI jobs не вводятся. |
| `gate` | `planned` | Изменённые файлы → области → тесты; неизвестная область → полный прогон; пустой список файлов не успех; frozen-зависимости из lock-файла; явные не-цели. Текущий CI гоняет фиксированную матрицу `verify.yml`, а не area-gate. Отдельного ADR/bundle и реализации нет; определение — в [`goals.md`](goals.md). |
| `instrument check` | `planned` | Честность измерительных артефактов: `unknown ≠ 0`, `n=1` не результат, числитель со знаменателем, `--check` ничего не перезаписывает, `seen_in_raw` для констант, version-independent поля отдельно, доменные списки импортируются из production-кода. Отдельного ADR/bundle и реализации нет; определение — в [`goals.md`](goals.md). |
| Aggregate `groundwork check` | `candidate` | Единая команда запуска нескольких проверок; сейчас подкоманды вызываются отдельно. Решение не принято, обязательств нет. |
| Публичный Go-библиотечный API | `candidate` | Сейчас проект CLI-only, пакеты находятся в `internal/`; вынос наружу не решён. Решение не принято, обязательств нет. |

### Workflow harness

| Часть | Статус | Назначение, граница и evidence |
|---|---|---|
| `BOOTSTRAP.md` и каталог частей | `implemented` | Агентская первичная установка без Go-установщика и lifecycle; `harness/manifest.json` для валидации. Границы — ADR-0002 и [`architecture.md`](architecture.md), контракт — [`openspec/specs/harness-bootstrap/spec.md`](../openspec/specs/harness-bootstrap/spec.md); bundle [`2026-12-21-add-portable-harness`](../openspec/changes/archive/2026-12-21-add-portable-harness/proposal.md) архивирован. |
| `core-rules` | `implemented` | Обязательный минимум обобщённых переносимых правил; вход — [`harness/core-rules/rules.md`](../harness/core-rules/rules.md). |
| Адаптеры агентов | `implemented` | Нейтральный baseline и OpenCode-адаптер с честным описанием ограничений; границы — ADR-0002. |
| `docs-links` setup skill | `implemented` | Агентская настройка `docs.links` под проект без self-approval. Контракт — [`openspec/specs/harness-docs-links-setup/spec.md`](../openspec/specs/harness-docs-links-setup/spec.md). |
| `ci-watcher` | `implemented` | Skill/команда, POSIX hook и отдельный бинарник `groundwork-ci-watch` с проектным конфигом. Контракт — [`openspec/specs/ci-watcher/spec.md`](../openspec/specs/ci-watcher/spec.md). |
| Review gate | `implemented` | Явное advisory-ревью OpenSpec bundle для OpenCode; не approval и не автоматическое ревью. Контракт — [`openspec/specs/review-gate/spec.md`](../openspec/specs/review-gate/spec.md). |
| SDD-модуль и presets | `implemented` | Опциональные материалы для change bundle и типовых процессов. |
| Дополнительные адаптеры агентов | `candidate` | Появляются только при реальной потребности и проверенной совместимости. Решение не принято. |
| Другие CI-провайдеры | `candidate` | Первая версия watcher поддерживает только GitHub Actions; abstractions «про запас» не вводятся. Решение не принято. |
| Go-установщик и lifecycle | `non-goal` | Нет `doctor`, `update`, `uninstall` и манифеста установленного состояния. |

### Delivery и процесс

| Часть | Статус | Назначение, граница и evidence |
|---|---|---|
| CI verification | `implemented` | GitHub Actions: `gofmt`, build, vet, tests, self-check, валидация harness, cross-build, release и bootstrap-матрица; 14 jobs в `.github/workflows/verify.yml`. |
| Release package | `implemented` | 6 целей × 2 бинарника, архивы `.tar.gz`/`.zip`, `SHA256SUMS`, документация и harness. Релиз `v0.5.0` опубликован 2026-12-30: tag `v0.5.0` (`aae144e`), GitHub Release с 6 архивами и `SHA256SUMS`; сборка — push run `52732138519` (merge PR #52 `4280458`), все 14 jobs зелёные. |
| OpenSpec/ADR-процесс | `implemented` | Reconnaissance → architecture/ADR → bundle → contract acceptance → implementation → CI evidence → delivery acceptance → canonical spec/archive. Правила — [`openspec/project.md`](../openspec/project.md) и [`architecture.md`](architecture.md). |

## Этапы и порядок работ

План — последовательность вертикальных срезов, а не большой релиз. Каждый срез
получает отдельный OpenSpec bundle, contract acceptance до реализации,
CI evidence и финальную приёмку до архивации. Порядок может уточняться, если
реальная практика покажет другую ценность или зависимость.

| Этап | Срез | Что даёт | Текущий статус |
|---|---|---|---|
| 0 | Общий концепт и карта проверок | Единая картина цели, частей и порядка работ | Документы `concept.md` и `goals.md` подготовлены; документационное ревью этих документов выполнено 2026-12-22, ADR-0003 и контракт `agents.static` приняты; `roadmap.md` добавлен 2026-12-30 как SSOT планов (ADR-0009) |
| 1 | `agents.static` | Ловит дубли, дрейф и отсутствующие references управляемого блока правил агента | `implemented` — evidence в карте частей; спецификация [`openspec/specs/agents-static/spec.md`](../openspec/specs/agents-static/spec.md), bundle архивирован |
| 2 | `docs.consistency` | Реестр снятой лексики и защита от её возврата; переиспользует profile/JSON/exit-code patterns | `implemented` — evidence в карте частей; спецификация [`openspec/specs/docs-consistency/spec.md`](../openspec/specs/docs-consistency/spec.md), bundle архивирован |
| 3 | `docs.freshness` + `adr.status` | Гигиена шапок/навигации и жизненного цикла ADR | `implemented` — evidence в карте частей; спецификации [`docs-freshness`](../openspec/specs/docs-freshness/spec.md) и [`adr-status`](../openspec/specs/adr-status/spec.md), bundles архивированы |
| 4 | `docs.asbuilt` | Ссылки на диапазоны строк исходников как evidence | `implemented` — evidence в карте частей; спецификация [`openspec/specs/docs-asbuilt/spec.md`](../openspec/specs/docs-asbuilt/spec.md), bundle архивирован |
| 5 | `gate` | Связь изменённых файлов, областей и тестов; интеграция с CI | `planned`: требует отдельного архитектурного решения |
| 6 | `instrument check` | Честность измерительных артефактов и отчётов | `planned`: требует решения о формате instrument-данных |
| 7 | Кандидаты | Aggregate CLI, библиотечный API, дополнительные адаптеры и CI-провайдеры | `candidate`: решения нет |

Детальное назначение каждой проверки ведётся в [`goals.md`](goals.md), а её
текущий статус, evidence и место в этапах — только в этой дорожной карте.
После финальной приёмки среза меняется статус в карте частей и при
необходимости в таблице этапов; описательные документы не ведут параллельный
план.

Порядок этапов 5–6 предварительный и не означает подтверждённой зависимости: вход в срез требует отдельного архитектурного решения (для `gate`) или решения о формате instrument-данных (для `instrument check`) и принятого OpenSpec-контракта; выход — реализация, CI evidence и финальная приёмка поставки. Если при подготовке среза выявится зависимость, порядок может быть изменён; детальные критерии входа/выхода фиксируются в proposal/design соответствующего среза.

## Кандидаты и открытые продуктовые вопросы

Кандидаты со статусом `candidate` перечислены в карте частей. Открытые вопросы
не являются обязательствами и скрытым backlog; решения по ним принимаются
отдельно:

### Порядок рассмотрения кандидатов

По умолчанию агент рассматривает ещё не оценённые части со статусом `candidate`
по порядку их появления в таблицах карты частей, по одному направлению за проход.
Это очередь оценки, а не техническая зависимость, обязательный приоритет или
обещание реализации/включения в релиз; оценивать весь список не требуется.

Для каждого рассмотренного направления агент формулирует рекомендацию: перейти
к подготовке отдельного ADR (если он нужен) и OpenSpec-контракта для возможной
реализации либо предложить отказаться от направления как от `non-goal` с кратким
обоснованием. При недостатке оснований или отложенном решении статус остаётся
`candidate`. Менять его на `non-goal` можно только после подтверждения владельца.
Реализация возможна только по отдельному принятому OpenSpec-контракту; наличие
пункта в карте или регулярной задачи само по себе не является принятием.

Открытые вопросы:

- нужен ли aggregate `groundwork check` и в какой форме;
- нужен ли публичный Go-библиотечный API или CLI остаётся единственным
  интерфейсом;
- какие дополнительные адаптеры агентов и CI-провайдеры действительно
  востребованы;
- как расширять внешнюю portability validation новых проверок без заявления о
  поддержке произвольных проектов; для `docs.links` evidence ограничено двумя
  проверенными профилями, а практическая польза и спрос на сторонних проектах
  проверяются реальными прогонами, а не заявляются заранее;
- какие instrument-форматы и источники данных должны поддерживаться;
- когда выпускать следующую версию и какие срезы включать в один релиз.

## Сознательные не-цели

- семантическая проверка прозы, оценка качества текста, семантическая
  правильность ссылок и вызовы LLM;
- проверка внешних URL;
- замена `pytest`, `ruff`, `mypy`, сборщиков или иных штатных инструментов;
- встроенные в ядро предметные семейства, реестры, промпты, доменные
  контракты, машинные пути и имена контейнеров;
- автоматическое одобрение профилей, автоматическое ревью или merge, скрытое
  автоисправление документов, блоков и кода;
- сетевые запросы в runtime проверок;
- универсальная платформа, плагинная экосистема или lifecycle-менеджер
  установки без подтверждённой потребности.

## Правила изменения дорожной карты

1. `docs/roadmap.md` — SSOT планов частей, их статусов, evidence, этапов и
   порядка работ. Он действует в пределах [`PROJECT.md`](../PROJECT.md) и не
   заменяет верхнеуровневый SSOT, архитектурный SSOT, ADR или принятый
   поведенческий контракт.
2. Статус части меняется только по фактическому evidence и правилам словаря
   статусов в `PROJECT.md`: `proposed` требует ADR и/или OpenSpec bundle,
   `accepted` — зафиксированного contract acceptance, `implemented` —
   реализации, CI evidence и delivery acceptance. `planned` и `candidate` не
   заявляются реализованными до прохождения этих границ.
3. Новый срез, часть, изменение статуса, обновление evidence или перестановка
   этапов вносятся в дорожную карту в том же изменении. Если изменение вводит
   компонент, слой, dependency boundary или способ независимого использования,
   сначала обновляются ADR и [`architecture.md`](architecture.md), затем
   создаётся OpenSpec bundle; изменение поведения проходит contract acceptance
   до реализации. Перечисление в дорожной карте не запускает реализацию.
4. Ссылки на specs, contract acceptance, архивы bundle, публичные описания и CI
   runs подтверждают evidence, но не меняют статус сами по себе. При изменении
   статуса обновляются карта частей и при необходимости таблица этапов;
   верхнеуровневое текущее состояние в `PROJECT.md` обновляется в том же
   изменении.
5. [`concept.md`](concept.md), [`goals.md`](goals.md), [`README.md`](../README.md)
   и [`openspec/project.md`](../openspec/project.md) не ведут параллельные
   таблицы статусов, этапов или порядка работ: они описывают назначение,
   концепт, определения проверок или процесс и ссылаются на эту дорожную карту.
6. Изменение роли этого документа или иерархии источников истины требует
   отдельного ADR.
