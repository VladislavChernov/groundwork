# Состав проекта groundwork

`groundwork` состоит из нескольких независимых по назначению частей. Не каждый
потребитель обязан использовать весь проект.

## Архитектурный SSOT

Этот файл является **текущим SSOT архитектуры**: здесь зафиксированы состав
компонентов, границы слоёв и варианты независимого использования. История
почему решения были приняты хранится в [`decisions/`](decisions/).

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
| Текущий состав и границы компонентов | `docs/architecture.md` | README, примеры, старые bundle |
| История архитектурных решений | `docs/decisions/*.md` | commit message без ADR |
| Принятый machine-checkable contract | `openspec/specs/<capability>/spec.md` | active delta и proposal |
| Предлагаемое изменение | `openspec/changes/<slug>/` | код до contract acceptance |
| Фактическое реализованное поведение | код и CI evidence | design/proposal без evidence |
| Публичное объяснение для пользователя | `README.md` и `docs/` | внутренние notes и ignored `review/` |

## Карта компонентов

```text
groundwork
├── workflow harness
│   ├── explicit review gate
│   └── local review reports
├── machine-checkable layer
│   ├── docs.links
│   ├── profiles and approval bindings
│   └── self-check
├── authoring guidance
│   └── human/LLM profile authoring
├── repository contract
│   └── OpenSpec proposals, canonical specs and archive
└── delivery/verification
    ├── GitHub Actions CI
    └── portable CLI releases
```

## Части и расположение

| Часть | Назначение | Основные пути | Нужен Go? |
|---|---|---|---|
| **Workflow harness** | Процессное ревью change bundle и human workflow | `.opencode/`, `AGENTS.md`, `docs/harness/` | Нет для чтения/настройки; OpenCode нужен для запуска review gate |
| **`docs.links`** | Машинная проверка profile-defined ссылок в документации | `cmd/groundwork/`, `internal/checks/docslinks/`, `internal/profile/`, `internal/contract/`, `internal/links/`, `internal/scope/`, `internal/output/`, `docs/docs-links.md`, `docs/profile-schema.md` | Нужен только для сборки из исходников; пользователь может использовать portable binary |
| **Self-check** | Проверка собственных profiles, fixtures и expected results проекта | `internal/selfcheck/`, `internal/testdata/selfcheck/`, `docs/self-check.md`, CI job `self-check` | Нужен для запуска CLI из исходников; в CI Go уже устанавливается |
| **Profile authoring** | Инструкции человеку и LLM по подготовке draft profile и evidence | `docs/llm-profile-authoring.md`, `docs/profile-schema.md`, `docs/docs-links.md` | Нет; core LLM не вызывает |
| **OpenSpec contract** | Предложения, канонические требования, acceptance и архив bundle | `openspec/project.md`, `openspec/changes/`, `openspec/specs/` | Нет |
| **CI и delivery** | Форматирование, build, vet, tests, cross-build и release evidence | `.github/workflows/verify.yml`, `CHANGELOG.md`, архивные release records | Go выполняется только в CI |

## Минимальные варианты использования

### Нужен только workflow harness

Используйте:

```text
.opencode/
AGENTS.md
docs/harness/
```

`review/` создаётся локально при запуске и исключён из Git. `internal/`, `cmd/`,
профили `docs.links` и Go toolchain для review gate не нужны.

### Нужен только `docs.links`

Используйте portable binary `groundwork` и профиль по
`docs/profile-schema.md`. Для разработки или сборки из исходников нужны:

```text
cmd/groundwork/
internal/checks/docslinks/
internal/profile/
internal/contract/
internal/links/
internal/scope/
internal/output/
```

Harness не является runtime-зависимостью `docs.links`.

### Нужен только self-check

Self-check предназначен прежде всего для владельца самого репозитория
`groundwork`: он проверяет repository-owned manifest и fixtures. Его нельзя
считать универсальным пользовательским сканером без собственного manifest и
expected results.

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

- Harness может запускать или сопровождать checks, но checks core не зависит от
  harness.
- Self-check потребляет pipeline `docs.links`, но обычный `docs.links` scan не
  запускает self-check автоматически.
- Profile-defined families, syntax, catalogs и resolution rules не являются
  hardcoded defaults core.
- Portable binary — основной способ использования machine-checkable слоя без
  локального Go.
- OpenSpec и release evidence описывают процесс проекта; они не являются
  runtime-зависимостями CLI.

## Что не является отдельным runtime-компонентом

- `README.md` и `docs/` — документация;
- `openspec/` — контракт и история изменений;
- `.github/workflows/` — CI automation;
- `review/` — локальные ignored process reports, не публикуемый продуктовый
  каталог;
- внешняя portability validation — evidence для ограниченного claim, а не
  обязательная runtime-функция.
