# groundwork: единый SSOT проекта

**Статус:** действующий SSOT проекта (принят 2026-12-23, ADR-0004).
**Дата:** 2026-12-30.
**Область:** назначение проекта, границы, инварианты, статусы, текущее
состояние и иерархия источников истины.

Этот файл — **верхнеуровневый SSOT проекта**. Он определяет, что такое
`groundwork`, какие правила действуют для всего проекта и какой документ
является главным для каждого вопроса. Доменные детали остаются в
делегированных SSOT и не дублируются здесь:

- архитектура — [`docs/architecture.md`](docs/architecture.md);
- принятое поведение capabilities — [`openspec/specs/`](openspec/specs/);
- история архитектурных решений — [`docs/decisions/`](docs/decisions/);
- правила ведения OpenSpec — [`openspec/project.md`](openspec/project.md).

Решение о введении этого документа и иерархии источников —
[ADR-0004](docs/decisions/0004-project-ssot.md).

## Назначение

`groundwork` — независимый MIT-проект, который собирает переносимые практики
работы с LLM в инженерной разработке в двух раздельных слоях:

1. **Workflow harness** — правила, skills, human gates, review gate, SDD,
   presets и настраиваемый CI watcher. Агент устанавливает выбранные части по
   [`BOOTSTRAP.md`](BOOTSTRAP.md).
2. **Machine-checkable layer** — checks, profiles, конфиги и evidence. Проверки
   запускаются автономно из CLI или CI и не зависят от harness.

Цель machine-checkable слоя — не генерировать документацию и не оценивать
семантику текста, а детерминированно обнаруживать выбранные виды тихого
рассогласования между документацией, архитектурными решениями, правилами
агента, измерительными артефактами и кодом. Ядро остаётся domain-agnostic:
правила конкретного репозитория задаются его профилем или конфигом, а не
встроены в исходники.

Целевое состояние — переносимый anti-drift toolkit из независимых вертикальных
срезов. Проект не стремится стать универсальной платформой, фреймворком или
заменой штатным инструментам проекта.

## Состав проекта и установка на новой машине

| Блок | Что входит | Как распространяется | Предлагается при bootstrap |
|---|---|---|---|
| Machine-checkable checks | `groundwork`: `docs.links`, `agents.static`, `docs.consistency`, `docs.freshness`, `adr.status`, `docs.asbuilt`, `self-check`, `version`, `help` | portable binary из релизного архива, `PATH` или GitHub Releases | нет: это не часть harness, а отдельный checks CLI; бинарник `groundwork` нужен, если выбран `docs-links` |
| CI watcher runtime | `groundwork-ci-watch` | portable binary из релизного архива, `PATH` или GitHub Releases | нет: отдельный harness-бинарник; нужен, если выбран `ci-watcher` |
| Workflow harness | `BOOTSTRAP.md`, `harness/manifest.json`, каталог частей `harness/` | агент устанавливает выбранные файлы по `BOOTSTRAP.md` | да: части из таблицы ниже |
| Контракты и управление | `PROJECT.md`, OpenSpec specs/changes, ADR, документация и процесс | документы репозитория | нет: это не runtime-установка |
| CI и поставка | `.github/workflows/verify.yml`, 14 jobs, release-скрипты, 6 архивов и `SHA256SUMS` | GitHub Actions и GitHub Releases | нет: это доставка проекта, а не часть установки на машину |

### Части harness, предлагаемые агентом при установке

Агент по `BOOTSTRAP.md` читает `harness/manifest.json` и одним сообщением
показывает человеку **все** перечисленные ниже части: название, зачем нужна,
выбрана ли по умолчанию, зависимости, конфликты и внешние требования. Затем
он спрашивает подтверждение рекомендованного набора или его корректировку;
пошагового опроса по каждому файлу нет. Опциональные части нельзя выбирать
молча.

