# Спецификация: harness-release

## Purpose

Спецификация фиксирует контракт релизной сборки harness: состав архивов и бинарных артефактов для поддерживаемых целей, каталог manifest с checksums, единую версию, транзакционную сборку и CI-проверку целостности.

## Requirements

### Requirement: release-archive-per-target

Для каждой из 6 целей (`linux/amd64`, `linux/arm64`, `windows/amd64`,
`windows/arm64`, `darwin/amd64`, `darwin/arm64`) релиз MUST содержать один
архив `groundwork-<version>-<os>-<arch>.tar.gz` (для Windows-целей — `.zip`).
В корне архива MUST лежать оба бинарника, `BOOTSTRAP.md`, каталог частей
`harness/` с `manifest.json`, `README.md`, `docs/` и `LICENSE.md`.

#### Scenario: Содержимое архива

**WHEN** пользователь распаковывает релизный архив для поддерживаемой цели

**THEN** в корне MUST находиться `BOOTSTRAP.md`, `groundwork` и
`groundwork-ci-watch` (на Windows — `groundwork.exe`,
`groundwork-ci-watch.exe`), `harness/manifest.json`, каталог частей,
`README.md`, `docs/` и `LICENSE.md`

**AND** Unix-бинарники MUST иметь исполняемый бит.

#### Scenario: Windows-архив

**WHEN** цель — `windows/amd64` или `windows/arm64`

**THEN** архив MUST быть `.zip` и содержать `.exe`-бинарники

**AND** инструкции/hooks MUST использовать POSIX `sh` из Git for Windows, а не
PowerShell.

#### Scenario: Неподдерживаемая цель

**WHEN** пользователь ищет архив для ОС/архитектуры вне 6 целей

**THEN** релиз MUST NOT содержать такой архив

**AND** документация MUST явно перечислять поддерживаемые цели.

### Requirement: release-binary-artifact-set

Релиз MUST поставлять ровно два бинарника на цель — `groundwork` и
`groundwork-ci-watch`; всего 12 бинарных артефактов до `SHA256SUMS`. Отдельного
бинарника `self-check`, Go-установщика и lifecycle-бинарников MUST NOT быть.
`groundwork` MUST сохранять подкоманды `docs.links`, `self-check`, `version`,
`help`.

#### Scenario: Состав бинарников

**WHEN** релиз собирается для всех 6 целей

**THEN** на каждую цель MUST быть собраны `groundwork` и
`groundwork-ci-watch` (с `.exe` на Windows), итого 12 бинарных артефактов до
`SHA256SUMS`

**AND** MUST NOT быть бинарников `groundwork-docs-links`,
`groundwork-self-check`, `groundwork-install`, `doctor`, `update` или
`uninstall`.

#### Scenario: `groundwork` без harness

**WHEN** `groundwork docs.links` запускается из распакованного архива без
установленного harness

**THEN** он MUST работать автономно по своему каноническому контракту.

#### Scenario: `groundwork-ci-watch` без bootstrap

**WHEN** `groundwork-ci-watch` запускается из распакованного архива без
установленного `BOOTSTRAP.md`

**THEN** он MUST работать по конфигу/аргументам без bootstrap-инструкции.

### Requirement: release-catalog-manifest-and-checksums

Релизный архив MUST содержать `harness/manifest.json` по схеме
`groundwork-harness-manifest-v1`, соответствующий фактическим файлам архива и
содержащий версию релиза/commit. Релиз MUST включать `SHA256SUMS`, покрывающий
все релизные ассеты (архивы и прочие публикуемые файлы).

#### Scenario: Манифест соответствует архиву

**WHEN** CI/проверка распаковывает архив

**THEN** `harness/manifest.json` MUST проходить валидацию путей, частей,
зависимостей и конфликтов

**AND** каждый перечисленный файл MUST существовать в архиве, а фактические
файлы частей MUST быть перечислены.

#### Scenario: Проверка контрольных сумм

**WHEN** публикуется релиз

**THEN** `SHA256SUMS` MUST содержать записи для всех релизных ассетов и
проверяться на соответствие фактическим файлам.

### Requirement: release-build-output-transaction

Сборка релиза MUST подготовить все целевые архивы и `SHA256SUMS` до изменения уже существующей поставки в `dist`. Ошибка подготовки MUST NOT удалять или менять предыдущие релизные файлы. Если публикация нового набора завершается ошибкой после начала замены файлов, сборщик MUST попытаться восстановить прежние архивы и checksum manifest. После успешной публикации в `dist` MUST остаться только шесть архивов текущей версии и `SHA256SUMS` для этих архивов.

