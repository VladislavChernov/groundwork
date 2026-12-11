# groundwork

> **Статус: реализация v0.1 проверена в CI.** gofmt, `go vet`, `go test` и
> кросс-сборка выполняются в GitHub Actions; локальный Go не требуется.

`groundwork` — независимый MIT-проект, собирающий переносимые практики работы с
любой LLM: workflow harness (правила, skills, human gates) и machine-checkable
слой (checks, profiles, evidence). Проект вырос из практики выполнения домашек
OHW, но не зависит от OHW и не копирует его. Сейчас это гипотеза и начало
реализации, а не готовый или переносимый инструмент.

## Статус и независимость

- Проект независим от OHW, Dz4, `graduation-project` и `ohw-kit`; это не часть
  монорепозитория OHW и не его runtime-зависимость.
- OHW используется только как **источник происхождения и наблюдаемых примеров**.
  Его пути, домены, профили, имена реестров и поведение не являются значениями
  по умолчанию или обязательными контрактами `groundwork`; перенос кода из OHW не
  предполагается.
- Проект вырос из локального workflow harness, который использовался при работе
  над домашками OHW (`D:\Otus\harness\.opencode`), и обогащается практиками,
  полученными из всех ДЗ: evidence, честные измерения, gates, profiles и
  machine-checkable enforcement.
- Слои остаются раздельными: harness отвечает за workflow и human gates (правила,
  skills, reviewer, policies), а machine-checkable слой — за проверки, profiles и
  evidence. Harness может вызывать checks, но core не зависит от harness; checks
  также могут использоваться CI или отдельным проектом.
- Текущий вертикальный срез — machine-checkable слой (`docs.links`). Harness-слой
  будет добавлен отдельными change bundle и не смешивается с core.
- Лицензия проекта по окончательному решению — **MIT**.
- Реализация v0.1 ведётся на Go; пользовательский runtime должен поставляться
  как portable binary/archive без требования устанавливать Go, Python или Docker.
- OpenSpec-контракт принят пользователем; реализация v0.1 проходит `gofmt`,
  `go vet`, `go test` и кросс-сборку в GitHub Actions.

## Первый срез: `docs.links`

Первый срез — конфигурируемое ядро и profile-defined reference families, а не
фиксированный набор синтаксисов. Профиль проекта задаёт для каждого семейства
стабильный identifier, syntax/pattern и режим проверки; enabled family также
получает target catalog/registry и resolution rules. `reference.family` всегда
берётся из этого профиля; закрытого core enum нет.

Профиль — отдельный machine-readable input. Его логический контракт описан в
[`docs/profile-schema.md`](docs/profile-schema.md), а иллюстративный JSON — в
[`docs/examples/links-profile.example.json`](docs/examples/links-profile.example.json).
Draft profile требует человеческого ревью и не допускается к scan/clean claim;
profile approval фиксирует человек и связывает точный `metadata.profile_version`
с нормализованным scope. Scan-affecting profile edit делает approval stale и
блокирует scan до повторного review.

Ядро не содержит built-in правил для Dz4-ссылок или иных предметных семейств.
Примеры вида `REQ-123`, `RFC-42`, `DOC-7` и anchors иллюстрируют только то, что
может описать профиль; они не являются реализованными parsers. Выключенное
семейство продолжает распознаваться по объявленному в профиле pattern и выдаёт
`unscanned_reference` с причиной `family_disabled`. Объявленное в режиме
detection-only семейство без resolver выдаёт `family_unconfigured`. Подробнее —
[`docs/docs-links.md`](docs/docs-links.md).

Создание profile draft отдельной LLM описано в
[`docs/llm-profile-authoring.md`](docs/llm-profile-authoring.md). Это optional
authoring workflow: deterministic core не вызывает LLM и не меняет профиль
молча. Реализации пока нет.

`docs.links` возвращает findings, JSON summary и exit codes `0` (clean только в
пределах активного profile/scope), `1` (findings/unscanned) и `2`
(configuration/input error). Пустой профиль без включённых семейств — ошибка, не
clean.

Сначала контракт проверяется на синтетической фикстуре с нейтральными
profile-defined семействами. Для portability claim позднее потребуются два
несвязанных внешних репозитория с различающимися family IDs и/или syntax/registry
profiles, а не повторение одного набора Dz4-синтаксисов. Это не условие
архивации v0.1, если пользователь отдельно не включит portability claim в
критерии поставки. Пока такой проверки нет, переносимость не заявляется.

## Не входит в текущий scope

- семантическая правильность прозы и того, что ссылка ведёт именно к нужному по
  смыслу месту;
- проверка внешних URL;
- ссылки на строки исходников вида `file.py:line` и отдельная as-built проверка;
- consistency/freshness, статусы ADR и проверки инструментов измерения;
- оценка текста LLM;
- предметные домены OHW/Dz4 и копирование их путей или регистров в ядро;
- harness, агентский workflow и автоматизация OpenSpec.

## Происхождение наблюдений

Ниже — источники практики, а не зависимости или спецификация совместимости:

- `D:\Otus\ohw\Dz4\prototype\tests\test_doc_links.py:8-27,38-49,121-199`
  — консервативная проверка явных ссылок и guard покрытия;
- `D:\Otus\ohw\Dz4\prototype\infra\gate_selectors.yaml:20-33` — фактический
  выбор проверок для документов Dz4;
- `D:\Otus\ohw\Dz4\analitic\eval\dataset_and_docs_review.md:340-358` — отчёт
  о найденных примерах и границах структурной проверки;
- `D:\Otus\ohw\Dz4\prototype\tests\conftest.py:41-81` — отказ от вакуумного
  прохождения при не найденном корне;
- `D:\Otus\_local\ohw-postmortem.md:51-62,72-73` — разделение переносимых
  практик, доменных привязок и ограничений зелёных гардов.
- `D:\Otus\_local\archkit-idea.md:13-16,22-37` — ранняя идея о generic core и
  project profiles; это provenance, не утверждение о готовой переносимости.
- `D:\Otus\_local\OHW_AGENT_DIALOG.md:414-416` — историческая заметка об
  orchestration через Python runner/tool-program; это не выбор runtime-стека
  groundwork. Стек остаётся отложенным.

Подробное различение наблюдаемого поведения и предлагаемого контракта находится
в `openspec/changes/add-docs-links/proposal.md`.
