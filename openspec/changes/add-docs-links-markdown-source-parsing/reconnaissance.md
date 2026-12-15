# Reconnaissance: Markdown-aware source parsing

Снимок кода: `2f50ba7` (main после релиза v0.2.0). Документ отделяет
наблюдаемые факты от предлагаемого поведения и фиксирует, как bundle отвечает
на риски, найденные при аудите текущего pipeline.

## Наблюдаемые факты

1. Детектор — построчный regex-скан всего `Source.Content`; разбиение по `\n`
   с удалением завершающего `\r` — `internal/checks/docslinks/syntax.go:358-381`.
2. `reference.raw` — полный матч строки, `source.line` — `index+1`;
   других полей локации нет (`internal/contract/result.go:99-103`).
3. Резолвер повторно матчит `raw` и требует полного совпадения
   (`internal/checks/docslinks/syntax.go:392-401`,
   `internal/checks/docslinks/catalog.go:98-102`). Если `raw` перестанет быть
   полным матчем, source получит `invalid_registry`, а его findings пропадут.
4. Матч не пересекает границы строк — нормативное требование
   (`openspec/specs/docs-links/spec.md:164-171`).
5. `boundary` и `case_folding` работают по соседним байтам той же строки;
   `raw` и capture сохраняют исходный регистр
   (`internal/checks/docslinks/syntax.go:363-377`).
6. Нормализованный `scope_binding` включает root, отсортированные include- и
   exclude-selectors; `scope_binding` профиля сравнивается с approval record
   (`internal/profile/binding.go:67-84`,
   `internal/profile/validate.go:213-217`).
7. `source_scope` сегодня знает только `include_selectors` и
   `exclude_selectors` (`internal/contract/profile.go:86-97`); неизвестные
   members decoder молча игнорирует (`internal/profile/profile.go:65-78`).
8. Загрузчик не материализует отсутствующие поля в authored JSON; пустой и
   отсутствующий slices сравниваются одинаково
   (`internal/profile/validate.go:284-288`).
9. `docs/architecture.md` относит `internal/checks/docslinks/`,
   `internal/profile/`, `internal/links/` и `internal/scope/` к компоненту
   `docs.links`; новых компонентов и dependency boundaries не требуется
   (`docs/architecture.md:60-101`).

## Риски аудита и ответ bundle

| Риск | Ответ в bundle |
|---|---|
| `raw` перестаёт быть полным матчем → `invalid_registry` и потеря findings | Фильтрация отбрасывает кандидата целиком до resolver; для оставшихся `raw` не меняется (design, «Фильтрация»; delta, «Raw, line и порядок находок сохраняются») |
| Тип включается по расширению `.md` и молча меняет одобренный профиль | Тип задаётся только `source_scope.source_types`; core defaults по пути/расширению запрещены (delta, `source-type-boundary`) |
| Подавление fence меняет counters/`clean` без approval | Непустой `source_types` входит в `scope_binding`; без reapproval — `profile_approval_stale` (delta, approval-сценарии) |
| Многострочные label/code spans конфликтуют с построчным контрактом | Inline span только в пределах строки; многострочные конструкции — обычный текст (design, «Inline code span»; options №4) |
| Внешний Markdown parser — новая dependency boundary | Собственный subset-парсер в `internal/checks/docslinks/regions.go`, `go.mod` не меняется (design, «Конвейер и архитектурный контекст») |
| Опечатка в selector молча ничего не делает | Selector, не совпавший с effective scope, — `invalid_configuration` (delta, «Selector типа не выбирает ни одного файла») |
| `source_types` уже записан в существующем профиле как неизвестное поле | После внедрения поле становится известным и даёт stale approval — fail-closed (design, «Совместимость профиля и approval») |
| `approval.scope_binding` теряет новое поле при нормализации | Явная задача на round-trip через `normalizeApprovalScope` (tasks, п. 2) |
| Неизвестный member внутри записи игнорируется decoder'ом | Строгая проверка shape записи `{selector, type}` до scan (delta, «Некорректное объявление типа источника») |

## Принятые решения (предложены к contract acceptance)

1. Объявление — `source_scope.source_types`, а не top-level или per-family
   поле: тип относится к документу и автоматически входит в существующий
   `scope_binding`.
2. Парсер — собственный детерминированный subset без новых зависимостей;
   AST-dependency вынесена в отдельное архитектурное решение.
3. В v1 разбираются fenced code blocks и same-line inline code spans;
   indented code, HTML comments, front matter, link destinations и
   многострочные spans остаются обычным текстом.
4. Пересечение с пропущенным регионом отбрасывает кандидата целиком.
5. Несовпавший selector — `invalid_configuration` с полем `selector`;
   отдельный kind не вводится.

## Что остаётся решением человека

- принять перечисленные default'ы как контракт до реализации;
- либо изменить один из них в `options.md` до contract acceptance;
- отдельно решить, нужен ли после реализации новый portability evidence для
  Markdown-профиля (в текущий slice не входит).
