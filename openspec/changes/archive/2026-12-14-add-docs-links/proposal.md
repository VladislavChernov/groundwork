# Proposal: docs.links — структурная проверка ссылок в документах

## Почему

Ссылка может оставаться синтаксически правдоподобной после перемещения раздела
или изменения реестра. Нужен узкий, проверяемый первый срез для явных
структурных ссылок, который не объявляет непроверенные или неразобранные входы
чистыми.

## Основания

Практика проверки документов даёт несколько переносимых уроков:

- синтаксис ссылок зависит от проекта, поэтому его нужно объявлять в профиле, а
  не угадывать по тексту или зашивать в ядро;
- неполный прогон не должен выглядеть зелёным: отсутствующий корень, пустая
  область или недоступный реестр — ошибка, а не пустой clean;
- корень ищется детерминированно по явным маркерам; ноль или несколько
  кандидатов — ошибка, а не выбор первого;
- структурная проверка подтверждает только разрешимость ссылки и не заменяет
  семантическую проверку текста человеком.

Эти уроки не задают универсальные пути, имена реестров или формат конфигурации.

## Что предлагается для groundwork

`docs.links` — первый вертикальный срез независимого MIT-проекта. Он проверяет
только настроенные document references, получает корень/область сканирования и
target catalogs из конфигурации, возвращает стабильный JSON и отделяет findings
от ошибки конфигурации или входа.

Core проверяет только families, объявленные профилем. Для каждой family профиль
задаёт stable identifier, syntax/pattern и режим; enabled family также получает
target catalog и resolution rules. `reference.family` содержит ровно этот
configured identifier; набор идентификаторов открыт и не задаётся core.
Например, профиль может объявить `requirement` для `REQ-123` или `decision` для
`RFC-42`; это иллюстрации модели, не built-in parsers.

Профиль хранится отдельным machine-readable file по контракту
`docs/profile-schema.md`. Детерминированный validator проверяет его до
сканирования. `draft` profile может быть проверен на структуру, но не запускает
scan и не даёт clean; для scan и clean claim нужен human-approved профиль с
approval record. Optional LLM authoring по `docs/llm-profile-authoring.md`
выдаёт draft profile и evidence report, но не пишет файлы и не вызывается
runtime core.

Обнаружение и проверка разделены: syntax detection остаётся активным для
объявленной family при отключённой проверке, а candidate получает
`unscanned_reference` с причиной `family_disabled`. Профиль может также явно
объявить detection-only family без resolver; её candidates получают
`family_unconfigured`. Ни один из этих исходов не должен выглядеть как clean.

Предлагаемые правила нормативно заданы в `specs/docs-links/spec.md`; конкретная
сериализация v1 (`template-v1`, `records`, `exact`) описана в
`docs/docs-links.md` и зафиксирована change bundle `add-docs-links-cli`.

## Что делаем

- Определяем конфигурируемый способ выбрать root, source scope, exclusions,
  profile-defined reference families и их target catalogs.
- Фиксируем однозначную обработку явных ссылок и состояний
  `resolved` / `unresolved` / `ambiguous` / `unscanned`.
- Определяем contract JSON: finding kind, source, reference, target, status,
  reason, message и summary; результаты должны быть повторяемыми и стабильными.
- Фиксируем exit codes: `0` — clean в пределах явно заданного scope, `1` —
  findings, `2` — ошибка конфигурации или входа.
- Реализуем синтетическую фикстуру и проверку контракта в CI.

## Не входит

- Семантическая правильность прозы и доказательство того, что ссылка ведёт к
  месту, которое автор имел в виду.
- Проверка внешних URL и Markdown-якорей.
- As-built ссылки вида `file.py:line` или проверка диапазонов строк.
- Consistency/freshness, статусы документов, instrument checks и общий gate.
- LLM judging, project-specific доменные проверки или workflow/harness.
- Заявление о переносимости до валидации на внешних репозиториях.

## Спека

- `design.md` фиксирует поведение и границы.
- `specs/docs-links/spec.md` содержит EARS/WHEN-THEN требования к корню,
  конфигурации, семействам ссылок, JSON, ошибкам и критериям приёмки.
- Требования ограничивают `docs.links`; остальные команды и проверки в этот
  change не входят.

## Проверка

1. `gofmt`, `go build ./...`, `go vet ./...`, `go test ./...` и кросс-сборка
   выполняются в GitHub Actions.
2. Синтетическая фикстура использует минимум две нейтральные profile-defined
   families, например `requirement` с `REQ-123` и `decision` с `RFC-42` (как
   тестовые patterns, не built-ins). Она проверяет валидные ссылки,
   unresolved/ambiguous resolution, disabled family, detection-only family,
   invalid profile, draft status, approval gate, JSON и exit codes.
3. CLI smoke-тест собранного бинарника проверяет exit `0` (clean), `1`
   (findings) и `2` (error).
4. Для portability claim позднее проверяются минимум два несвязанных внешних
   репозитория с различающимися family configurations (разные IDs и/или
   patterns/registries), чистыми контролями и искусственными дефектами. Это не
   условие финальной приёмки v0.1, если пользователь отдельно не включит
   portability claim в критерии поставки. До такой проверки переносимость не
   заявляется.
