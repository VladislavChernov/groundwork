# Детерминированный watcher GitHub Actions

**Статус:** реализовано в v0.4.0 как отдельный модуль harness и отдельный
самодостаточный бинарник `groundwork-ci-watch`.

## Цель

После `git commit` и `git push` harness должен детерминированно найти CI для
конкретного commit SHA, дождаться обязательных jobs и передать агенту
структурированный результат. При ошибке агент получает ссылки и логи только
упавших jobs, а не произвольный снимок GitHub Actions.

Watcher — отдельный процессный компонент harness. Он не является
runtime-зависимостью `groundwork` и не смешивается с checks core. Бинарник
самодостаточен: GitHub API/HTTP, JSON, polling, state machine и redaction
реализованы внутри и не требуют `curl`, `jq`, `python` или внешнего shell во
время работы. Bootstrap-инструкция `BOOTSTRAP.md` для его работы не нужна.

## Контракт запуска

Синхронный запуск из корня проекта:

```sh
groundwork-ci-watch --config .groundwork/ci-watch.json \
  --pull-request <number> --sha <sha> --pretty
```

Бинарник ищется в `PATH`, в корне распакованного релизного архива или в
`.groundwork/bin/` (на Windows — `groundwork-ci-watch.exe`). Для повторного
чтения завершённого run или разовой проверки без PR можно не передавать
`--pull-request`.

Ключевые флаги:

| Флаг | Назначение |
|---|---|
| `--config <path>` | Проектный конфиг (по умолчанию `.groundwork/ci-watch.json`). |
| `--sha <sha>` | Точный commit SHA для наблюдения (обязателен в синхронном режиме). |
| `--pull-request <number>` | Номер PR; при задании watcher ждёт совпадения head PR с SHA. |
| `--repository <owner/name>` | Переопределить repository из конфига. |
| `--workflow <name>` | Переопределить имя workflow. |
| `--job <name>` | Обязательное имя job; повторяемый флаг переопределяет список из конфига. |
| `--event <event>` | Переопределить event run (по умолчанию из конфига). |
| `--report <path>` | Записать JSON-отчёт в файл. |
| `--logs-dir <dir>` | Явно задать каталог для скачивания логов упавших шагов. |
| `--step-log <job-id>:<step-number>` | Дополнительно запросить конкретный шаг; флаг можно повторять. Нужен непустой `logs_dir`. |
| `--poll-seconds`, `--discovery-timeout-minutes`, `--jobs-timeout-minutes`, `--wait-for-head-seconds` | Переопределить тайминги из конфига. |
| `--pretty` | Отступ JSON в два пробела. |
| `--help` | Напечатать usage и выйти с `0`. |

CLI-флаги имеют приоритет над значениями файла конфига. Флаги hook-режима
(`--remote`, `--refs-file`, `--report-dir`) описаны ниже.

## Проектный конфиг

Конфиг — JSON-документ со схемой `groundwork-ci-watch-config-v1`; шаблон лежит
в `harness/ci-watcher/templates/ci-watch.json`. Поля:

| Поле | Смысл |
|---|---|
| `schema_version` | Обязательно `groundwork-ci-watch-config-v1`. |
| `provider` | Только `github-actions`. Иное значение — `provider not supported`, exit `2`. |
| `repository` | `owner/name`; при пустом поле выводится из remote. |
| `workflow` | Имя workflow, например `verify`. Не зашито в бинарник. |
| `required_jobs` | Непустой список точных display names обязательных jobs. |
| `event` | Ожидаемый event run, по умолчанию `pull_request`. |
| `poll_seconds` | Интервал polling, по умолчанию 20 секунд. |
| `discovery_timeout_minutes` | Bounded timeout поиска run, по умолчанию 60 минут. |
| `jobs_timeout_minutes` | Bounded timeout ожидания jobs, по умолчанию 60 минут. |
| `wait_for_head_seconds` | Ожидание, пока head PR станет равен запрошенному SHA. |
| `report_dir` | Каталог отчётов hook-режима, по умолчанию `.git/ci-watch`. |
| `logs_dir` | Каталог для логов шагов с `failure`/`timed_out`; пустое значение означает «не скачивать». |

