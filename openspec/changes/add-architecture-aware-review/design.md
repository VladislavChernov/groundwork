# Design: architecture-aware review gate

Architecture context: the existing review-gate harness is extended in place;
checks core, CLI runtime and machine-checkable behavior are unchanged. See
`docs/architecture.md` and `docs/decisions/0001-architecture-governance.md`.

## Источник истины

Reviewer читает `docs/architecture.md` как текущий архитектурный SSOT и
релевантные `docs/decisions/*.md` как историю решений. `openspec/project.md`
задаёт порядок: reconnaissance → architecture SSOT/ADR → OpenSpec bundle.

## Проверяемое утверждение bundle

Proposal или design должны содержать один из вариантов:

1. `Architecture context: unchanged` — change не вводит компонент, слой,
   dependency boundary, новый runtime path или новый вариант независимого
   использования;
2. ссылку на `docs/architecture.md` и релевантный ADR/раздел, если архитектура
   затрагивается.

Reviewer не принимает архитектурное решение. Он проверяет наличие контекста,
сопоставляет заявленную границу с SSOT и сообщает противоречие как finding.

## Rule ID

`architecture-context-recorded` задаёт следующие вопросы:

- указан ли architecture context в proposal/design;
- если заявлено `unchanged`, действительно ли scope не меняет архитектуру;
- если архитектура меняется, существуют ли ссылка на SSOT и ADR/решение;
- не противоречит ли proposed boundary текущему SSOT;
- перечислены ли открытые архитектурные вопросы.

Отсутствие ADR при `architecture unchanged` не является дефектом. Отсутствие
контекста при новом слое или противоречие SSOT — finding с точным evidence.

## Отчёт и staleness

Architecture SSOT и прочитанные ADR входят в `Staleness inputs`, если reviewer их
использовал. Report должен указывать architecture context в verification
boundaries или findings. Формат отчёта, permissions и advisory boundary не
меняются.

## Fixture verification

Regression material содержит два документационных bundle:

- broken: новый слой без architecture context;
- clean: `Architecture context: unchanged` и scope без новой границы.

Они проверяют checklist reasoning, а не runtime. Реальный slash-command прогон
остаётся отдельным evidence.
