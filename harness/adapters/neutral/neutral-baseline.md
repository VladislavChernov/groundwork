# Нейтральный baseline harness

Этот файл устанавливается для агента, отличного от OpenCode. Harness
изначально проектировался под OpenCode, поэтому в нейтральном режиме доступны
только общие инструкции, файлы и прямые запуски бинарников.

## Доступно

- Правила из `core-rules` в `AGENTS.md` (управляемый блок).
- Markdown skills выбранных модулей в `docs/harness/skills/<module>/SKILL.md`.
- Прямой синхронный запуск watcher:

  ```sh
  groundwork-ci-watch --config .groundwork/ci-watch.json --pull-request <n> --sha <sha>
  ```

- Проектные конфиги `.groundwork/ci-watch.json` и
  `.groundwork/profile.template.json`.
- POSIX `sh` hook `.githooks/pre-push`, если выбран `ci-watcher`.

## Недоступно без OpenCode-адаптера

- Слэш-команды `/ci-watch` и `/review-change`.
- Автоматическая загрузка skills по описанию.
- Ограничение permissions субагента `gate-reviewer` и сам subagent-запуск ревью.

Для `review-gate` требуется OpenCode-адаптер. Если нужных возможностей у агента
нет, он останавливается на шаге и объясняет человеку, что именно не может
сделать; имитировать установку или проверку запрещено.
