# Цели и карта проверок groundwork

**Статус:** детальная продуктовая карта исходных проверок. Актуально на
2026-12-30 (в период подготовки релиза v0.5.0; поставки `docs.consistency`,
`docs.freshness`, `adr status` и `docs.asbuilt` приняты 2026-12-23, 2026-12-25,
2026-12-26 и 2026-12-29 соответственно; релиз v0.4.0 опубликован ранее).
**Верхнеуровневый SSOT:** [`PROJECT.md`](../PROJECT.md).
**Общий концепт и глобальный план:** [`concept.md`](concept.md).
**Не является:** верхнеуровневым или архитектурным SSOT, поведенческим
контрактом. Состав и границы компонентов находятся в
[`architecture.md`](architecture.md), история решений — в
[`decisions/`](decisions/), принятое поведение — в
[`openspec/specs/`](../openspec/specs/), предлагаемые изменения — в
[`openspec/changes/`](../openspec/changes/).

## Цель

`groundwork` — независимый MIT-проект, который собирает переносимые практики
работы с LLM в инженерной разработке в двух раздельных слоях: workflow harness
и machine-checkable слой проверок, профилей и evidence.

Цель machine-checkable слоя — не генерировать документацию и не оценивать
семантику текста, а детерминированно обнаруживать выбранные виды тихого
рассогласования между документацией, архитектурными решениями, правилами
агента, измерительными артефактами и кодом. Ядро остаётся domain-agnostic:
правила конкретного репозитория задаются его профилем или конфигом, а не
встроены в исходники.

Граница честности: проверки повышают воспроизводимость процесса и
доказательность выводов, но не заменяют человеческое решение, семантическую
проверку, `pytest`/`ruff`/`mypy` и не гарантируют качество модели или runtime
продукта.

## Что уже реализовано

- **`docs.links`** — profile-defined проверка структурных ссылок в Markdown и
  plain-документах: профиль, approval bindings, детерминированный JSON, exit
  codes `0`/`1`/`2`, fixtures и проверка на двух внешних репозиториях. Контракт
  — [`openspec/specs/docs-links/spec.md`](../openspec/specs/docs-links/spec.md),
  описание — [`docs-links.md`](docs-links.md).
- **`agents.static`** — статическая проверка управляемого блока правил агента и
  объявленных project references; принята в поставке 2026-12-22. Контракт —
  [`openspec/specs/agents-static/spec.md`](../openspec/specs/agents-static/spec.md),
  описание — [`agents-static.md`](agents-static.md).
- **`docs.consistency`** — проверка реестра снятых символов/лексики, probes,
  области и исключений; принята в поставке 2026-12-23. Контракт —
  [`openspec/specs/docs-consistency/spec.md`](../openspec/specs/docs-consistency/spec.md),
  описание — [`docs-consistency.md`](docs-consistency.md), bundle
  [`add-docs-consistency`](../openspec/changes/archive/2026-12-23-add-docs-consistency/proposal.md)
  архивирован.
- **`docs.freshness`** — проверка объявленных источников значений, утверждений
  в шапках и существования локальных целей навигационных таблиц; принята в
  поставке 2026-12-25. Контракт —
  [`openspec/specs/docs-freshness/spec.md`](../openspec/specs/docs-freshness/spec.md),
  описание — [`docs-freshness.md`](docs-freshness.md), bundle
  [`add-docs-freshness`](../openspec/changes/archive/2026-12-25-add-docs-freshness/proposal.md)
  архивирован.
- **`adr.status`** — проверка жизненного цикла ADR: статусы и словарь, цепочки
  замен, реестры решений и статусные утверждения по явному проектному конфигу;
  принята в поставке 2026-12-26. Контракт —
  [`openspec/specs/adr-status/spec.md`](../openspec/specs/adr-status/spec.md),
  описание — [`docs-adr-status.md`](docs-adr-status.md), bundle
  [`add-adr-status`](../openspec/changes/archive/2026-12-26-add-adr-status/proposal.md)
  архивирован.
- **`docs.asbuilt`** — read-only проверка as-built ссылок на диапазоны строк по
  явному проектному конфигу; принята в поставке 2026-12-29. Контракт —
  [`openspec/specs/docs-asbuilt/spec.md`](../openspec/specs/docs-asbuilt/spec.md),
  описание — [`docs-asbuilt.md`](docs-asbuilt.md), bundle
  [`add-docs-asbuilt`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/proposal.md)
  архивирован.
