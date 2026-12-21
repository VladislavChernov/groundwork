---
name: ci-watcher
description: Deterministically watch GitHub Actions jobs for an exact commit SHA
---

# CI watcher

Если решение, merge, delivery acceptance, release или утверждение о CI success
зависит от CI, этот skill обязателен. Ручной снимок GitHub API, страница
Actions или проверка одного job не заменяют watcher.

## Синхронный запуск

Найди бинарник `groundwork-ci-watch` (`groundwork-ci-watch.exe` на Windows) в
`PATH`, в корне распакованного релизного архива или в `.groundwork/bin/` и
запусти его из корня проекта:

```sh
groundwork-ci-watch --config .groundwork/ci-watch.json \
  --pull-request <number> --sha <sha> --pretty
```

Workflow, event, `required_jobs`, таймауты и `report_dir` берутся из
`.groundwork/ci-watch.json`; флаги CLI переопределяют значения конфига. Для
разовой проверки можно передать `--report <path>`. Логи скачиваются только для
неуспешных jobs и только когда явно задан непустой `logs_dir` (в конфиге или
через `--logs-dir <dir>`); по умолчанию логи не загружаются.

Дождись терминального состояния и кода возврата:

- `success` → exit `0`;
- `failure`, `cancelled`, `timeout` → exit `1`;
- `error` (включая `provider not supported`, невалидный конфиг, сеть и
  credentials) → exit `2`.

При `failure` используй отчёт, ссылки failed jobs и скачанные (если явно
запрошены) логи для диагностики. Не выполняй merge до устранения failure и
повторной синхронной проверки. Не редактируй репозиторий и не делай merge в
рамках watcher.

Никогда не печатай GitHub token и не записывай Authorization header в отчёт,
логи или файлы. Не используй ручной GitHub API-запрос как доказательство CI
success.

## Hook и фон

Hook `.githooks/pre-push` (POSIX `sh`) только передаёт параметры бинарнику и
запускает его фоновым процессом, не блокируя push. Он не заменяет синхронный
запуск перед merge: результат фонового процесса не влияет на код возврата
`git push`. Для разового отключения используй `GROUNDWORK_CI_WATCH=never`; для
принудительного запуска — `always`. Отчёты пишутся в `report_dir` из конфига.
Hook подключается через `git config core.hooksPath .githooks`; не затирай чужой
`core.hooksPath` без явного решения.