| Часть (`id` в manifest) | Что это | Выбор по умолчанию | Зависимости, конфликты и внешние требования |
|---|---|---|---|
| `core-rules` | Обязательный минимум обобщённых переносимых правил агента | обязательна; не отключается | нет зависимостей и конфликтов |
| `adapters/opencode` | Адаптер OpenCode: `/ci-watch`, `/review-change`, субагент `gate-reviewer` | рекомендован, если хост — OpenCode | требует `core-rules`; конфликтует с `adapters/neutral` |
| `adapters/neutral` | Нейтральный baseline для агента, не являющегося OpenCode | рекомендован, если хост — не OpenCode | требует `core-rules`; конфликтует с `adapters/opencode`; часть возможностей OpenCode недоступна |
| `docs-links` | Skill настройки `docs.links` и шаблон чернового профиля | опционален, по умолчанию не выбран | требует `core-rules` и доступный бинарник `groundwork`; профиль не одобряет |
| `ci-watcher` | Skill/команда watcher, шаблон конфига и POSIX `sh` hook | опционален, по умолчанию не выбран | требует бинарник `groundwork-ci-watch`, GitHub Actions, сеть/GitHub и credentials; поддерживается только `github-actions` |
| `review-gate` | Опциональное явное консультативное ревью OpenSpec change bundle | опционален, по умолчанию не выбран | требует `adapters/opencode` |
| `sdd` | Опциональный skill spec-driven development с настраиваемым layout | опционален, по умолчанию не выбран | требует `core-rules`; параметр `layout` |
| `presets` | Опциональные примеры и presets правил вне обязательного минимума | опционален, по умолчанию не выбран | нет зависимостей и конфликтов |

Ровно один адаптер (`adapters/opencode` или `adapters/neutral`) должен быть
выбран всегда. Рекомендованный набор по умолчанию — `core-rules` плюс один
адаптер под обнаруженного агента; остальные части остаются неустановленными,
если человек явно не выбрал их. Отдельного Go-установщика, CLI-движка
установки и lifecycle-команд нет.

## Инварианты

- **Domain-agnostic ядро.** Пути, маркеры, семейства ссылок, реестры и правила
  проекта задаются профилем или конфигом, а не встроены в исходники.
- **Детерминизм и read-only.** Проверки не вызывают LLM, не ходят в сеть и не
  исправляют файлы скрытно; допустимый вывод — результат проверки или явно
  указанный `--output`.
- **Human gates.** Архитектурные решения, профили, принятие контракта, merge и
  приёмка поставки подтверждаются человеком; проверка не выдаёт себя за
  approval.
- **Evidence вместо заявлений.** Утверждение о готовности подкрепляется
  фактическим запуском, CI run, артефактом или точной ссылкой. Если решение
  зависит от CI, требуется терминальное состояние детерминированного watcher.
- **Честные границы.** Проверка заявляет только то, что действительно проверила;
  `clean` не означает семантическую правильность текста. Пропущенные проверки и
  неизвестные факты указываются явно.
- **Единый checks CLI.** Машинные проверки входят в единый бинарник
  `groundwork` с подкомандами; отдельные checks-бинарники не вводятся.
  Единственный отдельный harness-бинарник — `groundwork-ci-watch`.
- **Независимость слоёв.** Checks core не зависит от harness, bootstrap,
  watcher или адаптеров. Harness может вызывать checks CLI как отдельный
  процесс, но обратная зависимость запрещена.
- **Переносимость.** Пользовательский runtime — portable binaries без
  обязательных Go, Python, Docker, Node или PowerShell; hooks используют
  POSIX `sh`.
- **Без lifecycle-менеджера.** Нет Go-установщика, `doctor`, `update`,
  `uninstall` и скрытого манифеста установленного состояния; установленные
  файлы принадлежат пользователю.
- **Безопасность и переносимость материалов.** Токены и секреты не попадают в
  отчёты, логи, артефакты и коммиты; машинные абсолютные пути и локальные
  заметки не добавляются в общие документы.
- **Spec-first.** Изменение проходит границы:
  `reconnaissance → architecture SSOT/ADR → OpenSpec bundle → contract acceptance → implementation → CI evidence → delivery acceptance → canonical spec/archive`.
  Код не предшествует принятому контракту; архив не оформляется до финальной
  приёмки поставки.

## Статусы

Словарь статусов частей проекта:

| Статус | Значение |
|---|---|
| `implemented` | Реализовано и проверено; runtime-части входят в поставку, процессные части действуют в репозитории. |
| `proposed` | Подготовлены ADR и/или OpenSpec bundle; ожидается решение человека, код не менялся. |
| `accepted` | Контракт принят человеком; реализация может быть добавлена, но финальная приёмка поставки ещё не получена. |
| `planned` | Названо в плане, но отдельного принятого ADR/bundle и реализации нет. |
| `candidate` | Возможное расширение; решение не принято и обязательств нет. |
| `non-goal` | Сознательно не входит в проект. |

