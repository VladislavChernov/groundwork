# Соглашения проекта groundwork

`groundwork` — независимый проект под лицензией MIT, собирающий переносимые
практики работы с любой LLM в двух раздельных слоях: workflow harness и
machine-checkable checks/profiles/evidence. Он не зависит от внешних проектов,
их путей, доменных сущностей или конфигураций.

## Верхнеуровневый SSOT

Единый SSOT проекта — корневой [`PROJECT.md`](../PROJECT.md). Он фиксирует
назначение, границы, инварианты, статусы, текущее состояние и иерархию
источников истины. Этот файл остаётся каноническим соглашением о ведении
OpenSpec, формате change bundle и acceptance; архитектурный SSOT —
`docs/architecture.md`, SSOT принятого поведения — канонические specs в
`openspec/specs/`.

## Текущая стадия

Реализована версия v0.5.0: единый checks CLI `groundwork` с подкомандами
`docs.links` (default-профиль `.groundwork/profile.json`), `agents.static`
(default-конфиг `.groundwork/agents-static.json`), `docs.consistency`,
`docs.freshness`, `adr.status`, `docs.asbuilt` и `self-check`, переносимый harness (`BOOTSTRAP.md`, каталог частей `harness/` с
`manifest.json`, адаптеры, модуль настройки `docs-links`, SDD, presets и review
gate), отдельный настраиваемый бинарник `groundwork-ci-watch` с проектным
конфигом и POSIX `sh` hooks. Релиз собирается для 6 целей: по два бинарника на
цель, архивы `.tar.gz`/`.zip`, `SHA256SUMS` и bootstrap-матрица
Linux/Windows/macOS. Компиляция и verification выполняются в GitHub Actions
(`gofmt`, `go vet`, `go test`, self-check, валидация каталога и конфига,
кросс-сборка, проверка архивов); локальный Go для этого не требуется. Релиз
`v0.5.0` опубликован 2026-12-30: tag `v0.5.0` (`aae144e`), GitHub Release
https://github.com/VladislavChernov/groundwork/releases/tag/v0.5.0 — 6 архивов
и `SHA256SUMS`; сборка — push run `52732138519` (`4280458`, PR #52), все 14 jobs
зелёные; release bundle перенесён в
`openspec/changes/archive/2026-12-30-add-release-v0.5.0/`.

Change bundle `add-portable-harness` реализован, прошёл CI verification
(PR #42, PR #43 и push-прогоны в `main`, все 14 jobs зелёные) и принят
пользователем 2026-12-21. Релиз `v0.4.0` опубликован; delta specs сведены в
канонические `openspec/specs/harness-bootstrap/spec.md`,
`harness-docs-links-setup/spec.md`, `ci-watcher/spec.md`,
`harness-release/spec.md` и `docs-links/spec.md`, bundle перенесён в
`openspec/changes/archive/2026-12-21-add-portable-harness/`.

Продуктовая цель, возможные части и порядок работ зафиксированы в
`docs/concept.md`; детальная карта проверок и их статусов — в `docs/goals.md`.
Выбран путь развития полного anti-drift toolkit; из восьми исходных проверок
реализованы и приняты `docs.links`, `agents.static`, `docs.consistency`,
`docs.freshness`, `adr status` и `docs.asbuilt`; остальные две проверки
(`gate`, `instrument check`) запланированы. Для `docs.freshness`
контракт принят 2026-12-24
([`contract-acceptance.md`](../openspec/changes/archive/2026-12-25-add-docs-freshness/contract-acceptance.md),
ADR-0006), реализация проверена в CI (run `51770214927`, head `82e82a4`, все
14 jobs зелёные), финальная приёмка поставки получена 2026-12-25. Для
`adr status` ADR-0007 и контракт приняты 2026-12-25
([`contract-acceptance.md`](../openspec/changes/archive/2026-12-26-add-adr-status/contract-acceptance.md)),
реализация проверена в CI (PR #48, runs `51927309094` и `51927731559`, все 14
jobs зелёные, включая `bootstrap macos`), финальная приёмка поставки получена
2026-12-26; delta сведена в
[`openspec/specs/adr-status/spec.md`](specs/adr-status/spec.md), bundle
перенесён в `openspec/changes/archive/2026-12-26-add-adr-status/`.

`docs.asbuilt` — `implemented`: ADR-0008
([`0008-docs-asbuilt-check.md`](../docs/decisions/0008-docs-asbuilt-check.md),
статус: принято) и контракт OpenSpec bundle `add-docs-asbuilt` приняты
2026-12-27
([`contract-acceptance.md`](../openspec/changes/archive/2026-12-29-add-docs-asbuilt/contract-acceptance.md)).
Реализация добавлена 2026-12-29 в единый `groundwork`: подкоманда
`docs.asbuilt`, пакет `internal/checks/docsasbuilt/`, тесты и fixtures, проектный
конфиг `.groundwork/docs-asbuilt.json`, публичное описание
[`docs/docs-asbuilt.md`](../docs/docs-asbuilt.md) и шаг `Check docs asbuilt` в
существующем CI job `build, vet, test`. Implementation review выявил только
bookkeeping-замечания по evidence в задачах 5/6 (исправлены в `bde4ff1`);
повторный review — `APPROVE-WITH-NITS`, блокеров нет. CI verification
пройдена (PR #51, push run `52516197047` и PR run `52516207305`, head
`bde4ff1`, attempt 2 после отмены `bootstrap macos`; все 14 jobs `success`;
watcher — `state: success`, exit `0`), финальная приёмка поставки получена
2026-12-29. Delta сведена в
[`openspec/specs/docs-asbuilt/spec.md`](specs/docs-asbuilt/spec.md), bundle
перенесён в `openspec/changes/archive/2026-12-29-add-docs-asbuilt/`; новый
бинарник, слой, релизный пакет и набор CI jobs не вводятся.

`agents.static` (ADR-0003): ADR и контракт приняты 2026-12-22, реализация
проверена в CI (PR #45, все 14 jobs зелёные) и принята в поставке 2026-12-22.
Delta сведена в `openspec/specs/agents-static/spec.md`, bundle перенесён в
`openspec/changes/archive/2026-12-22-add-agents-static/`.

`docs.consistency` — `implemented`: ADR-0005
(`docs/decisions/0005-docs-consistency-check.md`, статус: принято) и контракт
приняты 2026-12-23 ([`contract-acceptance.md`](../openspec/changes/archive/2026-12-23-add-docs-consistency/contract-acceptance.md));
OpenSpec bundle (proposal, design, delta spec, задачи): реализация, тесты,
fixtures и проектный конфиг добавлены, CI verification пройдена (PR #47, run
`51341749429`, все 14 jobs зелёные), финальная приёмка поставки получена
2026-12-23. Delta сведена в `openspec/specs/docs-consistency/spec.md`, bundle
перенесён в
`openspec/changes/archive/2026-12-23-add-docs-consistency/`; CLI, релизный
пакет и набор CI jobs не менялись.

`docs.freshness` — `implemented`: ADR-0006
(`docs/decisions/0006-docs-freshness-check.md`, статус: принято) и контракт
приняты 2026-12-24
([`contract-acceptance.md`](../openspec/changes/archive/2026-12-25-add-docs-freshness/contract-acceptance.md));
реализация, тесты, fixtures, проектный конфиг и публичное описание добавлены
2026-12-24, CI verification пройдена (run `51770214927`, все 14 jobs зелёные),
финальная приёмка поставки получена 2026-12-25. Delta сведена в
[`openspec/specs/docs-freshness/spec.md`](specs/docs-freshness/spec.md), bundle
перенесён в
`openspec/changes/archive/2026-12-25-add-docs-freshness/`; новый бинарник,
релизный пакет и набор CI jobs не вводились.

`adr status` — `implemented`: ADR-0007
([`0007-adr-status-check.md`](../docs/decisions/0007-adr-status-check.md),
статус: принято) и OpenSpec bundle `add-adr-status` (proposal, design, delta
spec, задачи) подготовлены; контракт принят 2026-12-25
([`contract-acceptance.md`](../openspec/changes/archive/2026-12-26-add-adr-status/contract-acceptance.md)).
В тот же день реализация добавлена в единый `groundwork`: подкоманда
`adr.status`, пакет `internal/checks/adrstatus/`, тесты и fixtures, проектный
конфиг `.groundwork/adr-status.json`, публичное описание
[`docs/docs-adr-status.md`](../docs/docs-adr-status.md) и шаг
`Check adr status` в существующем CI job `build, vet, test`. Implementation
review PR #48 выявил blocker перезаписи `--output` нормализованной цели
реестра при `registry_invalid`; blocker закрыт коммитом `48e722b` с
regression-тестами, повторный review — `APPROVE-WITH-NITS`. Реализация
проверена в CI (PR #48, runs `51927309094` на `48e722b` и `51927731559` на
`7cf6f6b`, все 14 jobs зелёные, включая `bootstrap macos`; watcher —
`state: success`, exit `0`), финальная приёмка поставки получена 2026-12-26.
Delta сведена в [`openspec/specs/adr-status/spec.md`](specs/adr-status/spec.md),
bundle перенесён в
`openspec/changes/archive/2026-12-26-add-adr-status/`; новый бинарник, слой,
релизный пакет и набор CI jobs не вводились.

Исправления senior+ ревью и review-bundles `fix-senior-review-findings` и
`fix-ciwatch-response-and-report-persistence` интегрированы через PR #50
(`integrate/review-fixes`) после финальной приёмки
поставки 2026-12-27. Implementation review — `APPROVE-WITH-NITS`, блокеров нет;
CI verification — runs `52095460358` (head `6905510`) и `52101749671` (head
`a361ddf`), все 14 jobs `success`, watcher — `state: success`, exit `0`. Delta
сведена в [`openspec/specs/agents-static/spec.md`](specs/agents-static/spec.md),
[`ci-watcher/spec.md`](specs/ci-watcher/spec.md),
[`docs-links/spec.md`](specs/docs-links/spec.md),
[`harness-bootstrap/spec.md`](specs/harness-bootstrap/spec.md) и
[`harness-release/spec.md`](specs/harness-release/spec.md); bundles перенесены в
`openspec/changes/archive/2026-12-27-fix-senior-review-findings/` и
`openspec/changes/archive/2026-12-27-fix-ciwatch-response-and-report-persistence/`.

## Разделение слоёв

`groundwork` объединяет два раздельных слоя:

- harness — workflow/process: правила, skills, human gates, reviewer и
  policies; первичная установка/настройка выполняется агентом по
  `BOOTSTRAP.md`, без Go-установщика и lifecycle;
- machine-checkable — checks, profiles и evidence.

`groundwork` остаётся единым checks CLI (`docs.links`, `agents.static`,
`docs.consistency`, `docs.freshness`, `adr.status`, `docs.asbuilt` и
внутренний/опциональный `self-check`); отдельные harness-бинарники
(`groundwork-ci-watch`) и bootstrap-материалы не смешиваются с core. Harness
может вызывать checks как отдельный процесс, но checks core не зависит от
harness.

## Структура OpenSpec

```text
openspec/
  project.md
  specs/
    <capability>/
      spec.md                     # актуальный канонический контракт
  changes/
    <change-slug>/
      proposal.md                 # почему, scope, non-goals, verification
      design.md                   # поведение и границы, без выбора стека
      tasks.md                    # упорядоченные задачи
      specs/
        <capability>/
          spec.md                 # delta предлагаемого контракта
    archive/
      YYYY-MM-DD-<change-slug>/   # закрытый принятый bundle целиком
```

Верхнеуровневый SSOT проекта находится в `PROJECT.md`, архитектурный SSOT —
в `docs/architecture.md`, а история архитектурных решений — в
`docs/decisions/`. Эти документы находятся рядом с OpenSpec, но отвечают на
другой вопрос: архитектура описывает состав и границы системы, а canonical
spec — принятое поведение capability.

Для изменения требований используются английские kebab-case идентификаторы
папок и capability; проза ведётся на русском. Имена файлов, идентификаторы
требований, поля JSON и пути остаются на английском. Идентификатор требования
в заголовке `Requirement:` — обязательный английский kebab-case machine
identifier; описательные заголовки сценариев и вся проза могут быть на русском.

## Правила подготовки изменения

### Архитектура до OpenSpec

Работа начинается с reconnaissance: нужно понять проблему, потребителей,
существующие компоненты и ограничения. После этого, но до создания OpenSpec
bundle, MUST быть зафиксировано архитектурное решение, если изменение вводит
новый компонент, слой, dependency boundary или вариант независимого использования.

Верхнеуровневый SSOT находится в `PROJECT.md`, архитектурный SSOT — в
`docs/architecture.md`, история решений — в `docs/decisions/`. OpenSpec bundle
описывает следующий поведенческий контракт и не должен молча менять
архитектурную границу. Если во время документационного ревью архитектура
меняется, сначала обновляются SSOT/ADR, затем proposal/design/spec delta.

Порядок работы:

```text
reconnaissance → architecture SSOT/ADR → OpenSpec bundle → contract acceptance
→ implementation → delivery acceptance → canonical spec/archive
```

- Изменение начинается с документационного bundle в
  `openspec/changes/<change-slug>/`; код не предшествует контракту.
- `proposal.md` фиксирует мотивацию, scope, non-goals и проверку гипотезы.
- `design.md` описывает поведение, ответственность и границы. Он не выбирает
  язык, framework, механизм упаковки или иные технологические решения, если
  пользователь отдельно их не утвердил.
- `specs/<capability>/spec.md` задаёт нормативные требования в форме EARS и
  сценариев `WHEN` / `THEN`; требования должны допускать последующую проверку.
- Для `docs.links` core contract остаётся profile-defined: family IDs, syntax,
  registries/catalogs и resolution rules задаются профилем. Примеры имён и
  patterns не образуют закрытый enum и не являются встроенными parsers.
- Профиль — отдельный machine-readable input по логической схеме
  `docs/profile-schema.md`. `draft` profile не используется для scan/clean claim;
  approval record вносит человек. LLM authoring guide — optional внешняя практика,
  не runtime-вызов core.
- Отдельный machine-readable profile file является входом `docs.links`; его
  логический контракт описан в `docs/profile-schema.md`. Профиль со статусом
  `draft` не сканируется и не может дать clean. LLM authoring из
  `docs/llm-profile-authoring.md` — optional authoring workflow; core никогда не
  вызывает LLM. Human approval требуется до использования профиля для scan или
  clean/portability claim.
- `tasks.md` содержит упорядоченные, проверяемые checkbox-задачи. Незавершённые
  пункты остаются `- [ ]`; галочка означает проверенное выполнение, а не намерение.
- `contract-acceptance.md` может фиксировать отдельное решение пользователя о
  принятии документационного контракта; это не является финальной приёмкой
  реализации и не заменяет решение о технологическом стеке.
- Наблюдаемое поведение источника и предлагаемое поведение groundwork описываются
  отдельно. Фактические утверждения подкрепляются точными путями и строками;
  идея, тестовый код и результат реально выполненного прогона не смешиваются.

## Формат delta и ручной convention

`openspec/changes/<change-slug>/specs/<capability>/spec.md` — **delta** к
канонической спецификации, а не её полная копия. Для ручного ведения bundle
используются OpenSpec-заголовки:

```markdown
## ADDED Requirements

### Requirement: english-kebab-case-id

#### Scenario: Описательное имя сценария

**WHEN** ...

**THEN** ...

## MODIFIED Requirements
### Requirement: existing-english-id
...

## REMOVED Requirements
### Requirement: removed-english-id
...
```

`ADDED` содержит полный текст новых требований, `MODIFIED` — полный обновлённый
текст существующего требования с тем же identifier, `REMOVED` — identifier и
причину удаления. Пустые секции не добавляются. При первом создании capability
все её требования находятся под `ADDED Requirements`. Бандлы собираются и
обновляются вручную; это соглашение не предполагает OpenSpec CLI или выбранный
технологический стек.

### Эволюция стабильного JSON-контракта

Список `kind` в требовании `stable-json-result` закрыт. Новый kind — изменение
поведенческого контракта: он требует `MODIFIED`-редакции требования, проверки
совместимости потребителей и отдельного human acceptance. Добавление kind не
считается внутренней деталью реализации и не может происходить только в коде.
Политика и rationale фиксируются в `docs/error-kinds.md`; нормативный список
остаётся в канонической спецификации capability.

## Канонические спецификации и архивирование

`openspec/specs/<capability>/spec.md` — единственное актуальное каноническое
описание принятого контракта. Спека внутри активного change bundle является
предлагаемой delta и до её принятия не заменяет каноническую спецификацию.

У изменения есть два разных решения о принятии:

1. **Принятие контракта** происходит после документационного ревью и до
   реализации. Оно подтверждает требуемое поведение, но не означает, что
   реализация существует или что поставка принята. Реализация дополнительно
   требует отдельного явного решения пользователя о технологическом стеке.
2. **Приёмка поставки** происходит после реализации и её проверки по принятому
   контракту и критериям `tasks.md`. Только явная финальная приёмка закрывает
   change; одобренный proposal сам по себе не архивируется как выполненный.

После финальной приёмки поставки:

1. delta сводится с текущей версией в `openspec/specs/<capability>/spec.md`;
2. полный закрытый bundle, включая proposal, design, tasks и спецификацию,
   переносится в `openspec/changes/archive/YYYY-MM-DD-<change-slug>/`;
3. архив сохраняет историю решения и не подменяет актуальную каноническую спеку.

Не реализованные, отклонённые или отложенные изменения нельзя архивировать так,
чтобы их статус выглядел как выполненный. Причина и дальнейшее условие должны
оставаться явными.

Для `docs.links` синтетическая фикстура — критерий приёмки первого среза.
Проверка на двух внешних репозиториях нужна для заявления о переносимости, но не
является обязательным условием архивации принятой поставки v0.1, если только
пользователь отдельно не включит portability claim в критерии этой поставки.

## Независимость

Никакие внешние пути, filenames, доменные сущности или runtime-соглашения не
являются core defaults. Актуальная граница для `docs.links` описана в
`docs/docs-links.md` и активной спецификации.

Компиляция и проверки выполняются в CI на текущем состоянии репозитория; локальный
toolchain не требуется. Незавершённые задачи остаются явно незавершёнными до
подтверждённой проверки.