- **`self-check`** — внутренний/опциональный инструмент регрессионной проверки
  собственных profiles, fixtures и expected results; не является одной из
  восьми исходных проверок и не заменяет пользовательский scan.
- **Переносимый harness** — `BOOTSTRAP.md`, каталог частей `harness/` с
  `manifest.json`, `core-rules`, адаптеры агентов, setup skill `docs-links`,
  сборка `review-gate`/SDD/presets, настраиваемый `groundwork-ci-watch` и
  релизные архивы для шести целей. Границы — в
  [`architecture.md`](architecture.md) и ADR-0002.

## Карта исходных проверок

Ниже — восемь проверок, с которых начиналась идея проекта. Статус описывает
наличие machine-checkable поведения; вспомогательные политики, harness или
ручные правила сами по себе не считаются реализацией проверки.

| Проверка | Статус | Назначение и текущее состояние |
|---|---|---|
| `docs.links` | `implemented` | Profile-defined структурные ссылки и их разрешение по каталогам записей; guard собственного покрытия через `self-check`. Вне scope: семантика, внешние URL, as-built ссылки, consistency/freshness и оценка LLM. |
| `docs.consistency` | `implemented` | Реестр снятых символов/лексики в одном месте, обнаружение возврата снятого символа, meta-guard «правило ещё ловит» через probes и явные исключения с обнаружением неиспользованных. ADR-0005 ([`0005-docs-consistency-check.md`](decisions/0005-docs-consistency-check.md), статус: принято) и контракт приняты 2026-12-23 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-23-add-docs-consistency/contract-acceptance.md)); реализация проверена в CI (PR #47, run `51341749429`, все 14 jobs зелёные) и принята в поставке 2026-12-23. Каноническая спецификация — [`openspec/specs/docs-consistency/spec.md`](../openspec/specs/docs-consistency/spec.md), bundle [`add-docs-consistency`](../openspec/changes/archive/2026-12-23-add-docs-consistency/proposal.md) архивирован. |
| `docs.asbuilt` | `implemented` | Ссылки вида `file.py:line-range` указывают на существующий диапазон строк; смысл ссылки не проверяется. ADR-0008 ([`0008-docs-asbuilt-check.md`](decisions/0008-docs-asbuilt-check.md), статус: принято) и контракт OpenSpec bundle `add-docs-asbuilt` приняты 2026-12-27 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/contract-acceptance.md)). Реализация добавлена 2026-12-29 в единый `groundwork`: подкоманда `docs.asbuilt`, пакет `internal/checks/docsasbuilt/`, тесты и fixtures, проектный конфиг `.groundwork/docs-asbuilt.json`, публичное описание [`docs-asbuilt.md`](docs-asbuilt.md) и шаг `Check docs asbuilt` в существующем CI job `build, vet, test`. Implementation review выявил только bookkeeping-замечания по evidence в задачах 5/6 (исправлены в `bde4ff1`), повторный review — `APPROVE-WITH-NITS`, блокеров нет. CI verification пройдена (PR #51, push run `52516197047` и PR run `52516207305`, head `bde4ff1`, attempt 2 после отмены `bootstrap macos`; все 14 jobs `success`; watcher — `state: success`, exit `0`), финальная приёмка поставки получена 2026-12-29. Каноническая спецификация — [`openspec/specs/docs-asbuilt/spec.md`](../openspec/specs/docs-asbuilt/spec.md), bundle [`add-docs-asbuilt`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/proposal.md) архивирован; новый бинарник, слой, релизный пакет и набор CI jobs не вводятся. |
| `docs.freshness` | `implemented` | Версии/даты/счётчики в шапках против объявленных детерминированных источников и существование локальных целей навигационных таблиц. ADR-0006 ([`0006-docs-freshness-check.md`](decisions/0006-docs-freshness-check.md), статус: принято) и контракт приняты 2026-12-24 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-25-add-docs-freshness/contract-acceptance.md)); реализация проверена в CI (run `51770214927`, head `82e82a4`, все 14 jobs зелёные) и принята в поставке 2026-12-25. Каноническая спецификация — [`openspec/specs/docs-freshness/spec.md`](../openspec/specs/docs-freshness/spec.md), bundle [`add-docs-freshness`](../openspec/changes/archive/2026-12-25-add-docs-freshness/proposal.md) архивирован. |
| `agents static` | `implemented` | Управляемый блок правил в файлах инструкций агента не дублируется, совпадает с каноническим источником, объявленные ссылки на генераторы/скрипты существуют. Реализовано как `agents.static`: ADR-0003 принято, контракт подтверждён 2026-12-22, реализация проверена в CI (run [`51015213432`](https://github.com/VladislavChernov/groundwork/actions/runs/51015213432)) и принята в поставке 2026-12-22. Каноническая спецификация — [`openspec/specs/agents-static/spec.md`](../openspec/specs/agents-static/spec.md), bundle [`add-agents-static`](../openspec/changes/archive/2026-12-22-add-agents-static/proposal.md) архивирован. |
| `gate` | `planned` | Изменённые файлы → области → тесты; неизвестная область → полный прогон; пустой список файлов не успех; frozen-зависимости из lock-файла; явные не-цели. Текущий CI гоняет фиксированную матрицу `verify.yml`, а не area-gate. |
| `adr status` | `implemented` | Жизненный цикл ADR: статусы и словарь, цепочки замен, реестры решений и статусные утверждения. ADR-0007 ([`0007-adr-status-check.md`](decisions/0007-adr-status-check.md), статус: принято) и контракт приняты 2026-12-25 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-26-add-adr-status/contract-acceptance.md)). Реализация добавлена 2026-12-25 в единый `groundwork` (подкоманда `adr.status`, пакет `internal/checks/adrstatus/`, тесты и fixtures, проектный конфиг `.groundwork/adr-status.json`, публичное описание [`docs-adr-status.md`](docs-adr-status.md) и шаг `Check adr status` в существующем CI job `build, vet, test`); review fix `48e722b` закрыл blocker перезаписи `--output`, реализация проверена в CI (PR #48, runs `51927309094` и `51927731559`, все 14 jobs зелёные, включая `bootstrap macos`; watcher — `state: success`, exit `0`) и принята в поставке 2026-12-26. Каноническая спецификация — [`openspec/specs/adr-status/spec.md`](../openspec/specs/adr-status/spec.md), bundle [`add-adr-status`](../openspec/changes/archive/2026-12-26-add-adr-status/proposal.md) архивирован. |
| `instrument check` | `planned` | `unknown ≠ 0`, `n=1` не результат, числитель со знаменателем, `--check` ничего не перезаписывает, каждая константа с `seen_in_raw`, version-independent поля отдельно, доменные списки импортируются из production-кода. Не начато. |

`agents static` переведён в `implemented` после финальной приёмки поставки
2026-12-22; CI verification пройдена, delta сведена в каноническую
спецификацию, bundle архивирован. Принятый контракт зафиксирован в
[`concept.md`](concept.md) и
[`contract-acceptance.md`](../openspec/changes/archive/2026-12-22-add-agents-static/contract-acceptance.md).
`docs.consistency` переведён в `implemented` после финальной приёмки поставки
2026-12-23; CI verification пройдена (run `51341749429`, все 14 jobs зелёные),
delta сведена в каноническую спецификацию, bundle архивирован. Принятый
контракт зафиксирован в
[`contract-acceptance.md`](../openspec/changes/archive/2026-12-23-add-docs-consistency/contract-acceptance.md).
`docs.freshness` переведён в `implemented` после финальной приёмки поставки
2026-12-25; CI verification пройдена (run `51770214927`, head `82e82a4`, все
14 jobs зелёные, включая `bootstrap macos`), delta сведена в каноническую
спецификацию, bundle архивирован. Контракт зафиксирован в
[`contract-acceptance.md`](../openspec/changes/archive/2026-12-25-add-docs-freshness/contract-acceptance.md),
описание реализации — в [`docs-freshness.md`](docs-freshness.md).
`adr status` переведён в `implemented` после финальной приёмки поставки
2026-12-26: ADR-0007
([`0007-adr-status-check.md`](decisions/0007-adr-status-check.md), статус:
принято) и контракт приняты 2026-12-25
([`contract-acceptance.md`](../openspec/changes/archive/2026-12-26-add-adr-status/contract-acceptance.md)).
Реализация добавлена 2026-12-25 в единый `groundwork`: подкоманда
`adr.status`, пакет `internal/checks/adrstatus/`, тесты и fixtures, проектный
конфиг `.groundwork/adr-status.json`, публичное описание
[`docs-adr-status.md`](docs-adr-status.md) и шаг `Check adr status` в
существующем CI job `build, vet, test`. Implementation review PR #48 выявил
blocker перезаписи `--output` нормализованной цели реестра при
`registry_invalid`; blocker закрыт коммитом `48e722b` с regression-тестами,
повторный review — `APPROVE-WITH-NITS`. CI verification пройдена (PR #48, runs
`51927309094` на `48e722b` и `51927731559` на `7cf6f6b`, все 14 jobs зелёные,
включая `bootstrap macos`; watcher — `state: success`, exit `0`), delta
сведена в
[`openspec/specs/adr-status/spec.md`](../openspec/specs/adr-status/spec.md),
bundle архивирован в
[`add-adr-status`](../openspec/changes/archive/2026-12-26-add-adr-status/proposal.md);
новый бинарник, слой, релизный пакет и набор CI jobs не вводятся.
`docs.asbuilt` переведён в `implemented` после финальной приёмки поставки
2026-12-29: ADR-0008
([`0008-docs-asbuilt-check.md`](decisions/0008-docs-asbuilt-check.md), статус:
принято) и контракт приняты 2026-12-27
([`contract-acceptance.md`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/contract-acceptance.md)).
Реализация добавлена 2026-12-29 в единый `groundwork`: подкоманда
`docs.asbuilt`, пакет `internal/checks/docsasbuilt/`, тесты и fixtures,
проектный конфиг `.groundwork/docs-asbuilt.json`, публичное описание
[`docs-asbuilt.md`](docs-asbuilt.md) и шаг `Check docs asbuilt` в существующем
CI job `build, vet, test`. Implementation review выявил только
bookkeeping-замечания по evidence в задачах 5/6 (исправлены в `bde4ff1`);
повторный review — `APPROVE-WITH-NITS`, блокеров нет. CI verification
пройдена (PR #51, push run `52516197047` и PR run `52516207305`, head
`bde4ff1`, attempt 2 после отмены `bootstrap macos`; все 14 jobs зелёные,
watcher — `state: success`, exit `0`), delta сведена в
[`openspec/specs/docs-asbuilt/spec.md`](../openspec/specs/docs-asbuilt/spec.md),
bundle архивирован в
[`add-docs-asbuilt`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/proposal.md);
новый бинарник, слой, релизный пакет и набор CI jobs не вводятся.

## Порядок дальнейшей работы

Выбран путь развития полного anti-drift toolkit. Порядок ниже — план, а не
принятый контракт: каждая проверка оформляется отдельным OpenSpec bundle,
получает contract acceptance до реализации и delivery acceptance до архивации.
Если изменение вводит новый компонент, слой или dependency boundary,
архитектурное решение фиксируется до создания bundle.

1. **`agents static`** (`agents.static`) — реализовано и принято 2026-12-22;
   проверяет управляемый блок правил и ловит исходный класс дефекта: дубли и
   дрейф. Bundle
   [`add-agents-static`](../openspec/changes/archive/2026-12-22-add-agents-static/proposal.md)
   архивирован, контракт сведён в
   [`openspec/specs/agents-static/spec.md`](../openspec/specs/agents-static/spec.md).
2. **`docs.consistency`** — реализовано и принято 2026-12-23; переиспользует
   принятые контракты области селекторов, JSON и exit codes; ADR-0005
   ([`0005-docs-consistency-check.md`](decisions/0005-docs-consistency-check.md))
   принят, OpenSpec bundle
   [`add-docs-consistency`](../openspec/changes/archive/2026-12-23-add-docs-consistency/proposal.md)
   и контракт приняты 2026-12-23
   ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-23-add-docs-consistency/contract-acceptance.md));
   реализация проверена в CI (run `51341749429`, все 14 jobs зелёные),
   delta сведена в
   [`openspec/specs/docs-consistency/spec.md`](../openspec/specs/docs-consistency/spec.md),
   bundle архивирован.