#### Scenario: Ошибка до публикации

**WHEN** отсутствует или не может быть собран любой бинарник либо не удаётся подготовить архив/контрольные суммы

**THEN** сборка MUST завершиться ошибкой, а ранее существовавшие релизные архивы и `SHA256SUMS` MUST остаться неизменными

#### Scenario: Ошибка во время публикации

**WHEN** замена файлов в `dist` началась, но операция публикации завершается ошибкой

**THEN** сборщик MUST попытаться удалить частичный новый набор и восстановить ранее существовавшие архивы и `SHA256SUMS`

#### Scenario: Успешная публикация новой версии

**WHEN** сборка всех целевых архивов и их контрольных сумм завершилась и публикация успешна

**THEN** `dist` MUST содержать только шесть архивов текущей версии и manifest `SHA256SUMS` с шестью соответствующими записями

**AND** устаревшие архивы предыдущих версий MUST NOT оставаться в `dist`.

### Requirement: release-single-version

Версия релиза MUST быть единой для checks CLI `groundwork`, watcher
`groundwork-ci-watch`, harness-материалов и каталога частей. `groundwork
version` MUST сообщать версию релиза; `harness/manifest.json` MUST содержать ту
же версию.

#### Scenario: Версии согласованы

**WHEN** собран релиз версии `<version>`

**THEN** `groundwork version` MUST выводить `groundwork <version>`, а
`harness/manifest.json` MUST указывать ту же версию

**AND** git tag MUST соответствовать релизу (`v<version>`).

### Requirement: release-ci-build-and-matrix-verification

CI MUST собирать и проверять все 6 целей, выполнять форматирование, build, vet,
test, self-check, тесты watcher, валидацию `manifest.json`, сборку архивов,
распаковку артефактов и проверку bootstrap-пост-проверки в матрице ОС
(Linux/Windows/macOS), а также проверять отсутствие PowerShell-скриптов/hook и
работоспособность POSIX hooks через `sh` (включая Git for Windows).

#### Scenario: Все 6 целей собраны

**WHEN** CI workflow `verify` выполняется на изменении

**THEN** MUST существовать jobs/шаги для сборки `groundwork` и
`groundwork-ci-watch` под все 6 целей (`linux/amd64`, `linux/arm64`,
`windows/amd64`, `windows/arm64`, `darwin/amd64`, `darwin/arm64`).

#### Scenario: Установка из артефакта в CI-матрице

**WHEN** CI распаковывает собранный релизный архив в среде Linux, Windows и
macOS

**THEN** проверка MUST выполнить шаги bootstrap/пост-проверки из `BOOTSTRAP.md`
(выбор частей, dry-run/конфликты, установка, повторный запуск) и проверить
запуск `groundwork` без harness и `groundwork-ci-watch` без `BOOTSTRAP.md`.

#### Scenario: Отсутствие PowerShell

**WHEN** CI проверяет harness-скрипты и hooks

**THEN** проверка MUST убедиться, что ни один harness-скрипт/hook не требует
`pwsh`/`powershell`, а POSIX hooks исполняются через `sh`, включая Git for
Windows.

### Requirement: release-integrity-and-exclusions

Релизный архив MUST NOT содержать локальные отчёты, временные файлы, машинные
пути, `.git/ci-watch/`, `review/`, тестовые/учебные артефакты и локальные
заметки. Файлы harness MUST NOT содержать абсолютных машинных путей и
привязки к учебному контексту.

#### Scenario: Проверка состава пакета

**WHEN** релизный архив распакован и проверен

**THEN** в нём MUST отсутствовать `review/`, `.git/ci-watch/`, временные файлы
и локальные заметки

**AND** проверка текстов harness MUST не находить абсолютных путей вида
`D:\...`/`C:\...` и учебного контекста.

### Requirement: release-evidence-and-acceptance

Релиз MUST сопровождаться release record и evidence: состав архивов, версии,
`SHA256SUMS`, результаты CI-матрицы, проверка установки из артефакта и
отдельная delivery acceptance. Работа 1 и работа 2 MUST выпускаться одним
релизом после выполнения обеих.

#### Scenario: Финальная приёмка поставки

**WHEN** все задачи bundle выполнены и CI зелёный

**THEN** release record MUST фиксировать состав ассетов, хеши, ссылки на
успешные CI runs и результаты проверки установки

**AND** поставка MUST быть принята отдельным явным решением пользователя до
архивирования bundle/сведения delta в канонические specs.
