# История изменений

## 0.3.0 — 2026-12-16

Релиз опубликован:
https://github.com/VladislavChernov/groundwork/releases/tag/v0.3.0.

### 2026-12-16

- Реализован детерминированный CI watcher: выбор `pull_request` run по
  `head_sha`, ожидание обязательных и matrix jobs до `completed`, bounded
  timeouts, JSON-отчёт, состояния `success`/`failure`/`cancelled`/`timeout` и
  загрузка логов упавших jobs.
- Добавлены команда `/ci-watch`, skill `ci-watcher`,
  `scripts/install-hooks.ps1` и `pre-push` hook, который запускает watcher
  фоновым процессом и пишет отчёты в `.git/ci-watch/`.
- Harness требует watcher для любых CI-зависимых решений: merge, delivery,
  release и подтверждение регрессии.
- Архивирован `add-release-v0.2.0`.
- Подготовлен release record `v0.3.0`.
- CI evidence: PR #34 run `49572552579`, PR #35 run `49573325802`, PR #36 run
  `49574681440`, PR #37 run `49740706340`, PR #38 run `49741560242`.

### 2026-12-15

- Принят контракт и реализован Markdown-aware source parsing для `docs.links`:
  optional `source_scope.source_types` (`plain`/`markdown`), фильтрация fenced
  code blocks и same-line inline code spans, `invalid_configuration` с полем
  `selector` при несовпавшем selector.
- Непустой `source_types` входит в `scope_binding` и требует повторного
  human approval; отсутствие поля сохраняет прежнее поведение.
- Delta сведена в `openspec/specs/docs-links/spec.md`; bundle перенесён в
  `openspec/changes/archive/2026-12-15-add-docs-links-markdown-source-parsing/`.
- Зафиксирована политика расширения error kinds в `docs/error-kinds.md`;
  вариант `source_type_selector_no_match` отложен как отдельное изменение
  требования `stable-json-result`.
- CI evidence реализации: commit `79d1bc6`, verify runs `49567768102` и
  `49567756298`; архивный PR #33 — runs `49572043585` и `49572009457`.

## 0.2.0 — 2026-12-15

Релиз опубликован:
https://github.com/VladislavChernov/groundwork/releases/tag/v0.2.0.

### 2026-12-14

- Добавлена каноническая спецификация `docs.links` в
  `openspec/specs/docs-links/spec.md`.
- Оба bundle `docs.links` перенесены в
  `openspec/changes/archive/2026-12-14-*`.
- Исправлены ссылки, затронутые архивацией, включая ссылку на отчёт о релизе.
- Архивирован принятый review-gate bundle; каноническая спецификация добавлена в
  `openspec/specs/review-gate/spec.md`.
- Проверка `verify` для архивного коммита прошла успешно:
  [CI run 49263001432](https://github.com/VladislavChernov/groundwork/actions/runs/49263001432).
- Архивирован принятый docs.links token-boundary bundle; delta сведена в openspec/specs/docs-links/spec.md.
- Архивирован принятый self-check bundle; canonical spec добавлена в `openspec/specs/self-check/spec.md`.
- Архивирован architecture-aware review bundle; review-gate получил правило `architecture-context-recorded`.
- Подготовлен release record `v0.2.0`; CI run `49484367162` и portable artifacts проверены.
