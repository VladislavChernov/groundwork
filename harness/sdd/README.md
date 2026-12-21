# sdd

Опциональный модуль spec-driven development с настраиваемым layout change
bundle. Он не привязан к одному каталогу или инструменту: проект может
использовать собственные пути и имена артефактов, если сохраняет явные
контрактные ворота.

- **Зачем нужно:** помочь агенту вести change bundle с proposal, design,
  delta specs и tasks, фиксировать contract acceptance до реализации, а
  delivery acceptance и архивирование — только после явного решения человека.
- **Зависимости:** `core-rules`.
- **Конфликты:** нет.
- **Устанавливаемые файлы:** `SKILL.md` →
  `.opencode/skills/sdd/SKILL.md` (с OpenCode-адаптером) или
  `docs/harness/skills/sdd/SKILL.md` (нейтральный baseline).
- **Параметры:** layout и имена каталогов задаются проектом; пример с
  `openspec/changes/<slug>/` и `openspec/specs/<capability>/spec.md` не является
  обязательным runtime-контрактом checks core.
