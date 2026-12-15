# Proposal: architecture-aware review gate

## Почему

Architecture context: this change extends the existing workflow harness checklist
and documentation; it does not introduce a new runtime layer or checks-core
dependency. Current boundaries are recorded in `docs/architecture.md` and ADR
`docs/decisions/0001-architecture-governance.md`.

`groundwork` теперь имеет архитектурный SSOT в `docs/architecture.md` и историю
решений в `docs/decisions/`. Текущий review gate проверяет bundle contract, но
не требует явно показать, как change соотносится с архитектурой.

Без такой проверки новый bundle может незаметно добавить слой, dependency
boundary или способ использования, противоречащий архитектурному SSOT, даже если
его proposal/design формально полны.

## Цель

Добавить в review gate правило `architecture-context-recorded`, которое делает
архитектурный контекст обязательным для review, не превращая advisory report в
автоматическое approval или merge blocker.

## Объём

- новый checklist rule ID `architecture-context-recorded`;
- проверка ссылок на `docs/architecture.md` и релевантные ADR, если bundle
  меняет компонент, слой, dependency boundary или вариант независимого
  использования;
- явное утверждение `architecture unchanged`, если bundle архитектуру не меняет;
- finding при противоречии proposal/design архитектурному SSOT;
- обновление review-gate docs, checklist и OpenSpec delta;
- regression fixture с отсутствующим architecture context и fixture с корректным
  `architecture unchanged`.

## Не входит

- автоматическое редактирование architecture SSOT или ADR;
- архитектурное решение самим reviewer;
- изменение permissions, report storage или JSON result contract;
- автоматический запуск архитектурного ревью без `/review-change`;
- runtime Go code и `docs.links` behavior.

## Проверка гипотезы

Намеренно сломанный bundle без architecture context должен получить находку по
новому rule ID. Bundle, явно заявляющий `architecture unchanged` и не вводящий
новую границу, не должен получить finding только за отсутствие ADR.
