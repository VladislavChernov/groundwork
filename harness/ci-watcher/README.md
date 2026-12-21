# ci-watcher

Отдельный модуль детерминированного наблюдения за GitHub Actions. Состоит из
Markdown-скилла, шаблона проектного конфига, POSIX `sh` hook и отдельного
самодостаточного Go-бинарника `groundwork-ci-watch`.

- **Зачем нужно:** находить CI run по точному workflow/SHA/event, дожидаться
  обязательных jobs до терминального состояния и выдавать стабильный
  JSON-отчёт без ручных API-снимков.
- **Внешние предпосылки:** бинарник `groundwork-ci-watch`, GitHub Actions,
  сеть/GitHub и credentials (`GH_TOKEN`/`GITHUB_TOKEN` или
  `git credential fill`). Поддерживается только провайдер `github-actions`;
  иное значение даёт `provider not supported` и exit `2`.
- **Зависимости:** нет; модуль не зависит от `BOOTSTRAP.md` и устанавливается
  отдельно от остальных частей.
- **Конфликты:** нет.
- **Устанавливаемые файлы:** `SKILL.md` →
  `.opencode/skills/ci-watcher/SKILL.md` или
  `docs/harness/skills/ci-watcher/SKILL.md`;
  `templates/ci-watch.json` → `.groundwork/ci-watch.json`;
  `hooks/pre-push` → `.githooks/pre-push` (исполняемый POSIX `sh`).
- **Параметры конфига:** `schema_version`, `provider`, `repository`,
  `workflow`, `required_jobs`, `event`, `poll_seconds`,
  `discovery_timeout_minutes`, `jobs_timeout_minutes`,
  `wait_for_head_seconds`, `report_dir`, `logs_dir`. Имена workflow и jobs не
  зашиты в бинарник.
- **Hook:** запускается в фоне и не блокирует `git push`; отключается
  `GROUNDWORK_CI_WATCH=never`, неверное значение даёт exit `2`. Hook не
  заменяет синхронный запуск перед merge.
