# Design: Markdown-aware source parsing для `docs.links`

## Граница решения

Изменяется объявление области источников и поведение detection для явно
объявленных источников:

- `contract.SourceScope` и `contract.ScopeBinding` получают optional
  `source_types`;
- `internal/profile` валидирует и нормализует `source_types`;
- `internal/checks/docslinks` получает subset-разбор Markdown-регионов и
  фильтрацию matches;
- `internal/links.Source` получает нейтральное поле skipped byte ranges.

Не изменяются: CLI и его flags, форма и схема JSON-результата, exit codes,
`template-v1` grammar, `boundary`/`case_folding`, `records`-каталоги и
`exact`-resolution, family modes, top-level поля профиля и его
`schema_version`, набор error kinds, harness и self-check как runtime-компоненты
(repository-owned manifest self-check получает новый fixture case). Канонический
контракт capability остаётся в `openspec/specs/docs-links/spec.md`; этот
документ описывает предлагаемое поведение и не заменяет его до принятия.

## Поведение

### Subset-разбор Markdown

Для источника типа `markdown` выполняется детерминированный разбор, дающий
упорядоченные непересекающиеся byte ranges (`[start, end)` по отношению к
`Source.Content`), которые detection обязан пропускать. При разборе
завершающий `\r` строки игнорируется так же, как в текущем matching; ranges
считаются по исходным байтам Content.

**Fenced code block**

