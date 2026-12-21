# Каталог частей harness

Каталог `harness/` — переносимый источник частей harness для репозитория и
релизного архива. `BOOTSTRAP.md` в корне пакета объясняет агенту, как выбрать и
установить части обычными файловыми, git- и shell-командами. Исполняемого
установщика, CLI-движка установки и lifecycle-команд нет.

## Состав

- `harness/manifest.json` — машиночитаемый манифест каталога по схеме
  `groundwork-harness-manifest-v1`;
- `harness/core-rules/` — обязательные обобщённые правила;
- `harness/adapters/` — взаимно конфликтующие адаптеры: `adapters/neutral` и
  `adapters/opencode`;
- `harness/docs-links/` — Markdown-скилл настройки `docs.links` и шаблон
  чернового профиля;
- `harness/ci-watcher/` — скилл, шаблон конфига и POSIX `sh` hook для
  `groundwork-ci-watch`;
- `harness/review-gate/` — опциональный модуль ревью change bundle (требует
  `adapters/opencode`);
- `harness/sdd/` — опциональный модуль spec-driven development с настраиваемым
  layout;
- `harness/presets/` — опциональные примеры и presets.

Каждая часть имеет `README.md`: что это, зачем нужно, зависимости, конфликты,
устанавливаемые файлы и параметры. Манифест описывает только содержимое
каталога и версии частей, а не установленное состояние на машине пользователя.
