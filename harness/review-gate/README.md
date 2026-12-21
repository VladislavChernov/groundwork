# review-gate

Опциональный модуль явного консультативного ревью одного OpenSpec change
bundle. Входит в каталог частей harness и не влияет на checks core.

- **Зачем нужно:** дать человеку ограниченного read-only reviewer'а, который по
  команде `/review-change` проверяет change bundle по фиксированному чеклисту и
  сохраняет отчёт только в ignored `review/`.
- **Зависимости:** `adapters/opencode` и `core-rules`. Для нейтрального агента
  модуль не устанавливается: permissions субагента и слэш-команда относятся к
  OpenCode-адаптеру.
- **Конфликты:** нет.
- **Устанавливаемые файлы:** `SKILL.md` →
  `.opencode/skills/review-gate/SKILL.md`; `references/*` →
  `.opencode/skills/review-gate/references/*`. Команда
  `.opencode/commands/review-change.md` и агент
  `.opencode/agents/gate-reviewer.md` поставляются
  `adapters/opencode`.
- **Параметры:** нет. Ревью не запускается автоматически и не является
  одобрением, приёмкой или решением.