3. **`docs.freshness`** — реализовано и принято 2026-12-25; гигиена
   версий/дат/счётчиков в шапках и навигационных таблиц. ADR-0006
   ([`0006-docs-freshness-check.md`](decisions/0006-docs-freshness-check.md))
   принят, OpenSpec bundle
   [`add-docs-freshness`](../openspec/changes/archive/2026-12-25-add-docs-freshness/proposal.md)
   и контракт приняты 2026-12-24
   ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-25-add-docs-freshness/contract-acceptance.md));
   реализация проверена в CI (run `51770214927`, все 14 jobs зелёные), delta
   сведена в
   [`openspec/specs/docs-freshness/spec.md`](../openspec/specs/docs-freshness/spec.md),
   bundle архивирован.
4. **`adr status`** — реализовано и принято 2026-12-26; проверки жизненного
   цикла решений. ADR-0007
   ([`0007-adr-status-check.md`](decisions/0007-adr-status-check.md), статус:
   принято) и контракт приняты 2026-12-25
   ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-26-add-adr-status/contract-acceptance.md));
   реализация проверена в CI (PR #48, runs `51927309094` и `51927731559`, все
   14 jobs зелёные, включая `bootstrap macos`), delta сведена в
   [`openspec/specs/adr-status/spec.md`](../openspec/specs/adr-status/spec.md),
   bundle
   [`add-adr-status`](../openspec/changes/archive/2026-12-26-add-adr-status/proposal.md)
   архивирован.
