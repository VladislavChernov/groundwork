# Задачи: выборочные логи шагов и сохранение отчётов

Незавершённые пункты остаются `[ ]`; `[x]` ставится только после выполненной и проверенной работы.

## Контракт

- [x] 1. Сверить OpenSpec-процесс, активные bundles, контракты ci-watcher и исходный статус ветки `review`.
- [x] 2. Получить явное принятие обновлённого контракта до тестов и реализации.

Точка остановки: до реализации регрессионные тесты воспроизвели загрузку полного job log и отсутствие диагностики на oversized step log. Реализация и регрессионные тесты ниже выполнены; сведения о прогонах и оставшейся CI-проверке указаны в разделах проверки и поставки.

## Регрессионные тесты и исправления — после принятия

- [x] 3. Добавить тесты report metadata (`job_id`, все steps) и автоматической загрузки только `failure`/`timed_out` step logs; проверить, что полный job-log endpoint не вызывается.
- [x] 4. Добавить тест повторного выборочного запроса `--step-log` для конкретного шага, включая успешный step; проверить дедупликацию, отсутствующие job/step и запрет без `logs_dir`.
- [x] 5. Проверить предел step-log: ровно 32 MiB целиком; 32 MiB + 1 байт отклоняется без частичного файла/ссылки и без смены CI-state.
- [x] 6. Добавить тест hook-режима: при успешном CI и невозможности записать report процесс возвращает код `2` и выводит диагностику; нефатальная заметка об отсутствии PR сама по себе exit code не меняет.
- [x] 7. Реализовать только одобренные сценарии в `internal/ciwatch`, CLI help и агентской инструкции watcher skill.

## Проверка и поставка

- [x] 8. Проверки: `go test ./...`, `go vet ./...`, gofmt, `git diff --check`; строгая `openspec validate fix-ciwatch-response-and-report-persistence --strict` и `go run ./tools/harness-validate --ci-watch-config .groundwork/ci-watch.json --root .` прошли.
- [x] 9. Проверить diff относительно исходного `HEAD`; подтверждено, что два ранее незакоммиченных bundles не изменены и не включаются в эту задачу.
- [x] 10. Закоммитить и отправить реализацию в `review` (`a0a6a2402e4492e2b76a8d5574d7f6b69afc1af5`). Первый CI run выявил рассинхронизацию зеркал инструкции в `.opencode/`.
- [x] 11. Синхронизировать `.opencode/commands/ci-watch.md` и `.opencode/skills/ci-watcher/SKILL.md`; `sh scripts/check-harness-sync.sh`, `sh scripts/check-no-powershell.sh`, `git diff --check` и строгая проверка OpenSpec прошли.
- [x] 12. Закоммитить и отправить исправление зеркал в `review` (`b257239d0b63d06f7a1eaac343aad52cf1fb2ac1`). Попытка watcher для `a0a6a2402e4492e2b76a8d5574d7f6b69afc1af5` завершилась `StateError` до запроса GitHub: `git credential fill failed`; список сохранённых секретов пуст. Для нового SHA доступен GitHub Actions run `51986341174`; на момент проверки jobs ещё выполнялись, поэтому терминальный CI-результат не заявлен.
- [x] 13. Дождаться терминального состояния GitHub Actions: run `51986341174` для `b257239d0b63d06f7a1eaac343aad52cf1fb2ac1` завершился успешно; run `51986542421` для актуального `43ad770c9c90a7c37a09d8c2c1abd00e670fc6de` также завершился успешно — все jobs, включая build/vet/test, release verification и bootstrap Linux/Windows/macOS, прошли. Штатный watcher локально недоступен без GitHub credentials; статус проверен через GitHub Actions. 2026-12-27 в интеграционном PR #50, head `690551097ab1ed57f80d8c5bc886a88f81538130`, run `52095460358`: все 14 обязательных jobs `completed`/`success`; синхронный watcher — `state: success`, exit `0`.
- [x] 14. Получить отдельную финальную приёмку поставки; до неё не менять каноническую спеку и не архивировать активный bundle.
  Evidence: implementation review 2026-12-27 — `APPROVE-WITH-NITS`, блокеров нет; CI PR #50, run `52101749671` (head `a361ddf08a64607dfe4fd71bcf5289606cfed3d8`): все 14 обязательных jobs `success`, watcher — `state: success`, exit `0`. Финальная приёмка поставки получена 2026-12-27 формулировкой «Принимаю поставку»; delta сведена в каноническую `openspec/specs/ci-watcher/spec.md`; bundle перенесён в `openspec/changes/archive/2026-12-27-fix-ciwatch-response-and-report-persistence/`.