- opener: строка, у которой после 0–3 ведущих пробелов идёт run минимум из
  трёх одинаковых символов — либо `` ` ``, либо `~`;
- блок продолжается до закрывающей строки: после 0–3 ведущих пробелов идёт run
  того же символа длиной не короче opener, а после run остаются только
  пробелы и табы;
- закрывающая строка входит в пропускаемый регион вместе с opener;
- если закрывающая строка не найдена, регион продолжается до конца файла;
- пропускается весь регион, включая переводы строк, поэтому номера строк
  соседних candidates не меняются.

**Inline code span** (обрабатываются только строки вне fence-регионов)

- maximal run из `N ≥ 1` backticks ищет на той же строке следующий run ровно
  такой же длины; если найден, весь интервал от opener до closer включительно
  пропускается, поиск продолжается после closer;
- run разной длины span не закрывает;
- если пары на строке нет, opener считается обычным текстом и поиск
  продолжается после него.

**Фильтрация**

- regex-поиск остаётся построчным и не меняется: detector находит те же
  matches, что и для `plain`-источника; разбор регионов только исключает часть
  matches из числа candidates;
- match любых семейств, пересекающий пропущенный range хотя одним байтом,
  не становится candidate: он не попадает в findings, counters и ни в один
  family mode;
- фильтр применяется к потоку matches внутри detection-стадии после
  regex/boundary и до создания candidate, поэтому отброшенный кандидат не
  создаёт `unscanned_reference` для disabled и detection-only семейств —
  зеркало требования `token-boundary-mode-independent-detection`;
- оставшиеся candidates сохраняют `reference.raw`, `source.line`,
  boundary/case-folding результат и порядок; перенумерация строк не
  выполняется;
- разбор никогда не ошибается: структура вне subset обрабатывается как
  обычный текст, новых error kinds для «непонятного Markdown» не появляется.

### Что не входит в subset

Indented code blocks, HTML comments, YAML front matter, многострочные code
spans, link destinations и reference definitions v1 не разбираются и
обрабатываются как обычный текст. Эти ограничения — свойства принятого
subset, а не ошибки разбора; перечень зафиксирован в `options.md` как
отложенные решения.

## Граница типов источников

- Тип источника — свойство документа, объявленное профилем. Core MUST NOT
  выводить тип из расширения, имени файла или содержимого: `openspec/project.md`
  запрещает filename/path defaults. Классификация выполняется только по явным
  записям `source_types`, selector которых сопоставляется с путём файла.
- Объявление — `source_scope.source_types`: массив записей
  `{selector, type}`, `type ∈ {plain, markdown}`. Поле optional; пустой
  массив эквивалентен отсутствию.
- Классификация применяется к effective scope после исключений
  (`exclude_selectors`): каждому файлу эффективной области назначается тип
  последней записи, чей `selector` совпал с ним; authored порядок записей
  семантичен (правило last-match-wins согласуется с уже принятым правилом
  «исключения применяются после включений»). Явный `plain` позволяет вернуть
  обычный режим для части файлов после более широкого `markdown`-selector.
- Selector подчиняется общим правилам `source_scope`: root-relative, `/`,
  без `..`, без `\`, без абсолютного префикса; сопоставление как у include
  selectors.
- `plain` — прежний построчный matching байт-в-байт, без разбора.
  `markdown` — тот же matching плюс пропуск описанных регионов; тип никогда
  не «включает» detection в новых местах, он только добавляет пропуски.
- Запись, не совпавшая ни с одним файлом effective scope, — ошибка
  конфигурации до чтения sources (см. «Валидация и ошибки»): опечатка в
  selector не должна молча ничего не делать. Selector, совпавший только с
  исключёнными файлами, также считается несовпавшим: тип назначается effective
  scope, а не исходному дереву.

## Валидация и ошибки

| Условие | Kind | Стадия |
|---|---|---|
| `source_types` не массив; запись не объект; отсутствует `selector`/`type`; присутствует неизвестный member; `selector`/`type` равен `null` или имеет неверный JSON-тип | `invalid_profile` | profile preflight |
| `type` отличается от `plain`/`markdown` | `invalid_profile` | profile preflight |
| Форма selector (абсолютный путь, `..`, `\`, пустой, некорректный glob) | `invalid_configuration` | profile preflight |
| Selector не совпал ни с одним файлом effective scope | `invalid_configuration` с полем `selector` | после scope selection, до чтения sources |

Во всех случаях: exit code `2`, `findings` пусты, `scan_complete: false`,
сканирование исходных документов не начинается. Если effective scope пуста
или уже содержит ошибку области (`empty_scope`, `include_selector_no_match`,
`exclude_selector_no_match`), сообщается эта ошибка области: проверка
`source_types` не подменяет и не дублирует её. Использование уже
существующего `invalid_configuration` для несовпавшего selector согласуется с
существующей таксономией ошибок selectors (абсолютный/`..` selector уже даёт
`invalid_configuration`) и не расширяет закрытый список kinds в
`stable-json-result`; альтернатива с отдельным kind зафиксирована в
`options.md` как принятое решение A с явно отложенным расширением B.

## Совместимость профиля и approval

- Поле добавляется внутрь `source_scope`, поэтому top-level набор полей
  `concrete-profile-format-v1` не меняется: `schema_version` остаётся
  `groundwork-profile-v1`, существующие загрузчики и authoring-документы не
  ломаются.
- Строгая проверка members действует только на записи `source_types`; общее
  поведение decoder'а для неизвестных members в других местах профиля не
  меняется, чтобы slice не превращался в общий schema-hardening.
- Defaults существуют только в runtime-представлении. Загрузчик MUST NOT
  дописывать `source_types` в authored JSON и MUST NOT материализовать его в
  approval record профиля, у которого поля нет.
- `scope_binding` включает `source_types` только когда поле непустое:
  нормализованные selectors (общий `NormalizeSelector`), сохранённый authored
  порядок, дедупликация полных дубликатов (одинаковый selector + type).
  Порядок не сортируется, в отличие от include/exclude selectors, потому что
  порядок определяет результат last-match-wins.
- Непустой `source_types` — scan-affecting scope edit: требует нового
  `metadata.profile_version` и повторного human approval; без этого
  preflight возвращает `profile_approval_stale` (exit `2`, scan не
  начинается, `findings` пусты, clean запрещён).
- Профиль без поля сохраняет прежнюю каноническую форму `scope_binding`, его
  одобрение остаётся валидным без пересчёта.
- `normalizeApprovalScope` при проверке approval record обязан round-trip'ить
  `source_types`: иначе одобренный профиль с полем будет выглядеть stale из-за
  потери записей при нормализации.
- Профиль, в котором `source_types` уже записан сегодня (сейчас это
  неизвестное поле и оно игнорируется), после внедрения становится stale:
  сравнение увидит поле, которого нет в approval record. Это направление
  fail-closed и требует явного reapproval, а не тихого изменения поведения.

## Совместимость старого режима

- При отсутствии или пустом `source_types` skipped ranges пусты, разбор не
  вызывается, и `detect` работает ровно как сегодня: те же matches, те же
  raw/line, те же counters, тот же порядок, те же exit codes.
- Существующие fixture `expected.json`, approval records и `family_binding`
  не изменяются; ни одно существующее требование канонической спеки не
  модифицируется — новые поведения вводятся только ADDED-требованиями.
- `boundary`, `case_folding` и resolution продолжают работать на исходных
  байтах строки: фильтрация отбрасывает кандидатов, но не маскирует байты,
  поэтому boundary-классы соседних байтов (включая `` ` `` в `chars`) не
  меняют смысл у оставшихся matches.