Имена workflow и jobs — проектные данные: другой проект задаёт свой конфиг без
изменения бинарника. Для репозитория `groundwork` конфиг
`.groundwork/ci-watch.json` повторяет фактические display names всех 14 jobs
workflow `.github/workflows/verify.yml`:

- `gofmt`;
- `build, vet, test`;
- `self-check`;
- `cross-compile linux/amd64`, `cross-compile linux/arm64`;
- `cross-compile windows/amd64`, `cross-compile windows/arm64`;
- `cross-compile darwin/amd64`, `cross-compile darwin/arm64`;
- `release-package`, `release-verify`;
- `bootstrap linux`, `bootstrap windows`, `bootstrap macos`.

Matrix jobs считаются отдельными обязательными jobs. При изменении workflow
проектный конфиг обновляется вместе с ним; CI-валидатор проверяет соответствие
`required_jobs` фактическим именам workflow.

## Выбор запуска

Watcher находит run через GitHub API по точному `workflow`, `head_sha` и
`event` из конфига (с учётом CLI-переопределений). События `push` и
`pull_request` не смешиваются: выбирается только run с event из конфига; при
нескольких совпадениях — самый новый по времени создания, затем по ID.
Создание run после push может быть отложено, поэтому discovery выполняется с
bounded polling до `discovery_timeout_minutes`.

Если задан `--pull-request`, watcher сначала до `wait_for_head_seconds` ждёт,
что head PR равен переданному SHA. Если PR head не совпал за отведённое время,
результат — `timeout` с exit `1`. Отсутствие run за discovery timeout — также
`timeout`, а не success.

## Состояния, jobs и время

```text
discovering -> run_found -> waiting_jobs -> completed
```

Терминальные состояния отчёта:

- `success` — run завершён и все обязательные jobs успешны;
- `failure` — хотя бы один обязательный job завершился неуспешно;
- `cancelled` — run или обязательный job отменён;
- `timeout` — discovery, ожидание head PR или ожидание jobs вышло за timeout;
- `error` — ошибка входа, конфига, сети, credentials или неподдерживаемый
  провайдер.

Обязательные jobs оцениваются по точному имени; отсутствующий обязательный job
не считается успешным. Matrix jobs оцениваются как отдельные jobs. Bounded
polling и отдельные timeouts не позволяют watcher ждать бесконечно.

## Отчёт, логи и exit codes

Стабильный JSON-отчёт имеет схему `groundwork-ci-watch-report-v1` и содержит:

- `schema_version`, `provider`, `state`, `message`;
- `repository`, `pull_request`, `branch`, `sha`, `workflow`, `event`;
- `run_id`, `run_url`;
- `jobs` в порядке `required_jobs`: `name`, `status`, `conclusion`, `url`,
  `log_url`, `job_id` и `steps` (для каждого шага: `number`, `name`, `status`,
  `conclusion`);
- сведения о состоянии/ошибке без credentials.

Exit codes:

- `0` — `success`;
- `1` — `failure`, `cancelled` или `timeout`;
- `2` — `error` (включая `provider not supported`, невалидный конфиг/аргументы,
  сетевые ошибки и credentials).

Логи скачиваются только при явно заданном непустом `logs_dir` (из конфига или
`--logs-dir`). Первый проход сохраняет только шаги с `failure` или `timed_out`
внутри неуспешных обязательных jobs; полный лог job и успешные шаги автоматически
не загружаются. Отчёт содержит ID jobs и метаданные всех их шагов. После чтения
результата агент может повторно запустить watcher с `--step-log <job-id>:<step-number>`
для отдельных шагов, которые нужны для диагностики; флаг повторяемый. Повторный
запуск снова получает только упавшие шаги плюс явно выбранные, без полного лога.
Ошибка загрузки/сохранения логов не меняет CI-state; тело лога больше 32 MiB
отклоняется без частичного файла. Без `logs_dir` отчёт ограничивается ссылками и
метаданными шагов. GitHub token и `Authorization` header никогда не попадают в
отчёт, stdout/stderr, логи, имена файлов или сохранённые материалы; watcher не
печатает и не сохраняет значение token. Он не выполняет merge и не редактирует
файлы проекта.

