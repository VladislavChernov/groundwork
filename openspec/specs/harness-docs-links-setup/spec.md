# Спецификация: harness-docs-links-setup

## Purpose

Спецификация фиксирует контракт модуля настройки `docs.links` в составе harness: содержимое Markdown-скилла и шаблона `profile.json`, обнаружение и генерацию профиля, запуск и итерации, интеграцию с CI и отсутствие отдельного Go-конфигуратора или CLI.

## Requirements

### Requirement: docs-links-setup-module-content

Модуль `docs-links` в каталоге частей harness MUST состоять из
Markdown-скилла/инструкции для агента и шаблона `profile.json`. Отдельного
Go-конфигуратора, нового CLI или отдельного исполняемого файла для настройки
`docs.links` MUST NOT быть.

#### Scenario: Модуль установлен bootstrap

**WHEN** человек выбирает часть `docs-links`

**THEN** bootstrap MUST установить Markdown-инструкцию/скилл и шаблон профиля

**AND** MUST NOT устанавливать дополнительный бинарник настройщика.

#### Scenario: Checks core не зависит от setup-скилла

**WHEN** модуль `docs-links` не установлен или удалён

**THEN** `groundwork docs.links` MUST продолжать работать по своему
каноническому контракту без изменений.

### Requirement: docs-links-setup-discovery

По инструкции модуля агент MUST сканировать `docs/` и `.md`-файлы проекта,
находить повторяющиеся формы внутренних ссылок и файлы-реестры/каталоги,
которые могут быть target catalogs, и показывать человеку найденные семейства
с подтверждающими примерами. Примеры видов ссылок (`ADR-NNN`, `§N`, пути,
идентификаторы) MUST NOT быть зашитым закрытым списком; неуверенные формы
MUST оставаться `unknown`/`ambiguous`.

#### Scenario: Найдены семейства и реестры

**WHEN** агент исследует документацию проекта с повторяющимися внутренними
ссылками и файлами-реестрами

**THEN** он MUST показать человеку каждое найденное семейство: примеры
`path:line`, наблюдаемый синтаксис, предполагаемый реестр/каталог и
классификацию `observed`/`inferred`/`unknown`

**AND** MUST NOT выдавать неподтверждённый синтаксис или реестр за
установленный факт.

#### Scenario: Двусмысленные данные

**WHEN** форма ссылки или реестр неоднозначны либо не подтверждаются файлами

**THEN** агент MUST пометить их как `unknown`/`ambiguous` и MUST NOT придумывать
шаблон или каталог.

#### Scenario: Нет подходящих семейств

**WHEN** в проекте не найдено ссылок, подходящих под профиль

**THEN** агент MUST сообщить об этом человеку и MUST NOT создавать фиктивный
профиль с выдуманными семействами.

### Requirement: docs-links-setup-profile-generation

Агент MUST предлагать сгенерировать черновой `profile.json`, соответствующий
`groundwork-profile-v1` и `docs/profile-schema.md`, со статусом `draft` и
`approval: null`, и записывать его только после согласия человека. Агент MUST
NOT устанавливать статус `approved`, создавать approval-запись или
самостоятельно одобрять профиль.

#### Scenario: Человек согласен на черновик

**WHEN** человек подтверждает предложенный набор семейств и запись профиля

**THEN** агент MUST записать `profile.json` со статусом `draft`, корректными
`metadata`, `root`, `source_scope` и объявленными семействами

**AND** MUST NOT заполнять `approval` от своего имени.

#### Scenario: Существующий файл профиля

**WHEN** файл профиля уже существует

**THEN** агент MUST показать diff/конфликт и MUST NOT перезаписывать файл
молча.

#### Scenario: Агент пытается одобрить профиль

**WHEN** для проверки требуется одобренный профиль

**THEN** агент MUST объяснить человеку, что одобрение и approval-запись вносит
человек после проверки scope/families, и MUST NOT подменять его.

### Requirement: docs-links-setup-run-and-iterate

Агент MUST запускать `groundwork docs.links --profile <path>` как отдельный
процесс shell-командой и объяснять человеку результат: `profile_not_approved`
до одобрения, первые `unscanned_reference`, `unresolved_reference`,
`ambiguous_reference`, ошибки области/реестров и изменившиеся approval
bindings. Агент MUST NOT скрывать findings и MUST NOT заявлять clean без
фактического успешного запуска.

#### Scenario: Черновик до одобрения

**WHEN** агент запускает `groundwork docs.links` с черновым профилем

**THEN** он MUST ожидать и объяснить `profile_not_approved` (exit `2`) и
отсутствие сканирования как штатное поведение approval-контракта.

#### Scenario: Первые `unscanned_reference`

**WHEN** после одобренного запуска результат содержит
`unscanned_reference` с причиной `family_unconfigured` или `family_disabled`

**THEN** агент MUST объяснить причину и предложить конкретное действие:
настроить каталог/разрешение с повторным approval либо оставить семейство
`detection_only`/`disabled`, не скрывая findings.

#### Scenario: Findings в результате

**WHEN** `groundwork docs.links` возвращает exit `1` с
`unresolved_reference`/`ambiguous_reference`

**THEN** агент MUST показать конкретные находки и MUST NOT заявлять clean

**AND** MUST NOT править исходные документы или expected-файлы без явного
запроса человека.

### Requirement: docs-links-setup-ci-integration

Добавление шага `groundwork docs.links` в CI проекта MUST выполняться только с
согласия человека и без молчаливой перезаписи существующих CI-файлов.

#### Scenario: Человек согласен добавить CI-шаг

**WHEN** профиль одобрен человеком и человек просит добавить проверку в CI

**THEN** агент MUST добавить шаг запуска `groundwork docs.links` с выбранным
профилем в CI-конфигурацию проекта (для GitHub Actions — в workflow проекта)

**AND** при существующем конфликтующем workflow/шаге MUST показать diff и
спросить способ разрешения.

#### Scenario: Человек не согласен

**WHEN** человек не просит добавлять CI-шаг

**THEN** агент MUST NOT изменять CI-файлы проекта.
