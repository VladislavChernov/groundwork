# Delta: ci-watcher

## ADDED Requirements

### Requirement: ci-watcher-failed-step-logs

При непустом `logs_dir` watcher MUST загружать только отдельные шаги с conclusion `failure` или `timed_out` из неуспешных required jobs через endpoint логов шага. Он MUST NOT автоматически загружать успешные шаги или полный лог job. Если `logs_dir` пуст, логи MUST NOT скачиваться. Для каждой required job JSON-отчёт MUST дополнительно предоставлять `job_id` и метаданные всех шагов: `number`, `name`, `status`, `conclusion`.

#### Scenario: Автоматически загружаются только упавшие шаги

**WHEN** required job завершилась неуспешно, `logs_dir` задан, и её steps содержат `failure`, `timed_out` и `success`

**THEN** watcher MUST скачать логи только `failure`/`timed_out` steps и MUST NOT запрашивать успешный step или полный job log

**AND** JSON-отчёт MUST содержать `job_id` и метаданные всех steps для последующего выбора.

#### Scenario: Без каталога логов

**WHEN** `logs_dir` пуст и `--step-log` не передан

**THEN** watcher MUST NOT скачивать логи и MUST вернуть сведения о job/steps в отчёте без содержимого логов.

### Requirement: ci-watcher-selective-step-logs

Повторяемый `--step-log <job-id>:<step-number>` MUST добавлять только явно выбранные шаги required jobs выбранного run, в том числе успешные шаги и шаги успешной job. Дубликаты MUST NOT приводить к повторному запросу. Неверный формат, отсутствующие job/step или отсутствие непустого `logs_dir` MUST давать понятную ошибку ввода с кодом `2` без скачивания логов.

#### Scenario: Модель явно просит дополнительный шаг

**WHEN** агент прочитал первый отчёт и повторно запускает watcher с `--step-log <job-id>:<step-number>` для шага required job выбранного run

**THEN** watcher MUST добавить лог только этого указанного шага, помимо автоматических failed/timed_out steps

**AND** MUST NOT скачивать другие успешные шаги или полный job log.

#### Scenario: Повторный selector не скачивает шаг второй раз

**WHEN** один и тот же `--step-log <job-id>:<step-number>` передан дважды

**THEN** watcher MUST запросить лог этого шага не более одного раза

#### Scenario: Некорректный дополнительный шаг

**WHEN** передан неизвестный job/step, job не входит в `required_jobs`, указан некорректный `--step-log` или флаг передан без `logs_dir`

**THEN** watcher MUST вернуть явную ошибку ввода и exit code `2` без скачивания другого набора логов.

### Requirement: ci-watcher-step-log-response-integrity

Тело отдельного step-log размером ровно 32 MiB MUST быть принято полностью. Тело больше 32 MiB MUST быть отклонено с явной диагностикой; watcher MUST NOT сохранять его частичное содержимое или указывать `log_url` на частичный артефакт. Ошибка загрузки лога MUST NOT менять исходное CI-state. Ответы и диагностика MUST NOT раскрывать токены.

#### Scenario: Step-log ровно на пределе

**WHEN** тело лога шага имеет размер ровно 32 MiB

**THEN** watcher MUST принять все байты и сохранить полный артефакт.

#### Scenario: Step-log превышает предел

**WHEN** тело выбранного шага больше 32 MiB

**THEN** watcher MUST отклонить его без частичного файла и MUST сообщить причину, не подменяя CI-state.

### Requirement: ci-watcher-hook-report-persistence

В hook-режиме watcher MUST считать невозможность сохранить любой сформированный отчёт ошибкой запуска: процесс MUST завершиться кодом `2` и вывести понятную диагностику в stderr, даже если соответствующий CI run имеет состояние `success`. Ошибка сохранения MUST NOT изменять факт успешного или неуспешного завершения CI jobs. Нефатальные заметки, не связанные с ошибкой записи отчёта, MUST NOT сами по себе менять exit code.

#### Scenario: Ошибка записи после успешного CI

**WHEN** CI run успешен, но watcher не может создать или заменить соответствующий файл в `report_dir`

**THEN** hook-режим MUST завершиться кодом `2`

**AND** stderr MUST содержать диагностику ошибки сохранения отчёта

#### Scenario: Нефатальная заметка при отсутствии PR

**WHEN** для отправленной ветки нет открытого pull request и отчёт не требуется

**THEN** watcher MAY вывести заметку и MUST NOT завершиться кодом `2` только из-за этой заметки
