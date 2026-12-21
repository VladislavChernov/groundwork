# Delta spec: ci-watcher

## ADDED Requirements

### Requirement: ci-watcher-module-and-binary

Модуль `ci-watcher` MUST поставляться как отдельный скилл/модуль работы с
репозиторием: Markdown skill/команда для агента, POSIX `sh` hook (опционально),
отдельный Go-бинарник `groundwork-ci-watch` и проектный конфиг. Бинарник MUST
быть самодостаточным (GitHub API/HTTP/JSON/polling/state machine/redaction
внутри) и MUST NOT требовать `curl`, `jq`, `python` или PowerShell во время
работы. Модуль MUST NOT зависеть от `BOOTSTRAP.md` и MUST устанавливаться
отдельно от остальных частей.

#### Scenario: Watcher без bootstrap

**WHEN** `groundwork-ci-watch` запущен в проекте, где `BOOTSTRAP.md` не
установлен или удалён

**THEN** watcher MUST работать по своему конфигу/аргументам без обращения к
bootstrap-материалам.

#### Scenario: Hook и skill только передают параметры

**WHEN** hook или агентская команда запускает наблюдение за CI

**THEN** они MUST только передать параметры/путь к конфигу бинарнику
`groundwork-ci-watch`

**AND** MUST NOT содержать собственную логику выбора run/jobs или парсинг
JSON.

#### Scenario: Нет PowerShell

**WHEN** модуль `ci-watcher` используется на Windows или Unix

**THEN** его hook/скрипты MUST быть POSIX `sh` и MUST NOT требовать `pwsh` или
`powershell`.

### Requirement: ci-watcher-config-contract

Проектный конфиг watcher MUST быть JSON-документом со схемой
`groundwork-ci-watch-config-v1`. Он MUST задавать провайдера, репозиторий,
workflow, непустой список обязательных jobs, событие, таймауты, интервал
polling и пути отчётов/логов; CLI-флаги MUST переопределять значения конфига.
Workflow и список jobs MUST NOT быть зашиты в бинарник.

#### Scenario: Конфиг для произвольного проекта

**WHEN** проект задаёт в конфиге другое имя workflow и произвольный набор
обязательных jobs (включая matrix jobs)

**THEN** watcher MUST использовать именно эти значения, а не `verify` и не
встроенный список jobs.

#### Scenario: Минимальная валидация конфига

**WHEN** конфиг отсутствует, невалиден, не содержит `workflow`/`repository`
или `required_jobs` пуст/содержит нестроковые или дублирующиеся имена

**THEN** watcher MUST вернуть состояние `error` с кодом возврата `2` до
сетевых запросов.

#### Scenario: Переопределение флагами

**WHEN** аргументы командной строки задают `--pull-request`, `--sha`,
`--repository`, `--workflow`, `--event`, `--job` или таймауты

**THEN** они MUST иметь приоритет над значениями из файла конфига.

### Requirement: ci-watcher-provider-scope

Первая версия watcher MUST поддерживать только провайдер `github-actions`. Для
любого другого значения `provider` watcher MUST вернуть явный отказ с
сообщением `provider not supported` и кодом возврата `2`, без попыток
абстрагироваться над другими CI-провайдерами.

#### Scenario: Неподдерживаемый провайдер

**WHEN** конфиг задаёт `provider`, отличный от `github-actions`

**THEN** watcher MUST не выполнять GitHub-запросы и вернуть `error`/exit `2` с
диагностикой `provider not supported`.

### Requirement: ci-watcher-run-discovery

Watcher MUST находить GitHub Actions run по точному совпадению имени
workflow, `head_sha` = переданному SHA и выбранному `event` (по умолчанию
`pull_request`), с ограниченным discovery-таймаутом и polling. Run разных
событий для одного SHA MUST NOT смешиваться. При нескольких совпадающих run
выбор MUST быть детерминированным (самый новый по времени создания, при
равенстве — по `run_id`). Отсутствие run до истечения таймаута MUST давать
`timeout`, а не success.

#### Scenario: Задержанное появление run

**WHEN** после push run ещё не создан, но появляется в пределах
`discovery_timeout_minutes`

**THEN** watcher MUST продолжить polling и подхватить run с точным SHA,
workflow и event.

#### Scenario: Два run на один push

**WHEN** для одного SHA существуют run с event `push` и run с event
`pull_request`

**THEN** watcher MUST выбрать только run с event из конфига (по умолчанию
`pull_request`) и MUST NOT смешивать jobs из разных run.

#### Scenario: Run не появился

**WHEN** discovery-таймаут истёк, а подходящий run не найден

**THEN** результат MUST иметь состояние `timeout`, код возврата `1` и
диагностическое сообщение, а watcher MUST NOT ждать бесконечно.