- Режимы `enabled`, `disabled`, `detection_only` обрабатываются после
  фильтрации одинаково; для `plain`-источников фильтр отсутствует.

## Конвейер и архитектурный контекст

Поток: `profile.Preflight` (shape/type/selector формы) → root selection →
`scope.Select` → валидация совпадений `source_types` и классификация файлов →
`compileFamilies` → `readSources` (для `markdown`-файлов вычисляются ranges)
→ `links.Engine.Scan` → `compiledSyntax.detect` (post-filter по ranges) →
сборка результата.

Архитектурный контекст фиксируется ссылкой, а не пересказом:

- `docs/architecture.md` — текущий архитектурный SSOT: slice остаётся внутри
  компонента `docs.links` machine-checkable слоя (`cmd/groundwork/`,
  `internal/checks/docslinks/`, `internal/profile/`, `internal/contract/`,
  `internal/links/`, `internal/scope/`, `internal/output/`). Новый компонент,
  слой, dependency boundary или вариант независимого использования не
  вводятся, поэтому ADR-0001 не требует нового ADR и изменения
  `docs/decisions/`;
- в `internal/links` добавляется только нейтральное поле
  `Source.SkippedRanges []ByteRange` (полуинтервалы по байтам; пусто — без
  фильтрации): пакет не знает про Markdown, а детали разбора остаются в
  `internal/checks/docslinks` (новый файл `regions.go`), без новых пакетов и
  без изменений `go.mod`;
- harness и self-check остаются потребителями pipeline без изменений
  границы: обычный `docs.links` scan self-check не запускает;
- canonical contract поведения — `openspec/specs/docs-links/spec.md`; если
  ревью сочтёт, что изменение затрагивает архитектурную границу (например,
  вынесение парсера в отдельный компонент или выбор AST-dependency), сначала
  обновляются SSOT/ADR, затем delta.

## Приёмочные примеры

- `` `REQ-999` `` внутри fence-блока и внутри inline code span в
  `markdown`-файле не даёт candidate; `REQ-100` в prose того же файла
  резолвится в `resolved` без finding;
- ссылка в файле, не совпавшем ни с одним selector `source_types`
  (`plain`), детектируется даже внутри backticks — прежний режим;
- `APP-7` в prose disabled-семейства даёт `unscanned_reference`, а `APP-8`
  в fence — не даёт ничего;
- match, начинающийся в prose и заканчивающийся в code span, отбрасывается
  целиком (правило пересечения);
- fence без закрывающей строки пропускает остаток файла детерминированно;
- непарный backtick в строке не пропускает остаток строки: текст после него
  продолжает сканироваться;
- `CRLF`-строки: `\r` игнорируется как раньше, ranges считаются по сырым
  байтам Content;
- добавление `source_types` в одобренный профиль без новой версии даёт
  `profile_approval_stale`; обновлённый approval с включённым полем проходит
  preflight и даёт ожидаемый результат.

## Ограничения

- subset не равен CommonMark/GFM и не претендует на полноту: расхождения
  зафиксированы в разделе «Что не входит в subset» и в `options.md`;
- разбор выполняется на байтах Content без Unicode-нормализации; UTF-8
  multi-byte последовательности не могут быть backtick/fence символами, но
  ведущие пробелы opener считаются по байтам;
- UTF-8 BOM перед первой строкой не снимается: fence opener в первой строке
  может не распознаться, и его содержимое будет сканироваться как текст; это
  согласуется с текущим байтовым matching, но должно быть известно автору
  профиля;
- классификация действует на весь файл целиком: per-region или per-family
  переключение типа в v1 отсутствует.