5. **`docs.asbuilt`** — реализовано и принято 2026-12-29: ссылки на диапазоны
   строк исходников как evidence без проверки смысла. ADR-0008
   ([`0008-docs-asbuilt-check.md`](decisions/0008-docs-asbuilt-check.md), статус:
   принято) и контракт OpenSpec bundle `add-docs-asbuilt` приняты 2026-12-27
   ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/contract-acceptance.md)).
   Реализация добавлена 2026-12-29 в единый `groundwork` (подкоманда
   `docs.asbuilt`, пакет `internal/checks/docsasbuilt/`, тесты и fixtures,
   проектный конфиг `.groundwork/docs-asbuilt.json`, публичное описание
   [`docs-asbuilt.md`](docs-asbuilt.md) и шаг `Check docs asbuilt` в
   существующем CI job `build, vet, test`); реализация проверена в CI (PR #51,
   run `52516207305`, все 14 jobs зелёные), delta сведена в
   [`openspec/specs/docs-asbuilt/spec.md`](../openspec/specs/docs-asbuilt/spec.md),
   bundle
   [`add-docs-asbuilt`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/proposal.md)
   архивирован.
6. **`gate`** — изменённые файлы → области → тесты; интеграция с CI и
   процессами, требует отдельного архитектурного решения.