#### Scenario: PR head ещё не совпал с SHA

**WHEN** задан PR и `wait_for_head_seconds > 0`, а head PR ещё не равен
переданному SHA

**THEN** watcher MUST ждать совпадения в пределах таймаута

**AND** при истечении таймаута MUST вернуть не-success.

### Requirement: ci-watcher-job-evaluation

Watcher MUST оценивать каждый job из `required_jobs` по точному имени среди
jobs выбранного run. Каждый matrix job MUST считаться отдельным обязательным
job. Если `required_jobs` содержит имя, для которого в завершённом run нет
job, или хотя бы один обязательный job не имеет `status: completed` и
`conclusion: success`, результат MUST NOT быть `success`.

#### Scenario: Все обязательные jobs успешны

**WHEN** run завершён, все имена из `required_jobs` найдены и каждый
соответствующий job имеет `status: completed` и `conclusion: success`

**THEN** watcher MUST вернуть состояние `success`.

#### Scenario: Отсутствующий обязательный job

**WHEN** run завершён, но одно из имён `required_jobs` отсутствует в jobs run

**THEN** результат MUST быть `failure`, а в отчёте MUST быть запись этого job
со статусом `missing`.

#### Scenario: Matrix jobs

**WHEN** workflow содержит несколько matrix jobs с разными именами

**THEN** каждый matrix job MUST быть отдельно сопоставлен со своей записью в
`required_jobs`

**AND** отсутствие или failure хотя бы одного из них MUST NOT давать `success`.

#### Scenario: Не-success conclusion

**WHEN** обязательный job завершён с conclusion `failure`, `cancelled`,
`skipped`, `neutral` или `timed_out`

**THEN** результат MUST NOT быть `success`.

### Requirement: ci-watcher-state-and-termination

Watcher MUST иметь детерминированную state machine с ограниченными таймаутами:
`discovering → run_found → waiting_jobs → running → success | failure |
cancelled | timeout`, а также состояние `error` для ошибок входа, конфига,
провайдера, credentials и сети. `cancelled` run MUST NOT считаться success;
ожидание jobs MUST завершаться по `jobs_timeout_minutes` состоянием `timeout`.

#### Scenario: Run отменён

**WHEN** выбранный run завершён с conclusion `cancelled`

**THEN** watcher MUST вернуть состояние `cancelled` и код возврата `1`.

#### Scenario: Jobs не завершились вовремя

**WHEN** `jobs_timeout_minutes` истёк, а часть обязательных jobs не завершена

**THEN** watcher MUST вернуть состояние `timeout` и код возврата `1` с
незавершёнными jobs в отчёте.

#### Scenario: Ошибка сети или credentials

**WHEN** GitHub API недоступен, credentials отсутствуют или сетевой запрос
завершился ошибкой

**THEN** watcher MUST вернуть состояние `error` и код возврата `2`

**AND** MUST отличать это состояние от `failure` и `timeout` в отчёте.

### Requirement: ci-watcher-report-and-exit-codes

Watcher MUST выдавать стабильный machine-readable JSON-отчёт со схемой
`groundwork-ci-watch-report-v1`: `provider`, `state`, `repository`,
`pull_request` (nullable), `branch` (nullable), `sha`, `workflow`, `event`,
`run_id` (nullable), `run_url` (nullable), `jobs`, `message` (nullable). Каждый
job MUST содержать `name`, `status`, `conclusion`, `url`, `log_url`
(nullable). Порядок jobs MUST соответствовать `required_jobs`, а одинаковые
входы MUST давать эквивалентный отчёт. Exit codes: `0` — `success`; `1` —
`failure`/`cancelled`/`timeout`; `2` — `error`.

#### Scenario: Отчёт при failure

**WHEN** один из обязательных jobs завершился с `conclusion: failure`

**THEN** JSON MUST содержать `state: "failure"`, записи всех обязательных jobs
в порядке конфига, ссылки и сообщение для failed job, а процесс MUST
завершиться кодом `1`.

#### Scenario: Отчёт при success

**WHEN** все обязательные jobs успешны

**THEN** JSON MUST содержать `state: "success"`, полный список jobs и процесс
MUST завершиться кодом `0`.

#### Scenario: Ошибка входных данных

**WHEN** конфиг или аргументы некорректны

**THEN** процесс MUST завершиться кодом `2` и выдать `state: "error"`.

### Requirement: ci-watcher-redaction-and-logs

GitHub token MUST NOT попадать в отчёт, stdout/stderr, логи или имена файлов;
Authorization header MUST NOT логироваться. Логи jobs MAY скачиваться только в
явно заданный `logs_dir` и только для не-успешных jobs; без `logs_dir` логи
MUST NOT скачиваться.

#### Scenario: Токен в окружении или credential helper

