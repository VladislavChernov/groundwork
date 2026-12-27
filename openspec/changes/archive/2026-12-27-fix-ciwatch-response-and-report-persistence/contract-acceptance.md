# Принятие OpenSpec-контракта

Статус: принят пользователем до начала реализации.

Контракт: сначала загружать логи только шагов `failure`/`timed_out`; дополнительные шаги получать только по явному запросу `--step-log <job-id>:<step-number>`. Полные логи job не загружать. Дополнительно сохранить ограничение 32 MiB без частичных файлов и ошибочный exit code `2` при ошибке записи hook-отчёта.

Решение зафиксировано по ответу пользователя на карточку принятия в этом чате.

Финальная приёмка поставки получена 2026-12-27 после зелёного CI PR #50 (head `a361ddf08a64607dfe4fd71bcf5289606cfed3d8`, run `52101749671`, все 14 обязательных jobs `success`, watcher — `state: success`, exit `0`) и implementation review (`APPROVE-WITH-NITS`, блокеров нет): пользователь выбрал «Принимаю поставку». Delta сведена в [`openspec/specs/ci-watcher/spec.md`](../../../specs/ci-watcher/spec.md); bundle перенесён в [`openspec/changes/archive/2026-12-27-fix-ciwatch-response-and-report-persistence/`](proposal.md).