Статус части меняется только по фактическому evidence: `proposed` требует
ADR/bundle, `accepted` — зафиксированного contract acceptance, `implemented` —
реализации, CI evidence и delivery acceptance.

## Текущее состояние

Актуально на 2026-12-30.

- Релиз `v0.5.0` опубликован 2026-12-30: версия `0.5.0` включает checks CLI
  `groundwork` с `docs.links`, `agents.static`, `docs.consistency`,
  `docs.freshness`, `adr.status`, `docs.asbuilt` и `self-check`, переносимый
  harness с каталогом частей и bootstrap-матрицей, отдельный
  `groundwork-ci-watch`, шесть целей сборки, release-архивы и `SHA256SUMS`.
  Tag `v0.5.0` указывает на `aae144e`; GitHub Release
  https://github.com/VladislavChernov/groundwork/releases/tag/v0.5.0 содержит
  6 архивов и `SHA256SUMS`; сборка — push run `52732138519` (`4280458`), все
  14 jobs зелёные; release bundle перенесён в
  `openspec/changes/archive/2026-12-30-add-release-v0.5.0/`. Ранее опубликован
  `v0.4.0`.
- `docs.links` — `implemented`: profile-defined структурные ссылки, approval
  bindings, стабильный JSON и exit codes. Контракт —
  [`openspec/specs/docs-links/spec.md`](openspec/specs/docs-links/spec.md).
- `agents.static` — `implemented`: статическая проверка управляемого блока
  правил агента и объявленных references по явному проектному конфигу.
  ADR-0003 и контракт приняты 2026-12-22, реализация проверена в CI (PR #45,
  все 14 jobs зелёные) и принята в поставке 2026-12-22. Контракт —
  [`openspec/specs/agents-static/spec.md`](openspec/specs/agents-static/spec.md).
- Harness, `ci-watcher`, `docs-links` setup skill и review gate реализованы и
  описаны каноническими specs в [`openspec/specs/`](openspec/specs/).
