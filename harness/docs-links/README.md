# docs-links setup skill

Модуль настройки `docs.links` состоит из Markdown-скилла для агента и шаблона
чернового `profile.json`. Отдельного Go-конфигуратора, нового CLI или
исполняемого файла настройки нет.

- **Зачем нужно:** помочь агенту исследовать документацию проекта, показать
  человеку найденные семейства внутренних ссылок и реестры, подготовить
  черновой профиль и объяснить approval-контракт `groundwork docs.links`.
- **Внешняя предпосылка:** доступный бинарник `groundwork`; `docs.links` не
  является runtime-зависимостью harness, а модуль не зависит от его установки.
- **Зависимости:** `core-rules`.
- **Конфликты:** нет.
- **Устанавливаемые файлы:** `SKILL.md` →
  `.opencode/skills/docs-links/SKILL.md` (с OpenCode-адаптером) или
  `docs/harness/skills/docs-links/SKILL.md` (нейтральный baseline);
  `templates/profile.json` → `.groundwork/profile.template.json`.
- **Параметры:** нет. Профиль создаётся агентом только по согласию человека и
  всегда со статусом `draft` и `approval: null`.
