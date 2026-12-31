# Спецификация: self-check

## Purpose

Спецификация фиксирует контракт явной команды `groundwork self-check`: запуск только с указанным manifest, формат manifest и результата, сравнение ожиданий, стабильный JSON, детерминированность, изоляцию и интеграцию с CI.

## Requirements

### Requirement: self-check-explicit-invocation

Команда self-check MUST запускаться только явно с указанным manifest и MUST NOT
запускаться автоматически при обычном `docs.links` scan.

#### Scenario: Явный запуск self-check

**WHEN** пользователь запускает `groundwork self-check` с manifest

**THEN** команда MUST выполнить объявленные self-check cases

**AND** MUST оставить обычную команду `groundwork docs.links` без изменений.

#### Scenario: Manifest не указан

**WHEN** self-check запущен без обязательного manifest

**THEN** команда MUST вернуть ошибку входных данных и MUST NOT запускать cases.

### Requirement: self-check-manifest-contract

Manifest MUST быть отдельным machine-readable документом с версией формата и
списком cases. Каждый case MUST иметь уникальный identifier, root-relative paths,
ожидаемый exit code и ожидаемый result/status contract.

#### Scenario: Валидный case

**WHEN** manifest содержит существующий profile, fixture context и expected result

**THEN** validator MUST принять case до запуска pipeline.

#### Scenario: Невалидный manifest

**WHEN** manifest содержит дублирующий ID, абсолютный/внешний path или отсутствующий
input

**THEN** self-check MUST завершиться failure до выполнения case и MUST сообщить
стабильную диагностику.

### Requirement: self-check-result-comparison

Self-check MUST сравнивать ожидаемый exit/status и контрактные result fields, не
изменяя пользовательскую `docs.links` result schema.

#### Scenario: Все cases совпали

**WHEN** каждый case возвращает ожидаемые exit/status/findings/summary и
зарегистрированные reference expectations

**THEN** self-check MUST завершиться кодом `0`.

#### Scenario: Case не совпал

**WHEN** фактический result или exit code отличается от expected

**THEN** self-check MUST завершиться ненулевым кодом, назвать case и показать
детерминированное различие, не исправляя expected files.

### Requirement: self-check-json-result

Self-check MUST выдавать отдельный стабильный JSON-результат в stdout. Этот
результат MUST описывать status, cases, failing cases и diagnostics, но MUST NOT
изменять result schema пользовательской команды `docs.links`.

#### Scenario: Self-check result is machine-readable

**WHEN** self-check завершается после выполнения manifest

**THEN** stdout MUST содержать валидный JSON с детерминированным порядком cases
и diagnostics

**AND** каждый case MUST содержать identifier, expected outcome, actual outcome и
status.

#### Scenario: Human-readable diagnostics

**WHEN** self-check сообщает mismatch

**THEN** stderr MAY содержать краткое описание для человека

**AND** machine-readable result MUST оставаться доступным в stdout.

### Requirement: self-check-deterministic-and-isolated

Self-check MUST выполнять cases детерминированно и MUST NOT записывать в profile,
fixture или tracked repository files.

#### Scenario: Повторный запуск

**WHEN** manifest, profile и fixture inputs не изменились

**THEN** порядок cases и diagnostics MUST быть эквивалентным между запусками.

#### Scenario: Попытка исправления

**WHEN** фактический result отличается от expected

**THEN** self-check MUST сообщить failure и MUST NOT переписывать expected JSON,
profile или исходные документы.

### Requirement: self-check-ci-integration

CI MUST запускать repository-owned self-check manifest и MUST считать mismatch,
invalid manifest или missing input failure соответствующего job.

#### Scenario: Self-check проходит в CI

**WHEN** все cases дают ожидаемый результат

**THEN** self-check job MUST завершиться успешно и быть видимым в CI evidence.

#### Scenario: Self-check ломается

**WHEN** deliberately broken case или изменение contract вызывает mismatch

**THEN** self-check job MUST завершиться failure и MUST сообщить failing case.
