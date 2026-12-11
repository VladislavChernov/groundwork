# Proposal: docs.links — структурная проверка ссылок в документах

## Почему

Ссылка может оставаться синтаксически правдоподобной после перемещения раздела
или изменения реестра. Нужен узкий, проверяемый первый срез для явных
структурных ссылок, который не объявляет непроверенные или неразобранные входы
чистыми.

### Происхождение проекта

`groundwork` вырос из локального workflow harness, использовавшегося при работе над
OHW, и из повторяющихся практик всего курса. Этот change извлекает один
machine-checkable слой из harness/курсового опыта, но не копирует harness и не
делает его runtime-зависимостью. Harness остаётся process/human-gates слоем;
`docs.links` может быть вызван им, CI или отдельным проектом.

### Наблюдаемое в OHW — evidence, не контракт groundwork

Следующие сведения описывают конкретную реализацию и отчёты Dz4, а не
переносимость на другие репозитории:

| Наблюдение | Источник |
|---|---|
| Dz4 намеренно ограничивает проверку секций явной формой `<file> §N`: прежняя эвристика «ближайший файл в строке» дала 15 срабатываний, в основном ложных; голые `§N` и неоднозначные ключи не резолвятся. | `D:\Otus\ohw\Dz4\prototype\tests\test_doc_links.py:8-27` |
| В конкретном тестовом коде Dz4 распознаются `<file> §N`, `ADR-NNN` и `Lx-yy`, а ADR и invariants сверяются с его регистрами. Это наблюдаемая грамматика одного проекта, не core enum и не универсальный profile format. | `D:\Otus\ohw\Dz4\prototype\tests\test_doc_links.py:38-49,153-184` |
| Dz4 имеет guard покрытия: требует достаточное число секционных кандидатов и минимальную долю проверенных, чтобы деградация резолвера не выглядела зелёной. | `D:\Otus\ohw\Dz4\prototype\tests\test_doc_links.py:187-199` |
| Селектор `docs` в Dz4 связывает конкретные пути `Dz4/docs/*`, `CONCEPT.md`, `AGENTS.md` и другие README с тремя отдельными тестами; это проектная конфигурация Dz4, не универсальная схема путей. | `D:\Otus\ohw\Dz4\prototype\infra\gate_selectors.yaml:20-33` |
| Отчёт Dz4 указывает 141 проверенную ссылку из 230, три пойманных искусственно внесённых дефекта и ограничение: структурная проверка не распознаёт семантически неверную ссылку на существующий, но не тот раздел. | `D:\Otus\ohw\Dz4\analitic\eval\dataset_and_docs_review.md:340-358` |
| Общий fixture Dz4 требует найти корень по маркерам и завершает проверку ошибкой, если корень не найден; комментарий фиксирует прежний вакуумный pass/skip. | `D:\Otus\ohw\Dz4\prototype\tests\conftest.py:41-81` |
| As-built ссылки `file.py:line` проверяются отдельным тестом; он проверяет существование файла и диапазона строк, но не смысл утверждения. | `D:\Otus\ohw\Dz4\prototype\tests\test_as_built_references.py:1-14,30-45,119-141` |
| Черновик course postmortem отделяет переносимые практики от доменных привязок и отмечает, что часть живых документов оставалась устаревшей при зелёных гардах. Это аналитическая заметка вне репозитория, а не поведение теста. | `D:\Otus\_local\ohw-postmortem.md:51-62,72-73,158-164` |

Эти строки — evidence о Dz4 как одном примере практики. Dz4 test code использует
собственные пути, имена документов и registries; оно не является `groundwork`
profile и не задаёт синтаксический enum для core.

### Статус ранних заметок

Ранняя заметка об идее `groundwork` содержит предварительные reference examples
(`D:\Otus\_local\archkit-idea.md:22-37`). Это исторический материал, не
нормативный список семей или грамматика core. Источник не редактируется.

План OHW также содержит упоминание Python runner/tool-program для orchestration (`D:\Otus\_local\OHW_AGENT_DIALOG.md:414-416`). Это историческая orchestration guidance, не выбранный runtime-стек groundwork и не scope `docs.links`; выбор стека остаётся отдельным решением после ревью. Источник не редактируется.

### Что предлагается для groundwork

`docs.links` — первый вертикальный срез независимого MIT-проекта. Он проверяет
только настроенные document references, получает корень/область сканирования и
target registries из конфигурации, возвращает стабильный JSON и отделяет findings
от ошибки конфигурации или входа.

Core проверяет только families, объявленные профилем. Для каждого family профиль
задаёт stable identifier, syntax/pattern и режим; enabled family также получает
target catalog/registry и resolution rules. `reference.family` содержит ровно
этот configured identifier; набор
идентификаторов открыт и не задаётся core. Например, профиль может объявить
`requirement` для `REQ-123` или `decision` для `RFC-42`; это иллюстрации модели,
не built-in parsers.

