# Delta: настраиваемые границы токенов и ASCII case folding

## MODIFIED Requirements

### Requirement: template-v1-reference-syntax

`syntax.pattern.expression` MUST объявлять синтаксис ссылок в нотации
`template-v1`: литеральный текст и placeholders `{token}`. Поддерживаемые
tokens остаются `digits` (`[0-9]+`), `slug`
(`[a-z0-9]+(?:-[a-z0-9]+)*`), `word` (`[A-Za-z0-9_]+`), `alnum`
(`[A-Za-z0-9]+`) и `hex` (`[0-9A-Fa-f]+`). Token
`captures.reference_value` MUST встречаться ровно один раз; его захваченные байты
остаются reference value. Опциональные `boundary` и `case_folding` MUST влиять
только на detection и MUST NOT менять extraction или resolution.

#### Scenario: Поддерживаемые tokens и extraction

**WHEN** expression использует поддерживаемый token, а
`captures.reference_value` называет его ровно один раз

**THEN** detector MUST возвращать полный match как `reference.raw`

**AND** extraction MUST возвращать capture названного token.

#### Scenario: Некорректная грамматика template

**WHEN** expression пуст, не содержит placeholder, использует неизвестный token,
незакрытый/пустой placeholder, соседние placeholders, лишнюю закрывающую скобку
либо reference token отсутствует или повторяется

**THEN** компиляция MUST вернуть `invalid_profile`, а scan MUST NOT начинаться.

#### Scenario: Построчный matching

**WHEN** source содержит несколько matches expression

**THEN** detector MUST находить все непересекающиеся matches в каждой строке

**AND** matches MUST NOT пересекать границы строк, а завершающий `\r` MUST
игнорироваться.

#### Scenario: Прежнее поведение по умолчанию

**WHEN** `boundary` и `case_folding` отсутствуют или `boundary` — пустой объект
(включая отсутствующую или пустую сторону)

**THEN** detector MUST сохранять прежнее matching behavior и output

**AND** loader MUST NOT добавлять default fields в authored profile JSON или
approval bindings.

#### Scenario: ASCII-границы токена

**WHEN** сторона `boundary` объявляет `kind: "word"`

**THEN** detector MUST отклонить match, если соседний байт с этой стороны входит
в ASCII `[A-Za-z0-9_]`

**AND** начало и конец строки MUST удовлетворять границе

**AND** отклонённый match MUST NOT считаться reference или влиять на findings,
counters, status либо exit code.

#### Scenario: Настраиваемые boundary-символы

**WHEN** сторона объявляет `chars`

**THEN** перечисленные печатные ASCII-символы MUST добавляться к boundary-классу
этой стороны

**AND** `kind: "word"` MUST объединять их с `[A-Za-z0-9_]`, а `kind: "none"`
MUST использовать только перечисленные символы.

Отсутствующий `kind` MUST трактоваться как `"none"`; отсутствующая сторона и
пустой объект стороны MUST не задавать границу. Каждая сторона MAY объявить не
более 32 уникальных печатных ASCII-символов (`0x20`–`0x7E`).

#### Scenario: Некорректное объявление boundary

**WHEN** `boundary` или сторона имеют неверный тип, содержат неизвестный member,
неизвестный kind, повтор символа, непечатный/не-ASCII символ либо более 32
символов

**THEN** preflight MUST вернуть `invalid_profile` с exit code `2`

**AND** source scanning MUST NOT начинаться.

#### Scenario: ASCII case folding при detection

`case_folding` MUST быть опциональной строкой со значениями `"none"` и `"ascii"`;
значение по умолчанию — `"none"`.

**WHEN** `case_folding` равен `"ascii"`

**THEN** ASCII-буквы-литералы expression MUST сопоставляться в обоих ASCII-регистрах

**AND** `{slug}` MUST допускать заглавные ASCII-буквы

**AND** detector MUST сохранять исходный `raw` match и captured value

**AND** Unicode case folding MUST NOT применяться.

#### Scenario: Case folding не меняет exact resolution

**WHEN** folded match захватывает значение, регистр которого отличается от ID в
каталоге

**THEN** resolution MUST продолжать точное сравнение captured value

**AND** reference MUST оставаться unresolved, если точное значение отсутствует.

#### Scenario: Некорректное объявление case folding

**WHEN** `case_folding` не является строкой со значением `"none"` или `"ascii"`

**THEN** preflight MUST вернуть `invalid_profile` с exit code `2`

**AND** source scanning MUST NOT начинаться.

## ADDED Requirements

### Requirement: token-boundary-mode-independent-detection

Boundary filtering и case folding MUST применяться syntax detector до обработки
family mode.

#### Scenario: Настройки detection для всех family modes

**WHEN** profile использует boundary или ASCII folding в enabled, disabled либо
detection-only families

**THEN** matching MUST применять объявленные detection settings в каждом mode

**AND** отклонённые matches MUST NOT создавать `unscanned_reference` findings
для disabled или detection-only families.

### Requirement: token-detection-settings-require-approval

`boundary` и `case_folding` MUST быть scan-affecting authored syntax fields.

#### Scenario: В существующем профиле настроек нет

**WHEN** profile не содержит обе настройки

**THEN** прежний family approval binding MUST оставаться неизменным.

#### Scenario: Настройка detection изменена без reapproval

**WHEN** любая настройка добавлена или изменена без обновления approval binding

**THEN** preflight MUST вернуть `profile_approval_stale` с exit code `2`

**AND** scanning MUST NOT начинаться.

#### Scenario: Настройка detection повторно утверждена

**WHEN** человек утверждает profile с актуальными syntax и bindings

**THEN** scanning MUST применять boundary/case-folding configuration, а
resolution MUST оставаться неизменным.
