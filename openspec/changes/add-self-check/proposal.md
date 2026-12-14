# Proposal: self-check для собственных профилей и фикстур

## Почему

`groundwork` уже имеет machine-checkable profiles и синтетические fixtures, но
сейчас их согласованность проверяется только набором внутренних тестов и ручным
осмотром. Изменение profile schema, result contract или fixture может оставить
example profile и ожидаемый JSON в рассогласованном состоянии.

Проекту нужен отдельный воспроизводимый self-check, который проверяет собственные
контрактные примеры в CI и отделён от пользовательского сканирования документации.

## Цель и гипотеза

Self-check должен обнаруживать рассогласование между example profile, fixture,
ожидаемым результатом и заявленным exit code до merge. Он не должен изменять
файлы, запускать пользовательский authoring workflow или становиться скрытым
автоматическим режимом `docs.links`.

Гипотеза: декларативный набор self-check cases с ожидаемыми результатами поймает
намеренно сломанное изменение fixture/profile и при этом не изменит поведение
обычной команды `groundwork docs.links`.

## Объём

- отдельный machine-readable self-check manifest для repository-owned cases;
- команда `groundwork self-check` с явным путём к manifest;
- проверка profiles, fixture inputs, expected JSON, exit codes и reference
  expectations;
- стабильный результат self-check и ненулевой exit code при рассогласовании;
- синтетический positive case и намеренно сломанный negative case;
- запуск self-check в GitHub Actions;
- документация для владельца профиля и автора fixture.

## Не входит

- автоматическое исправление профилей, документов или expected JSON;
- запуск self-check внутри каждого пользовательского `docs.links` scan;
- LLM, сетевые запросы, внешние репозитории и portability validation;
- проверка семантической правильности прозы;
- новый формат пользовательских profile bindings;
- замена существующих unit, manifest или CLI smoke-тестов;
- изменение текущего result schema `docs.links`.

## Проверка

До реализации bundle проходит документационное ревью. После реализации CI должен
пройти на положительных cases, а намеренно нарушенный expected value должен дать
детерминированное failure без изменения tracked files. Финальная приёмка требует
отдельного решения пользователя; после неё delta сводится с канонической spec.

## Предлагаемые решения открытых вопросов

- Self-check выдаёт стабильный machine-readable JSON в stdout; короткое
  человекочитаемое описание допускается в stderr. Это позволяет CI и будущему
  harness разбирать failure без scraping текста.
- Первый срез использует полные expected JSON для cases и optional
  `expected_references`; компактные assertions остаются последующим расширением.
- Первый manifest включает существующие repository-owned docs.links fixture cases,
  включая clean, findings и preflight/approval cases, но не внешние репозитории.
