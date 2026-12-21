# Delta spec: docs-links

## MODIFIED Requirements

### Requirement: docs-links-cli-contract

`groundwork` MUST предоставлять команду `docs.links`. Результат MUST
соответствовать `stable-json-result`, а код завершения — `exit-codes`.

#### Scenario: Успешный запуск

**WHEN** пользователь выполняет
`groundwork docs.links [--profile <path>] [--root <path>] [--output <path>]
[--pretty]`

**THEN** результат MUST записываться в формате JSON согласно контракту

**AND** код завершения MUST быть `0` для чистого результата, `1` при наличии
результатов и `2` при ошибке.

#### Scenario: Профиль по умолчанию

**WHEN** `--profile` не задан

**THEN** команда MUST использовать `.groundwork/profile.json` относительно
текущей директории

**AND** явно заданный `--profile` MUST иметь приоритет над этим значением

**AND** если файл по умолчанию не читается или невалиден, результат MUST
содержать соответствующую контрактную ошибку (`input_unreadable` или
`invalid_profile`) и код завершения `2`.

#### Scenario: Вывод результата

**WHEN** `--output` не задан

**THEN** компактный JSON с завершающим `\n` MUST записываться в стандартный вывод.

**WHEN** задан `--output`

**THEN** тот же JSON MUST записываться в файл

**AND** стандартный вывод MUST оставаться пустым.

**WHEN** задан `--pretty`

**THEN** JSON MUST форматироваться с отступом в два пробела.

#### Scenario: Приоритет корня

**WHEN** задан `--root`

**THEN** он MUST использоваться как корень запроса и иметь приоритет над
корнем из конфигурации и обнаружением.

Относительный `--root` MUST разрешаться относительно текущей директории,
выступающей контекстом запроса.

#### Scenario: Служебные команды

**WHEN** пользователь выполняет `groundwork version`

**THEN** версия MUST печататься в стандартный вывод, а код завершения MUST быть `0`.

**WHEN** пользователь выполняет `groundwork help` или
`groundwork docs.links --help`

**THEN** справка по использованию MUST печататься, а код завершения MUST быть `0`.
