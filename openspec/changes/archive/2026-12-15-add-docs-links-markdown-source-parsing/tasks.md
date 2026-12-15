# Tasks: Markdown-aware source parsing для `docs.links`

Порядок spec-first: контракт и решения фиксируются до кода. Go-проверки
выполняются только в CI (`.github/workflows/verify.yml`); локальный Go
toolchain в рабочей среде не используется.

- [x] 1. Зафиксировать документационный контракт: `proposal.md`, `design.md`,
  `reconnaissance.md`, `options.md` и delta `specs/docs-links/spec.md`
  (ADDED-требования `source-type-boundary` и
  `markdown-region-detection-filter`); принять или явно отложить решения из
  `options.md`, рекомендуемые default'ы: поле
  `source_scope.source_types`, собственный subset-парсер без зависимостей,
  `invalid_configuration` для несовпавшего selector, last-match-wins,
  inline code span только в пределах строки. Контракт принят 2026-12-15;
  вариант B для kind ошибки отложен. См. `contract-acceptance.md` и
  `docs/error-kinds.md`.
- [x] 2. Расширить profile surface: optional `source_types` в
  `contract.SourceScope` и `contract.ScopeBinding` (`omitempty`), strict
  decode/validation в `internal/profile` (shape, `type`, форма selector,
  различение отсутствующего поля и explicit `null` через raw decode) и
  нормализация в `internal/profile/binding.go` с сохранением authored
  порядка; round-trip `source_types` в `normalizeApprovalScope` и сравнение в
  `equalScopeBinding`; unit tests на валидные/невалидные записи и на
  неизменность `scope_binding` профиля без поля.
- [x] 3. Реализовать subset-разбор в `internal/checks/docslinks/regions.go`:
  fences (opener/closer, незакрытый fence до EOF, CRLF) и inline code spans
  (same-line pairing, непарный run literal); выход — отсортированные
  непересекающиеся byte ranges; unit tests на edge cases из design.md.
- [x] 4. Добавить в `internal/links.Source` нейтральное поле
  `SkippedRanges []ByteRange` (пустое значение = без фильтрации) и
  классификацию источников в `internal/checks/docslinks/run.go` после scope
  selection: last-match-wins, ошибка `invalid_configuration` с полем
  `selector` для несовпавшей записи, вычисление ranges для
  `markdown`-файлов при чтении sources; tests на классификацию, ranges и
  ошибки до чтения sources.
- [x] 5. Применить фильтр в `compiledSyntax.detect`: отбрасывать matches,
  пересекающие skipped ranges, сохраняя boundary/case_folding, `raw`,
  `source.line` и порядок; tests: enabled/disabled/detection-only, частичное
  пересечение, отсутствие ranges (побайтовая идентичность старому пути).
- [x] 6. Добавить manifest fixture `internal/testdata/docslinks/markdown-source-types/`:
  approved profile с `source_types`, prose-resolved ссылка, фейки в fence и
  inline code, `plain`-файл без записи, disabled/detection-only в коде;
  `expected.json` и `expected_references.json`; зарегистрировать case в
  `internal/testdata/docslinks/manifest.json` и
  `internal/testdata/selfcheck/manifest.json`.
- [x] 7. Добавить preflight cases: неверный `type`/форма записи
  (`invalid_profile`), несовпавший selector (`invalid_configuration`),
  добавление `source_types` без reapproval (`profile_approval_stale`) —
  каждый с `expected.json` и записями в оба manifest.
- [x] 8. Проверить регрессию старого режима: существующие cases (`clean`,
  `findings`, `token-boundary`, `cases/*`) дают побайтово прежние
  `expected.json` и прежние approval bindings; ни одно существующее
  требование канонической спеки не модифицировано.
- [x] 9. Обновить документацию: `docs/docs-links.md` (раздел про
  `source_types` и subset-ограничения), `docs/profile-schema.md`
  (`source_scope`, `scope_binding`), `docs/llm-profile-authoring.md`
  (когда объявлять тип и что проверять human reviewer),
  `internal/testdata/docslinks/README.md` (новые cases и ожидания).
- [x] 10. Выполнить verification только в CI: jobs `gofmt`, `build, vet,
  test` (`go build ./...`, `go vet ./...`, `go test ./... -count=1`),
  `self-check` и `cross-compile` в GitHub Actions workflow `verify`; зафиксировать
  в этом файле успешный run (jobs и commit) как evidence; локальные
  `go`-команды не выполнять и не считать их заменой CI. Evidence: commit
  `79d1bc6b80c0e6cbcc4540628121c96abcbcb9d9`, verify runs
  `49567768102` и `49567756298`, все jobs зелёные.
 - [x] 11. Отдельные human решения: принятие документационного контракта и
  затем приёмка поставки по `tasks.md` и CI evidence. Только после явной
  приёмки свести delta в `openspec/specs/docs-links/spec.md` и перенести
  bundle в `openspec/changes/archive/YYYY-MM-DD-<slug>/`; без выполненных
  пунктов и evidence bundle не архивируется. Delivery acceptance получена
  2026-12-15; delta сведена с канонической спецификацией, bundle перенесён в
  архив.
