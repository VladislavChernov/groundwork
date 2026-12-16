# groundwork

`groundwork` — независимый MIT-проект, собирающий переносимые практики работы с
любой LLM: workflow harness (правила, skills, human gates) и machine-checkable
слой (checks, profiles, evidence).

В v0.3.0 реализованы вертикальные срезы machine-checkable слоя —
[`docs.links`](docs/docs-links.md), включая Markdown-aware
`source_scope.source_types`. Первый явный workflow-срез harness —
review gate для change bundle; он не смешивается с ядром проверок.

## Статус

- Реализация v0.3.0 собирается и проверяется в GitHub Actions: `gofmt`,
  `go vet`, `go test ./...` и кросс-сборка под Linux, Windows и macOS.
- Пользовательский runtime поставляется как portable binary: устанавливать Go,
  Python или Docker не требуется.
- Разработка ведётся на Go; локальный Go нужен только для сборки из исходников.
- Лицензия — **MIT**.

## Слои

- **Harness** — workflow, правила, skills, reviewer и human gates. Он может
  вызывать проверки, но не является их runtime-зависимостью.
- **Machine-checkable слой** — checks, profiles и evidence. Проверки
  запускаются автономно: из CLI, CI или другого harness.

Запуск review gate выполняется только по явной команде
[`/review-change`](docs/harness/review-gate.md); автоматического ревью всех
изменений нет.

Ядро не содержит встроенных предметных семейств. Всё, что относится к
конкретному репозиторию, задаётся его профилем.

## Быстрый старт

Собрать бинарник из исходников:

```sh
go build -o groundwork ./cmd/groundwork
```

Запустить проверку по профилю:

```sh
./groundwork docs.links --profile path/to/profile.json
```

Результат — JSON в stdout. Флаги:

| Флаг | Смысл |
|---|---|
| `--profile <path>` | Профиль проверки (обязателен). |
| `--root <path>` | Явный корень; приоритетнее корня из профиля и discovery. |
| `--output <path>` | Записать JSON в файл вместо stdout. |
| `--pretty` | Отступ в два пробела. |

Exit codes: `0` — clean, `1` — findings, `2` — ошибка входа или конфигурации.
Служебные команды: `groundwork version`, `groundwork help`.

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
  watcher GitHub Actions после push и его обязательное правило.
- [`docs/self-check.md`](docs/self-check.md) — явная проверка собственных
  profiles и fixtures в CI.
- [`docs/error-kinds.md`](docs/error-kinds.md) — стабильность error kinds,
  плюсы и минусы решений и отложенные расширения.
- [`docs/architecture.md`](docs/architecture.md) — состав компонентов и
  варианты использования только нужной части проекта.
- [`docs/decisions/`](docs/decisions/) — история архитектурных решений.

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
- ссылки на строки исходников вида `file.py:line`;
- consistency/freshness и статусы документов;
- оценка текста LLM;
- автоматическое или ambient-ревью всех задач и автоматическое выполнение OpenSpec;
- иные workflow harness за пределами явного review gate.

## Разработка

OpenSpec-контракт проекта находится в [`openspec/`](openspec/). Изменения
проходят через change bundle: proposal, design, delta spec и tasks. Проверки
выполняются в CI; локальный toolchain не обязателен.