- `docs.consistency` — `implemented`: read-only проверка реестра снятых
  символов/лексики в одном месте, возврата снятого символа, meta-guard
  «правило ещё ловит» через probes и явных исключений с обнаружением
  неиспользованных по явному проектному конфигу. ADR-0005 и контракт приняты
  2026-12-23
  ([`contract-acceptance.md`](openspec/changes/archive/2026-12-23-add-docs-consistency/contract-acceptance.md)),
  реализация проверена в CI (PR #47, run `51341749429`, все 14 jobs зелёные)
  и принята в поставке 2026-12-23. Контракт —
  [`openspec/specs/docs-consistency/spec.md`](openspec/specs/docs-consistency/spec.md);
  bundle перенесён в
  [`openspec/changes/archive/2026-12-23-add-docs-consistency/`](openspec/changes/archive/2026-12-23-add-docs-consistency/proposal.md).
- `docs.freshness` — `implemented`: read-only проверка версий/дат/счётчиков в
  шапках документов против объявленных детерминированных источников,
  существования локальных целей навигационных таблиц и закрытых
  findings/errors по явному проектному конфигу. ADR-0006
  ([`docs/decisions/0006-docs-freshness-check.md`](docs/decisions/0006-docs-freshness-check.md),
  статус: принято); контракт принят 2026-12-24
  ([`contract-acceptance.md`](openspec/changes/archive/2026-12-25-add-docs-freshness/contract-acceptance.md)).
  Реализация добавлена 2026-12-24 в единый `groundwork`: подкоманда
  `docs.freshness`, проектный конфиг `.groundwork/docs-freshness.json`, тесты
  и fixtures, публичное описание
  [`docs/docs-freshness.md`](docs/docs-freshness.md) и шаг
  `Check docs freshness` в существующем CI job `build, vet, test`.
  CI verification пройдена (run `51770214927`, head `82e82a4`, все 14 jobs
  зелёные, включая `bootstrap macos`), поставка принята 2026-12-25. Контракт —
  [`openspec/specs/docs-freshness/spec.md`](openspec/specs/docs-freshness/spec.md);
  bundle перенесён в
  [`openspec/changes/archive/2026-12-25-add-docs-freshness/`](openspec/changes/archive/2026-12-25-add-docs-freshness/proposal.md).
- `adr status` — `implemented`: ADR-0007
  ([`docs/decisions/0007-adr-status-check.md`](docs/decisions/0007-adr-status-check.md),
  статус: принято) и контракт приняты 2026-12-25
  ([`contract-acceptance.md`](openspec/changes/archive/2026-12-26-add-adr-status/contract-acceptance.md)).
  Граница — read-only проверка жизненного цикла ADR (статусы и словарь, цепочки
  замен, реестры решений и статусные утверждения) по явному проектному
  конфигу. Реализация добавлена 2026-12-25 в единый `groundwork`: подкоманда
  `adr.status`, пакет `internal/checks/adrstatus/`, тесты и fixtures, проектный
  конфиг `.groundwork/adr-status.json`, публичное описание
  [`docs/docs-adr-status.md`](docs/docs-adr-status.md) и шаг `Check adr status`
  в существующем CI job `build, vet, test`. Implementation review PR #48
  выявил blocker перезаписи `--output` нормализованной цели реестра при
  `registry_invalid`; blocker закрыт коммитом `48e722b` с regression-тестами,
  повторный review — `APPROVE-WITH-NITS`. CI verification пройдена (PR #48,
  runs `51927309094` на `48e722b` и `51927731559` на `7cf6f6b`, все 14 jobs
  `success`, включая `bootstrap macos`; watcher — `state: success`, exit `0`),
  финальная приёмка поставки получена 2026-12-26. Контракт —
  [`openspec/specs/adr-status/spec.md`](openspec/specs/adr-status/spec.md);
  bundle перенесён в
  [`openspec/changes/archive/2026-12-26-add-adr-status/`](openspec/changes/archive/2026-12-26-add-adr-status/proposal.md).
  Новый бинарник, слой, релизный пакет и набор CI jobs не вводятся.
- Исправления senior+ ревью и review-задач интегрированы через PR #50
  (`fix-senior-review-findings` и
  `fix-ciwatch-response-and-report-persistence`): транзакционная публикация
  релиза, symlink-границы `agents.static`, fenced code blocks в реестрах
  `adr.status`, линейные byte offsets `docs.links`, пагинация run discovery и
  выборочные step logs в watcher, безопасный отказ bootstrap при
  неподдерживаемом `merge`. Implementation review — `APPROVE-WITH-NITS`,
  блокеров нет; CI verification — PR #50, runs `52095460358` и `52101749671`,
  все 14 jobs `success`, watcher — `state: success`, exit `0`; финальная приёмка
  поставки получена 2026-12-27. Delta сведена в
  [`openspec/specs/agents-static/spec.md`](openspec/specs/agents-static/spec.md),
  [`openspec/specs/ci-watcher/spec.md`](openspec/specs/ci-watcher/spec.md),
  [`openspec/specs/docs-links/spec.md`](openspec/specs/docs-links/spec.md),
  [`openspec/specs/harness-bootstrap/spec.md`](openspec/specs/harness-bootstrap/spec.md)
  и
  [`openspec/specs/harness-release/spec.md`](openspec/specs/harness-release/spec.md),
  bundles перенесены в
  [`openspec/changes/archive/2026-12-27-fix-senior-review-findings/`](openspec/changes/archive/2026-12-27-fix-senior-review-findings/proposal.md)
  и
  [`openspec/changes/archive/2026-12-27-fix-ciwatch-response-and-report-persistence/`](openspec/changes/archive/2026-12-27-fix-ciwatch-response-and-report-persistence/proposal.md).
- `docs.asbuilt` — `implemented`: ADR-0008
  ([`docs/decisions/0008-docs-asbuilt-check.md`](docs/decisions/0008-docs-asbuilt-check.md),
  статус: принято) и контракт OpenSpec bundle `add-docs-asbuilt` приняты
  2026-12-27
  ([`contract-acceptance.md`](openspec/changes/archive/2026-12-29-add-docs-asbuilt/contract-acceptance.md)).
  Граница — read-only проверка as-built ссылок на диапазоны строк по явному
  проектному конфигу; смысл ссылок не проверяется. Реализация добавлена
  2026-12-29 в единый `groundwork`: подкоманда `docs.asbuilt`, пакет
  `internal/checks/docsasbuilt/`, тесты и fixtures, проектный конфиг
  `.groundwork/docs-asbuilt.json`, публичное описание
  [`docs/docs-asbuilt.md`](docs/docs-asbuilt.md) и шаг `Check docs asbuilt` в
  существующем CI job `build, vet, test`. Implementation review выявил только
  bookkeeping-замечания по evidence в задачах 5/6 (исправлены в `bde4ff1`),
  повторный review — `APPROVE-WITH-NITS`, блокеров нет. CI verification
  пройдена (PR #51, push run `52516197047` и PR run `52516207305`, head
  `bde4ff1`, attempt 2 после отмены `bootstrap macos`; все 14 jobs `success`;
  watcher — `state: success`, exit `0`), финальная приёмка поставки получена
  2026-12-29. Контракт —
  [`openspec/specs/docs-asbuilt/spec.md`](openspec/specs/docs-asbuilt/spec.md);
  bundle перенесён в
  [`openspec/changes/archive/2026-12-29-add-docs-asbuilt/`](openspec/changes/archive/2026-12-29-add-docs-asbuilt/proposal.md).
  Новый бинарник, слой, релизный пакет и набор CI jobs не вводятся.
- Остальные исходные проверки — `planned`: `gate`, `instrument check`. Порядок
  и детали — в [`docs/goals.md`](docs/goals.md).
- `candidate`: aggregate `groundwork check`, публичный Go-библиотечный API,
  дополнительные адаптеры агентов и CI-провайдеры.

## Иерархия источников истины

| Вопрос | SSOT | Что не является SSOT |
|---|---|---|
| Назначение, границы проекта, инварианты, статусы, текущее состояние и правила приоритета | этот файл, `PROJECT.md` | README, `concept.md`, `goals.md`, старые заметки |
| Состав и границы компонентов, dependency boundaries | [`docs/architecture.md`](docs/architecture.md) в пределах `PROJECT.md` | README, примеры, старые bundle |
| Принятое поведение capability | [`openspec/specs/<capability>/spec.md`](openspec/specs/) | active delta, proposal, README |
| Причина и история архитектурных решений | [`docs/decisions/`](docs/decisions/) | commit message без ADR |
| Правила ведения OpenSpec, формат bundle и acceptance | [`openspec/project.md`](openspec/project.md) | архивные bundle |
| Предлагаемое изменение до принятия | [`openspec/changes/<slug>/`](openspec/changes/) | код до contract acceptance |
| Продуктовая карта и порядок работ | [`docs/concept.md`](docs/concept.md), [`docs/goals.md`](docs/goals.md) — описательные документы | принятый контракт или обещание реализации |
| Публичное описание и инструкции | [`README.md`](README.md), [`docs/`](docs/) и [`AGENTS.md`](AGENTS.md) | нормативный контракт |
| Проектные значения проверок | проектные конфиги и профили в `.groundwork/` | значения по умолчанию ядра |
| Фактическое реализованное поведение | код и CI evidence | design/proposal без evidence |

Правила разрешения расхождений:

1. По вопросам верхнего уровня (`PROJECT.md`) приоритет у этого файла.
2. По делегированному вопросу приоритет у соответствующего доменного SSOT.
3. ADR объясняет историю решения, но не заменяет актуальный SSOT; принятое
   решение, меняющее границу, обновляет SSOT и при необходимости получает
   новый ADR.
4. Если код или CI расходятся с принятым контрактом, это drift, а не новый
   источник истины.
5. Производные документы, README, примеры и комментарии приводятся в
   соответствие SSOT; они не создают параллельную истину.

## Правила изменения

- Изменение верхнеуровневых границ, инвариантов, статусов или текущего
  состояния обновляет `PROJECT.md` в том же изменении.
- Изменение архитектуры сначала фиксируется в `docs/architecture.md` и ADR, если
  оно вводит компонент, слой, dependency boundary или способ независимого
  использования; затем создаётся OpenSpec bundle.
- Изменение поведения capability проходит через OpenSpec bundle с contract
  acceptance до реализации и delivery acceptance до архивации.
- `docs/concept.md`, `docs/goals.md` и roadmap описывают намерения и порядок
  работ, но не являются принятым контрактом и не запускают реализацию.
- `PROJECT.md` не заменяет и не удаляет доменные документы: подробности и
  evidence остаются в делегированных SSOT и ссылках.

## Сознательные не-цели

- семантическая проверка прозы, оценка качества текста и вызовы LLM в runtime;
- проверка внешних URL;
- замена `pytest`, `ruff`, `mypy`, сборщиков или иных штатных инструментов;
- встроенные в ядро предметные семейства, реестры, промпты, доменные контракты
  и машинные пути;
- автоматическое одобрение профилей, автоматическое ревью или merge, скрытое
  автоисправление документов и кода;
- сетевые запросы в runtime проверок;
- универсальная платформа, плагинная экосистема или lifecycle-менеджер
  установки без подтверждённой потребности.