Профиль хранится отдельным machine-readable file по логическому контракту
`docs/profile-schema.md`. Validator обязан проверять его до сканирования.
`draft` profile остаётся на schema/evidence review, не запускает scan и не может
дать clean/final acceptance; для использования нужен human approval record.
Optional LLM authoring по `docs/llm-profile-authoring.md` выдаёт draft profile и
evidence report, но не пишет файлы и не вызывается runtime core.

Профиль — отдельный machine-readable input, описанный в `docs/profile-schema.md`.
Детерминированный validator проверяет его до сканирования. `draft` profile может
быть проверен на структуру, но не запускает scan и не даёт clean; для scan и
portability/clean claim нужен human-approved профиль с approval record.
`docs/llm-profile-authoring.md` описывает optional процесс, в котором отдельная
LLM возвращает draft profile и evidence report. Этот процесс не является
runtime-функцией core и не записывает файлы без human approval.

Обнаружение и проверка разделены: syntax detection остаётся активным для
объявленного family при отключённой проверке, а candidate получает
`unscanned_reference` с причиной `family_disabled`. Профиль может также явно
объявить detection-only family без resolver; его candidates получают
`family_unconfigured`. Ни один из этих исходов не должен выглядеть как clean.
Dz4 может быть представлен отдельным example profile, но его синтаксисы и
registries не переносятся в core.

Это предложение не переносит Dz4-пути, filenames, порог покрытия `25%`, правила
исключений или имена registry в core. В Dz4 они являются наблюдаемыми деталями
его проекта. Предлагаемые правила для независимого проекта нормативно заданы в
`specs/docs-links/spec.md`.

## Что делаем

- Определяем конфигурируемый способ выбрать root, source scope, exclusions,
  profile-defined reference families и их target catalogs/registries.
- Фиксируем однозначную обработку явных ссылок и состояний
  `resolved` / `unresolved` / `ambiguous` / `unscanned`.
- Определяем contract JSON: finding kind, source, reference, target, status,
  reason, message и summary; результаты должны быть повторяемыми и стабильными.
- Фиксируем exit codes: `0` — clean в пределах явно заданного scope, `1` —
  findings, `2` — ошибка конфигурации или входа.
- После отдельного решения пользователя о технологическом стеке реализуем
  синтетическую фикстуру и проверку контракта. До такого решения реализация
  заблокирована.

## Не входит

- Семантическая правильность прозы и доказательство того, что ссылка ведёт к
  месту, которое автор имел в виду.
- Проверка внешних URL и Markdown-якорей.
- As-built ссылки вида `file.py:line` или проверка диапазонов строк.
- Consistency/freshness, статусы ADR, instrument checks и общий gate.
- LLM judging, доменные проверки OHW/Dz4 или workflow/harness.
- Заявление о переносимости до валидации на внешних репозиториях.

## Спека

- `design.md` фиксирует поведение и границы без выбора реализации.
- `specs/docs-links/spec.md` содержит EARS/WHEN-THEN требования к корню,
  конфигурации, семействам ссылок, JSON, ошибкам и критериям приёмки.
- Требования ограничивают `docs.links`; остальные команды и проверки в этот
  change не входят.

## Проверка

### Сначала — документация

1. Провести ревью `README.md`, `docs/docs-links.md`, `docs/profile-schema.md`,
   `docs/llm-profile-authoring.md`, `docs/examples/links-profile.example.json`,
   `openspec/project.md`, proposal, design, spec и `tasks.md` на точность evidence,
   полноту failure cases и проверяемость требований.
2. Отдельно зафиксировать принятие или корректировку контракта до реализации.
   Такое одобрение контракта не является финальной приёмкой поставки. После
   документационного ревью пользователь должен отдельно решить, какой
   технологический стек выбрать; в этом bundle стек не выбран.

### Позже — синтетическая фикстура и исследование переноса

После отдельного решения о стеке синтетическая фикстура должна использовать
минимум два нейтральных profile-defined family, например `requirement` с
`REQ-123` и `decision` с `RFC-42` (как тестовые patterns, не built-ins). Она
проверяет валидные ссылки, unresolved/ambiguous resolution, disabled family,
detection-only/unconfigured family, invalid profile, draft status, approval gate,
JSON и exit codes. Отдельная LLM authoring simulation проверяет, что report
содержит evidence paths/lines, observed/inferred/unknown, ambiguity/unknown cases,
а профиль остаётся draft без human approval. Синтаксис fixture families не
должен совпадать с Dz4 как обязательным шаблоном.

Синтетическая фикстура обязательна для проверки и финальной приёмки первой
поставки. Для portability claim позднее проверяются минимум два несвязанных
внешних репозитория с различающимися family configurations (разные IDs и/или
patterns/registries), чистыми контролями и искусственными дефектами. Это не
условие финальной приёмки/архивации v0.1, если пользователь отдельно не включит
portability claim в критерии поставки. Для portability evidence фиксируются
false positives, false negatives, повторяемость, стоимость настройки и
человеческая приёмка/триаж. До такой проверки переносимость не заявляется.
