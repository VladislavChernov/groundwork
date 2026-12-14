# Задачи: docs.links

> Все пункты изначально не выполнены. Сначала проходит ревью и принятие
> документационного контракта. Пункты реализации — заблокированный будущий план,
> а не команда начинать код: необходимы и принятие документов, и отдельное явное
> решение пользователя о технологическом стеке.
>
> Актуальный статус: пункты 4–13 реализованы и проверены в CI
> (`gofmt`, `go vet`, `go test`, кросс-сборка); task 11 подтверждён
> `authoring-simulation/verification.md`.

## Документационное ревью — до реализации

- [x] 1. Провести ревью `README.md`, `docs/docs-links.md`, `docs/profile-schema.md`,
  `docs/llm-profile-authoring.md`, `docs/examples/links-profile.example.json`,
  `openspec/project.md`, proposal, design, spec и `tasks.md` на точность evidence,
  тестируемость требований и human-approval boundary. Documentation gate: APPROVE.
- [x] 2. Зафиксировать отдельное решение пользователя о принятии контракта
  до реализации; контрактное одобрение не считать финальной приёмкой поставки.
  Record: `contract-acceptance.md`.
- [x] 3. Получить отдельное решение пользователя о технологическом стеке: Go;
  пользовательский runtime — portable binary/archive. Компиляция и verification
  будут выполнены отдельным gate после написания кода и unit-тестов.

## Будущая реализация — заблокирована пунктами 1–3

- [x] 4. Реализовать deterministic validation machine-readable profile file по
  `docs/profile-schema.md` до source scanning; invalid profile и `draft` status
  должны завершаться preflight error `2` без scan/findings/clean.
- [x] 5. После одобрения контракта и отдельного решения о стеке реализовать
  приоритет root: root запроса > root конфигурации > discovery по настроенным
  маркерам; ошибочный root не должен запускать fallback.
- [x] 6. Реализовать root-relative selectors: include union, требование совпадения
  каждого include selector, exclude union после включений и exclude precedence;
  проверить no-match selectors, пустой scope, duplicate paths и multiple roots.
- [x] 7. Реализовать profile-defined family detection/resolution по profile IDs,
  syntax/patterns, catalogs и rules. Не добавлять встроенные family IDs,
  project-specific syntax или domain-specific resolvers в core.
- [x] 8. Создать синтетическую фикстуру минимум с двумя нейтральными configured
  families, например `requirement` (`REQ-123`) и `decision` (`RFC-42`); это test
  profile, не утверждение о реализованных parsers. Использовать approved fixture
  profile с human approval record. Проверить валидный, unresolved и ambiguous
  cases, одну disabled family, одну detection-only family,
  root/selectors, exclusions, invalid profile и input errors.
- [x] 9. Проверить profile status boundary: `draft` валидируется, но не запускает
  scan и не даёт clean/final acceptance; `approved` требует human approval record;
  approval нельзя выставить LLM authoring process.
- [x] 10. Проверить approval binding: совпадение `profile_version`, normalized
  scope binding и scan-affecting family binding; stale/mismatched version, scope
  или family MUST дать `profile_approval_stale`, exit `2`, без scan/findings/clean;
  fixture должен отдельно покрывать повторное approval после profile edit.
- [x] 11. Проверить optional LLM authoring output: draft profile + evidence report
  со source paths/line ranges, family syntax, registry evidence, resolution
  hypotheses и `observed`/`inferred`/`unknown`; unknown/ambiguous cases остаются
  явными, registry не изобретается, файлы не записываются, runtime core не вызывает
  LLM. Проверка: `authoring-simulation/verification.md`.
- [x] 12. Проверить JSON finding/error schemas, profile metadata/status, reason,
  deterministic ordering, `scan_complete` и partial findings при input errors;
  проверить, что stale approval использует JSON `errors[].kind:
  profile_approval_stale`; неполный или draft-profile результат не должен
  выглядеть как clean.
- [x] 13. Проверить exit codes: `0` clean только для approved profile, `1`
  findings/unscanned без input/config errors, `2` invalid/draft profile и прочие
  input/configuration errors.

## Финальная приёмка и архивирование

- [x] 14. После реализации и проверки синтетической фикстуры получить отдельную
  финальную приёмку поставки; не подменять её предыдущим одобрением контракта.
  Приёмка получена 2026-12-12 — см.
  [`../2026-12-14-add-docs-links-cli/delivery-acceptance.md`](../2026-12-14-add-docs-links-cli/delivery-acceptance.md).
- [x] 15. После финальной приёмки свести delta с канонической спецификацией и
  архивировать bundle согласно `openspec/project.md`. Внешняя валидация не
  блокирует это архивирование, если пользователь отдельно не сделал portability
  claim критерием поставки. Архивирование отложено решением пользователя
 2026-12-12; выполнить только после отдельного одобрения. Выполнено
 2026-12-14: каноническая спецификация создана в
 `openspec/specs/docs-links/spec.md`, оба bundle перенесены в архив по дате.
 Evidence: commit `30e8b0c55d7acdaf1ec9a25db8c21c20e2cfc861`; CI `verify` run
 `https://github.com/VladislavChernov/groundwork/actions/runs/49263001432`;
 проверка ссылок после архивации — 0 broken links.

## Условная проверка portability claim

- [x] 16. Если планируется заявлять переносимость, проверить срез минимум на двух
  несвязанных внешних репозиториях с различающимися family IDs и/или
  syntax/registry profiles, чистыми контролями и искусственно внесёнными
  дефектами; не ограничиваться одной и той же profile grammar. Проверено на
  `nodejs/node` (`deprecation` / `DEP{digits}`) и `python/peps` (`pep` /
  `PEP {digits}`): [`portability/report.md`](portability/report.md).
- [x] 17. До такого заявления записать false positives, false negatives,
  повторяемость, стоимость настройки и человеческую приёмку/триаж; без этой
  evidence не заявлять переносимость. Записано в
  [`portability/report.md`](portability/report.md); публичный claim не заявлен.

Внешняя валидация выполнена 2026-12-13. Публичный portability claim остаётся
отдельным решением пользователя: evidence ограничен двумя репозиториями и
литеральными грамматиками, зафиксированными в профилях.
