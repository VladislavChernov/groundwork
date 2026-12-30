# Цели и определения проверок groundwork

**Статус:** описание цели и восьми исходных проверок. Актуально на 2026-12-30.
**Верхнеуровневый SSOT:** [`PROJECT.md`](../PROJECT.md).
**Текущие статусы, evidence и порядок работ:** [`roadmap.md`](roadmap.md).
**Общий концепт:** [`concept.md`](concept.md).
**Не является:** верхнеуровневым или архитектурным SSOT, поведенческим
контрактом или планом. Состав и границы компонентов находятся в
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

## Исходные проверки

Ниже — восемь проверок, с которых начиналась идея проекта. Документ фиксирует,
что проверка должна обнаруживать и где проходит её граница. Текущий статус,
evidence, этапы и порядок работ ведутся только в
[`roadmap.md`](roadmap.md); описание здесь не означает реализацию.

| Проверка | Назначение и граница | Контракт и описание |
|---|---|---|
| `docs.links` | Profile-defined структурные ссылки в Markdown и plain-документах и их разрешение по каталогам записей; guard собственного покрытия через `self-check`. Вне scope: семантика, внешние URL, as-built ссылки, consistency/freshness и оценка LLM. | [`openspec/specs/docs-links/spec.md`](../openspec/specs/docs-links/spec.md), [`docs-links.md`](docs-links.md) |
| `docs.consistency` | Реестр снятых символов/лексики в одном месте, обнаружение возврата снятого символа, meta-guard «правило ещё ловит» через probes и явные исключения с обнаружением неиспользованных. | [`openspec/specs/docs-consistency/spec.md`](../openspec/specs/docs-consistency/spec.md), [`docs-consistency.md`](docs-consistency.md) |
| `docs.asbuilt` | Ссылки вида `file.py:line-range` указывают на существующий диапазон строк; смысл ссылки не проверяется. | [`openspec/specs/docs-asbuilt/spec.md`](../openspec/specs/docs-asbuilt/spec.md), [`docs-asbuilt.md`](docs-asbuilt.md) |
| `docs.freshness` | Версии/даты/счётчики в шапках против объявленных детерминированных источников и существование локальных целей навигационных таблиц. | [`openspec/specs/docs-freshness/spec.md`](../openspec/specs/docs-freshness/spec.md), [`docs-freshness.md`](docs-freshness.md) |
| `agents.static` | Управляемый блок правил в файлах инструкций агента не дублируется, совпадает с каноническим источником, объявленные ссылки на генераторы/скрипты существуют. | [`openspec/specs/agents-static/spec.md`](../openspec/specs/agents-static/spec.md), [`agents-static.md`](agents-static.md) |
| `gate` | Изменённые файлы → области → тесты; неизвестная область → полный прогон; пустой список файлов не успех; frozen-зависимости из lock-файла; явные не-цели. Текущий CI гоняет фиксированную матрицу `verify.yml`, а не area-gate. | Отдельного контракта пока нет; статус и условия запуска среза — в [`roadmap.md`](roadmap.md) |
| `adr.status` | Жизненный цикл ADR: статусы и словарь, цепочки замен, реестры решений и статусные утверждения. | [`openspec/specs/adr-status/spec.md`](../openspec/specs/adr-status/spec.md), [`docs-adr-status.md`](docs-adr-status.md) |
| `instrument check` | `unknown ≠ 0`, `n=1` не результат, числитель со знаменателем, `--check` ничего не перезаписывает, каждая константа с `seen_in_raw`, version-independent поля отдельно, доменные списки импортируются из production-кода. | Отдельного контракта пока нет; статус и условия запуска среза — в [`roadmap.md`](roadmap.md) |

`self-check`, переносимый harness, `groundwork-ci-watch`, CI и release package
являются частями проекта, но не входят в восемь исходных проверок; их статусы
и evidence также ведутся в [`roadmap.md`](roadmap.md).
