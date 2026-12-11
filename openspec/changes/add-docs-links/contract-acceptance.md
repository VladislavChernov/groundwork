# Принятие документационного контракта: `docs.links`

**Дата:** 2026-12-10  
**Решение:** принято пользователем  
**Финальная приёмка реализации:** нет  
**Технологический стек:** Go; portable binary/archive

## Принятый контракт

Пользователь принял документационный контракт первого среза `docs.links`,
включая:

- отдельный machine-readable profile file;
- profile-defined reference families без встроенной Dz4/BR-N грамматики;
- deterministic profile validation до source scan;
- draft/approved profile boundary и обязательное human approval;
- `profile_approval_stale` при несовпадении версии, scope или family bindings;
- LLM-assisted authoring только как внешний draft/evidence workflow;
- JSON findings/errors и exit codes `0/1/2`;
- synthetic fixture как критерий первой поставки;
- отсутствие семантической проверки prose, URL, as-built refs и harness workflow.

## Граница решения

Это принятие поведения и границ. Отдельным решением пользователя выбран Go;
portable binary/archive — целевой способ поставки. Компиляция и verification
остаётся отдельным gate после написания кода и unit-тестов.

## Происхождение

`groundwork` зафиксирован как независимое развитие machine-checkable слоя,
выросшего из локального harness, применявшегося в OHW, и практик, полученных в
ходе выполнения всех ДЗ. Harness остаётся process/human-gates слоем и может быть
одним из потребителей `groundwork`, но не runtime-зависимостью core.