7. **`instrument check`** — честность измерительных артефактов; требует
   отдельного решения о формате instrument-данных и конфигурации.

Статус в таблице отражает стадию жизненного цикла: `planned` — отдельного
ADR/bundle ещё нет; `proposed` — ADR и/или OpenSpec bundle подготовлены, но
контракт не принят; `accepted` — контракт принят, реализация может быть
добавлена, но финальная приёмка поставки ещё не получена; `implemented` — есть
реализация, CI evidence и финальная приёмка поставки. До контрактной приёмки
проверка не заявляется реализованной; до финальной приёмки не заявляется
`implemented`.

## Сознательные не-цели

- семантическая правильность прозы и того, что ссылка ведёт к нужному по смыслу
  месту; оценка текста LLM;
- проверка внешних URL;
- замена `pytest`, `ruff`, `mypy`, сборщиков или иных штатных инструментов
  проекта;
- встроенные в ядро предметные семейства, реестры, промпты, доменные контракты,
  машинные пути и имена контейнеров;
- автоматическое одобрение профилей, автоматическое ревью или merge, скрытое
  автоисправление документов и блоков;
- вызов LLM и сетевые запросы в runtime проверок.

## Открытые продуктовые вопросы

Это не обязательства и не скрытый backlog; решения по ним принимаются отдельно:

- единый aggregate `groundwork check` — сейчас подкоманды вызываются отдельно;
- вынос пакетов в публичный Go-библиотечный API — сейчас проект CLI-only,
  пакеты находятся в `internal/`;
- внешняя portability validation новых проверок — по мере реализации; для
  `docs.links` evidence ограничено двумя проверенными профилями, без заявления о
  поддержке произвольных синтаксисов;
- практическая польза и спрос на сторонних проектах проверяются реальными
  прогонами, а не заявляются заранее.
