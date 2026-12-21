# Адаптер OpenCode

Адаптер для агента OpenCode V2. Даёт проектные слэш-команды и subagent
`gate-reviewer` с ограниченными permissions. Другие агенты получают нейтральный
baseline; harness изначально проектировался под OpenCode.

## Что устанавливается

- `commands/ci-watch.md` → `.opencode/commands/ci-watch.md`
- `commands/review-change.md` → `.opencode/commands/review-change.md`
- `agents/gate-reviewer.md` → `.opencode/agents/gate-reviewer.md`
- Skills выбранных модулей (`docs-links`, `ci-watcher`, `review-gate`, `sdd`) →
  `.opencode/skills/<module>/...`

## Зависимости и ограничения

- Требует `core-rules`.
- Взаимно конфликтует с `adapters/neutral`.
- Модуль `review-gate` требует этот адаптер.
- Права `gate-reviewer` ограничены чтением, `glob`/`grep`, загрузкой skill
  `review-gate` и записью только в `review/**`; остальные действия запрещены.
- Адаптер не является runtime-зависимостью checks core.
