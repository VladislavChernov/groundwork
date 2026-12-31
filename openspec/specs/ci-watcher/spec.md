# Спецификация: ci-watcher

## Purpose

Спецификация фиксирует контракт модуля `ci-watcher`: наблюдение за GitHub Actions run по workflow, SHA и событию, оценку required jobs, стабильный JSON-отчёт, коды завершения, редактирование логов, POSIX hook и отсутствие побочных эффектов.

## Requirements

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

Watcher MUST находить GitHub Actions run по точному совпадению имени workflow, `head_sha` = переданному SHA и выбранному `event` (по умолчанию `pull_request`) с ограниченным discovery-таймаутом и polling; run разных событий MUST NOT смешиваться, при нескольких совпадающих run выбор MUST быть детерминированным (самый новый по времени создания, при равенстве — по `run_id`), а истечение таймаута без run MUST давать `timeout`, а не success.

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

### Requirement: ci-watcher-run-pagination

Поиск MUST проходить страницы ответа, пока не получены все результаты по `total_count`, не получена пустая страница или не достигнут предел в 1000 результатов для фильтров `event` и `head_sha`; если на первой странице нет подходящего run, поиск MUST NOT считаться исчерпанным, пока остаются страницы, а превышение предела без исчерпания ответа MUST давать явную ошибку, а не неполный результат.

#### Scenario: Run находится на следующей странице

**WHEN** подходящий run отсутствует на первой странице ответа GitHub, но
присутствует на последующей странице в пределах 1000 результатов

**THEN** watcher MUST загрузить эту страницу и рассматривать run наравне с
остальными совпадающими результатами

#### Scenario: Пагинация исчерпана или достигла предела

**WHEN** GitHub возвращает пустую страницу или собраны все записи по
`total_count`

**THEN** watcher MUST завершить пагинацию без дополнительных запросов

**WHEN** после десяти страниц по 100 записей API сообщает, что результаты ещё
остались

**THEN** watcher MUST вернуть явную ошибку API discovery и MUST NOT выдавать
неполный список как завершённый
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

### Requirement: ci-watcher-report-schema

Watcher MUST выдавать стабильный machine-readable JSON-отчёт схемы `groundwork-ci-watch-report-v1` с `provider`, `state`, `repository`, `pull_request`, `branch`, `sha`, `workflow`, `event`, `run_id`, `run_url`, `jobs`, `message`; каждый job MUST иметь `name`, `status`, `conclusion`, `url`, `log_url`, `job_id` и `steps` с `number`, `name`, `status`, `conclusion`, порядок jobs MUST соответствовать `required_jobs`, а одинаковые входы MUST давать эквивалентный отчёт.

#### Scenario: Отчёт при failure

**WHEN** один из обязательных jobs завершился с `conclusion: failure`

**THEN** JSON MUST содержать `state: "failure"`, записи всех обязательных jobs
в порядке конфига, ссылки и сообщение для failed job, а процесс MUST
завершиться кодом `1`.

#### Scenario: Отчёт при success

**WHEN** все обязательные jobs успешны

**THEN** JSON MUST содержать `state: "success"`, полный список jobs и процесс
MUST завершиться кодом `0`.

### Requirement: ci-watcher-report-exit-codes

Процесс MUST завершаться с кодом `0` при `state: success`, кодом `1` при `failure`/`cancelled`/`timeout` и кодом `2` при `error`; при некорректном конфиге или аргументах процесс MUST завершиться кодом `2` и выдать `state: error`.

#### Scenario: Ошибка входных данных

**WHEN** конфиг или аргументы некорректны

**THEN** процесс MUST завершиться кодом `2` и выдать `state: "error"`.
### Requirement: ci-watcher-redaction

GitHub token MUST NOT попадать в отчёт, stdout/stderr, логи или имена файлов; Authorization header MUST NOT логироваться.

#### Scenario: Токен в окружении или credential helper

**WHEN** watcher получает token из `GH_TOKEN`/`GITHUB_TOKEN` или
`git credential fill` и выполняет запросы/пишет отчёт

**THEN** ни один сохранённый отчёт, лог или вывод MUST NOT содержать значение
токена или Authorization header.

### Requirement: ci-watcher-log-download-policy

Логи MAY скачиваться только в явно заданный `logs_dir`; без `logs_dir` логи MUST NOT скачиваться. Автоматически при непустом `logs_dir` скачиваются только отдельные шаги с conclusion `failure` или `timed_out` из неуспешных required jobs; успешные шаги и полный лог job автоматически MUST NOT загружаться. Явный повторяемый `--step-log <job-id>:<step-number>` MAY добавить выбранный шаг, включая успешный, но MUST NOT включать загрузку полного лога job.

#### Scenario: Загрузка логов