**WHEN** watcher получает token из `GH_TOKEN`/`GITHUB_TOKEN` или
`git credential fill` и выполняет запросы/пишет отчёт

**THEN** ни один сохранённый отчёт, лог или вывод MUST NOT содержать значение
токена или Authorization header.

#### Scenario: Загрузка логов

**WHEN** есть failed jobs и задан `logs_dir`

**THEN** watcher MUST скачать логи только не-успешных jobs в `logs_dir` и MUST
NOT загружать логи успешных jobs.

#### Scenario: `logs_dir` не задан

**WHEN** есть failed jobs и `logs_dir` пуст

**THEN** watcher MUST NOT скачивать логи и ограничиться ссылками/сообщениями в
отчёте.

### Requirement: ci-watcher-idempotency-and-no-side-effects

Повторный запуск watcher для того же workflow/SHA/event MUST читать
существующий завершённый run и выдавать эквивалентный результат, не создавая
новый CI. Watcher MUST NOT редактировать репозиторий, не делать merge и не
создавать/перезапускать runs.

#### Scenario: Повторное чтение завершённого run

**WHEN** watcher запущен повторно для уже завершённого run

**THEN** он MUST вернуть тот же терминальный state/отчёт и MUST NOT создавать
новый run.

#### Scenario: Watcher не делает merge и не меняет файлы

**WHEN** watcher завершился с `success` или любым другим состоянием

**THEN** tracked-файлы репозитория MUST остаться без изменений, а merge MUST NOT
выполняться.

### Requirement: ci-watcher-hook-posix

Git hook watcher'а MUST быть POSIX `sh`-скриптом, работающим в Unix и Git for
Windows, MUST поддерживать отключение через `GROUNDWORK_CI_WATCH=never` и
некорректное значение переменной MUST давать ошибку. Hook MUST запускать
`groundwork-ci-watch` в фоне, не блокировать `git push`, писать отчёты в
`report_dir` из конфига и MUST NOT использовать PowerShell.

#### Scenario: Отключение через переменную окружения

**WHEN** `GROUNDWORK_CI_WATCH=never` передана при `git push`

**THEN** hook MUST не запускать watcher и завершиться без ошибки.

#### Scenario: Некорректное значение переменной

**WHEN** `GROUNDWORK_CI_WATCH` имеет значение, отличное от `auto`, `always`
или `never`

**THEN** hook MUST сообщить об ошибке и завершиться с кодом `2`.

#### Scenario: Push через Git for Windows

**WHEN** `git push` выполняется в Windows с Git for Windows

**THEN** hook MUST исполниться через POSIX `sh`/Git for Windows без
`pwsh`/`powershell` и запустить фоновый watcher.

#### Scenario: Нет открытого PR

**WHEN** hook запущен для ветки без открытого PR или без настроенного remote

**THEN** hook MUST не блокировать push и оставить понятное сообщение/лог.

### Requirement: ci-watcher-agent-command-rule

Markdown skill/команда watcher'а MUST инструктировать агента запускать
синхронный watcher перед заявлениями о CI success и перед merge/delivery
acceptance/release, если решение зависит от CI, и дожидаться терминального
состояния. Ручной снимок GitHub API или проверка одного job MUST NOT заменять
watcher. Ни команда, ни skill MUST NOT выполнять merge.

#### Scenario: Агент заявляет о CI success

**WHEN** агент собирается заявить, что CI успешен, или выполнить merge/release

**THEN** он MUST запустить `groundwork-ci-watch` с параметрами/конфигом и
дождаться терминального `success` или явного `failure`/`cancelled`/`timeout`/
`error`

**AND** MUST NOT считать ручной API-запрос или один job доказательством CI
success.

#### Scenario: Watcher вернул failure

**WHEN** синхронный watcher вернул `failure`

**THEN** агент MUST использовать отчёт/ссылки/логи failed jobs для диагностики
и MUST NOT выполнять merge до устранения failure и повторной проверки.

### Requirement: ci-watcher-groundwork-default-config

В репозитории `groundwork` MUST быть проектный конфиг watcher'а,
воспроизводящий `.github/workflows/verify.yml`: workflow `verify`, jobs
`gofmt`, `build, vet, test`, `self-check` и все 6 cross-compile целей
(`linux/amd64`, `linux/arm64`, `windows/amd64`, `windows/arm64`,
`darwin/amd64`, `darwin/arm64`). Этот конфиг MUST быть проектными данными и
MUST NOT быть зашит в бинарник.

#### Scenario: Конфиг groundwork соответствует workflow

**WHEN** watcher запускается для `groundwork` с проектным конфигом

**THEN** он MUST ожидать `verify` и полный список обязательных jobs, включая
все 6 целей cross-compile

**AND** при изменении workflow/списка jobs конфиг MUST обновляться как данные
без изменения кода watcher.
