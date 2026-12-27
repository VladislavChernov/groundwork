# Delta: agents-static

## ADDED Requirements

### Requirement: agents-static-symlink-boundary

Проверка `agents.static` MUST NOT читать `canonical_source` или targets через символические ссылки или по пути, содержащему символическую ссылку. Обращение к этим входам MUST оставаться внутри effective root даже при изменении пути между проверками компонентов и открытием. `references` MUST считаться существующими только если путь внутри effective root разрешается в обычный файл без symlink-компонентов; содержимое reference MUST NOT читаться.

#### Scenario: Symlink конечного входного файла

**WHEN** `canonical_source` или target является символической ссылкой

**THEN** соответствующий путь MUST получить `input_unreadable`, а содержимое ссылки MUST NOT использоваться в проверке

#### Scenario: Symlink в компоненте пути входа

**WHEN** путь к `canonical_source` или target проходит через символическую ссылку на каталог

**THEN** соответствующий путь MUST получить `input_unreadable`, а файл за symlink MUST NOT читаться

#### Scenario: Reference является symlink или проходит через symlink

**WHEN** путь из `references` является символической ссылкой, содержит symlink-компонент или указывает за effective root

**THEN** проверка MUST выдать `missing_reference` с объявленным root-relative `path`

**AND** MUST NOT читать содержимое целевого файла