**WHEN** есть failed jobs и задан `logs_dir`

**THEN** watcher MUST скачать в `logs_dir` только логи шагов с conclusion
`failure` или `timed_out`, не запрашивая полный лог job и логи успешных шагов
без явного `--step-log`.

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

### Requirement: ci-watcher-failed-step-logs

При непустом `logs_dir` watcher MUST загружать только отдельные шаги с
conclusion `failure` или `timed_out` из неуспешных required jobs через endpoint
логов шага. Он MUST NOT автоматически загружать успешные шаги или полный лог
job. Если `logs_dir` пуст, логи MUST NOT скачиваться. Для каждой required job
JSON-отчёт MUST дополнительно предоставлять `job_id` и метаданные всех шагов:
`number`, `name`, `status`, `conclusion`.

#### Scenario: Автоматически загружаются только упавшие шаги

**WHEN** required job завершилась неуспешно, `logs_dir` задан, и её steps
содержат `failure`, `timed_out` и `success`

**THEN** watcher MUST скачать логи только `failure`/`timed_out` steps и MUST
NOT запрашивать успешный step или полный job log

**AND** JSON-отчёт MUST содержать `job_id` и метаданные всех steps для
последующего выбора.

#### Scenario: Без каталога логов

**WHEN** `logs_dir` пуст и `--step-log` не передан

**THEN** watcher MUST NOT скачивать логи и MUST вернуть сведения о job/steps в
отчёте без содержимого логов.

### Requirement: ci-watcher-selective-step-logs

Повторяемый `--step-log <job-id>:<step-number>` MUST добавлять только явно
выбранные шаги required jobs выбранного run, в том числе успешные шаги и шаги
успешной job. Дубликаты MUST NOT приводить к повторному запросу. Неверный
формат, отсутствующие job/step или отсутствие непустого `logs_dir` MUST давать
понятную ошибку ввода с кодом `2` без скачивания логов.

#### Scenario: Модель явно просит дополнительный шаг

**WHEN** агент прочитал первый отчёт и повторно запускает watcher с
`--step-log <job-id>:<step-number>` для шага required job выбранного run

**THEN** watcher MUST добавить лог только этого указанного шага, помимо
автоматических failed/timed_out steps

**AND** MUST NOT скачивать другие успешные шаги или полный job log.

#### Scenario: Повторный selector не скачивает шаг второй раз

**WHEN** один и тот же `--step-log <job-id>:<step-number>` передан дважды

**THEN** watcher MUST запросить лог этого шага не более одного раза

#### Scenario: Некорректный дополнительный шаг

**WHEN** передан неизвестный job/step, job не входит в `required_jobs`,
указан некорректный `--step-log` или флаг передан без `logs_dir`

**THEN** watcher MUST вернуть явную ошибку ввода и exit code `2` без
скачивания другого набора логов.

### Requirement: ci-watcher-step-log-response-integrity

Тело отдельного step-log размером ровно 32 MiB MUST быть принято полностью.
Тело больше 32 MiB MUST быть отклонено с явной диагностикой; watcher MUST NOT
сохранять его частичное содержимое или указывать `log_url` на частичный
артефакт. Ошибка загрузки лога MUST NOT менять исходное CI-state. Ответы и
диагностика MUST NOT раскрывать токены.

#### Scenario: Step-log ровно на пределе

**WHEN** тело лога шага имеет размер ровно 32 MiB

**THEN** watcher MUST принять все байты и сохранить полный артефакт.

#### Scenario: Step-log превышает предел

**WHEN** тело выбранного шага больше 32 MiB

**THEN** watcher MUST отклонить его без частичного файла и MUST сообщить
причину, не подменяя CI-state.

### Requirement: ci-watcher-hook-report-persistence

В hook-режиме watcher MUST считать невозможность сохранить любой сформированный
отчёт ошибкой запуска: процесс MUST завершиться кодом `2` и вывести понятную
диагностику в stderr, даже если соответствующий CI run имеет состояние
`success`. Ошибка сохранения MUST NOT изменять факт успешного или неуспешного
завершения CI jobs. Нефатальные заметки, не связанные с ошибкой записи отчёта,
MUST NOT сами по себе менять exit code.

#### Scenario: Ошибка записи после успешного CI

**WHEN** CI run успешен, но watcher не может создать или заменить
соответствующий файл в `report_dir`

**THEN** hook-режим MUST завершиться кодом `2`

**AND** stderr MUST содержать диагностику ошибки сохранения отчёта

#### Scenario: Нефатальная заметка при отсутствии PR

**WHEN** для отправленной ветки нет открытого pull request и отчёт не
требуется

**THEN** watcher MAY вывести заметку и MUST NOT завершиться кодом `2` только
из-за этой заметки