Повторный запуск для того же SHA идемпотентно читает существующий run и не
создаёт новый CI.

## Skill, команда и обязательное правило

Модуль `ci-watcher` поставляется с Markdown skill `SKILL.md`, шаблоном конфига,
POSIX `sh` hook и бинарником `groundwork-ci-watch`. В OpenCode он доступен как
skill `ci-watcher` и команда `/ci-watch`; нейтральный адаптер даёт инструкцию и
прямой вызов бинарника.

Если решение harness зависит от результата CI — включая merge, delivery
acceptance, release или утверждение о регрессии — watcher обязателен. Агент
MUST запустить синхронную проверку для конкретного PR и SHA и дождаться
терминального состояния `success` или явного failure/cancelled/timeout/error.
Ручной снимок GitHub API, страница Actions или проверка одного job не заменяют
watcher: они не фиксируют полный набор обязательных jobs и не являются
достаточным CI evidence.

При `failure` агент использует отчёт, ссылки failed jobs и только логи упавших
шагов. Сверяет метаданные шагов с причиной ошибки; если контекста недостаточно,
повторно запрашивает только нужные шаги через `--step-log`, а не полный job log.
Не выполняет merge до устранения проблемы и повторной синхронной проверки.

## POSIX hook и фоновый режим

Hook `.githooks/pre-push` (в каталоге частей —
`harness/ci-watcher/hooks/pre-push`) написан на POSIX `sh` и работает также в
`sh` из Git for Windows. Он подключается через:

```sh
git config core.hooksPath .githooks
```

Чужой `core.hooksPath` не затирается автоматически: bootstrap сообщает о нём и
предлагает подключить hook вручную. Сам hook не содержит логики выбора
run/jobs, GitHub API или парсинга логов: он только читает refs из stdin,
находит бинарник и запускает его фоновым процессом, не блокируя `git push`.
Бинарник ищется в `GROUNDWORK_CI_WATCH_BIN` (если задан), `PATH`, корне
проекта или `.groundwork/bin/`.

Режим задаётся `GROUNDWORK_CI_WATCH`:

- `auto` (по умолчанию) или `always` — запустить watcher в фоне; при заданном
  `GROUNDWORK_CI_WATCH_CONFIG` передать его через `--config`, иначе используется
  конфиг по умолчанию; hook передаёт `--remote <remote> --refs-file <temp>`;
- `never` — не запускать watcher; hook вычитывает stdin и выходит с `0`;
- иное значение — диагностика и exit `2`.

В hook-режиме бинарник находит открытые PR для отправленных branch heads,
передаёт `report_dir` из конфига и для каждого PR пишет JSON-отчёт в
`.git/ci-watch/<pr>-<sha12>.json`. Если открытого PR нет, выводится подсказка.
Собственный вывод и ошибки фонового процесса дописываются в
`<git-dir>/groundwork-ci-watch-hook.log`. Если бинарник не найден, hook
сообщает об этом, пишет запись в лог и позволяет push завершиться без watcher.

Фоновый запуск не влияет на код возврата `git push` и не заменяет обязательную
синхронную проверку перед merge: результат фонового процесса не является
gate. Для разового отключения используйте
`GROUNDWORK_CI_WATCH=never git push`.

## Границы и ограничения

- Поддерживается только GitHub Actions; для других провайдеров возвращается
  явный отказ `provider not supported` с exit `2`.
- Нужны сеть, доступ к GitHub и credentials (`GH_TOKEN`/`GITHUB_TOKEN` или
  `git credential fill`).
- Watcher не выполняет merge, не редактирует репозиторий и не создаёт
  lifecycle-состояние.
- Git не предоставляет клиентский `post-push` hook, поэтому используется
  `pre-push` с фоновым процессом; синхронный `/ci-watch` остаётся обязательным
  перед CI-зависимыми решениями.
- Тесты watcher покрывают mock GitHub API: выбор run, delayed discovery, два
  run на один push, matrix jobs, failure, cancelled, timeout, отсутствие
  run/job, повторное чтение, redaction token, загрузку логов, приоритет
  конфига/CLI, неподдерживаемый провайдер и ошибки сети/credentials.
