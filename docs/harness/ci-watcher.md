# Детерминированный watcher GitHub Actions

**Статус:** реализация первой версии добавлена в harness.

## Цель

После `git commit` и `git push` harness должен детерминированно найти CI для
конкретного commit SHA, дождаться обязательных jobs и передать агенту
структурированный результат. При ошибке агент получает логи только упавших
jobs, а не произвольный снимок GitHub Actions.

Watcher является процессным компонентом harness/OpenCode. Он не является
runtime-зависимостью `groundwork` и не добавляется в production binary.

## Контракт запуска

До push harness получает SHA:

```text
git rev-parse HEAD
```

После успешного push watcher получает:

- repository;
- branch;
- commit SHA;
- PR number, если он уже известен;
- workflow name `verify`.

`git push` сам по себе не возвращает GitHub Actions `run_id`, поэтому run
находится через GitHub API по `head_sha` после push. Создание run может быть
отложено; discovery имеет отдельный bounded timeout.

## Выбор запуска

В репозитории workflow `verify` запускается событиями `push`, `pull_request` и
`workflow_dispatch`. При открытом PR один push может создать два запуска.

Для merge gate watcher выбирает запуск с:

```text
workflow = verify
head_sha = ожидаемый SHA
event = pull_request
```

Push-run не смешивается с PR-run. Если PR отсутствует, harness может использовать
push-run только в явно выбранном fallback-режиме.

## Обязательные jobs

Список нормализуется из `.github/workflows/verify.yml` и является частью
конфигурации watcher:

- `gofmt`;
- `build, vet, test`;
- `self-check`;
- `cross-compile linux/amd64`;
- `cross-compile linux/arm64`;
- `cross-compile windows/amd64`;
- `cross-compile darwin/arm64`.

Matrix jobs считаются отдельными обязательными jobs. Изменение workflow должно
обновлять этот список и соответствующий watcher contract.

## Состояния и таймауты

```text
discovering -> run_found -> waiting_jobs -> running
running -> success | failure | cancelled | timeout
```

Рекомендуемый polling interval — 15–20 секунд. Discovery и ожидание jobs имеют
отдельные bounded timeouts; default budget составляет 60 минут. Watcher не должен ждать бесконечно и не должен
считать отсутствующий run успешным.

Повторный запуск для того же SHA идемпотентен: завершённый run читается без
создания нового CI и выдаёт тот же итог.

## Результат

Watcher возвращает структурированный отчёт:

- repository, PR, branch и commit SHA;
- workflow run ID, event и URL;
- состояние каждого обязательного job;
- общий итог `success`, `failure`, `cancelled` или `timeout`;
- ссылки и краткие сообщения failed jobs.

При `failure` harness загружает logs только failed jobs и выделяет строки
ошибок тестов, форматирования или self-check. Token GitHub не включается в
отчёт.

## Обязательное правило harness

Если решение harness зависит от результата CI — включая merge, delivery
acceptance, release или утверждение регрессии — watcher обязателен. Агент MUST
загрузить skill `ci-watcher`, запустить `/ci-watch` для конкретного PR и SHA и
дождаться терминального состояния `success` или явного failure/timeout.

Ручной запрос GitHub API, просмотр страницы Actions или отдельная проверка
одного job не заменяют watcher: они не фиксируют полный набор обязательных
jobs и не являются достаточным CI evidence.

## Режимы интеграции

### Автоматический режим

Установи repository hook командой:

```text
powershell -NoProfile -File scripts/install-hooks.ps1
```

Хук — `.githooks/pre-push`: он срабатывает до отправки pack, поэтому CI для нового
коммита ещё не существует. Хук запускает watcher отсоединённым фоновым
процессом и сразу возвращает управление, не задерживая push. Фоновый watcher
ждёт, пока PR head станет равен отправленному SHA, находит `pull_request` run и
пишет JSON-отчёт в `.git/ci-watch/<pr>-<sha12>.json`; полный вывод пишется в
`.git/ci-watch/push-<stamp>.log`.

Если открытого PR нет, хук ничего не запускает и печатает подсказку. На
Linux/macOS нужен `pwsh`; если его нет, фоновый watcher не стартует, ошибка
остаётся в логе, а push не блокируется. Фоновый режим не заменяет обязательную
проверку перед merge: gate остаётся за `/ci-watch`, потому что фоновый процесс
не влияет на код возврата `git push`.

Для разового отключения:

```text
GROUNDWORK_CI_WATCH=never git push
```

### Ручной fallback

Должна существовать команда вида:

```text
/ci-watch --pr <number> --sha <sha>
```

Она нужна для повторного чтения уже завершённого run и для случаев, когда
автоматический запуск был пропущен.

## История реализации

План ниже выполнен; раздел сохраняет порядок работ и приёмочные сценарии.

1. **Контракт и конфигурация.** Зафиксировать API-входы, обязательные jobs,
   event selection, состояния, таймауты и формат отчёта.
2. **GitHub API client.** Реализовать discovery workflow run по SHA, выбор
   `pull_request` run и получение jobs без вывода credentials.
3. **Детерминированный state machine.** Добавить bounded polling, обработку
   delayed run, matrix jobs, cancellation, timeout и повторный запуск.
4. **Log extraction.** Загружать logs failed jobs и формировать безопасный
   краткий отчёт с URL и ключевыми ошибками.
5. **Harness integration.** Подключить watcher после успешного push (фоновый
   запуск из `pre-push` hook) и добавить ручную команду `/ci-watch`.
6. **Тестирование.** Покрыть push/PR duplicate runs, delayed discovery,
   matrix jobs, failure, cancellation, timeout, повторный запуск и redaction.
7. **Документация и acceptance.** Обновить harness docs, зафиксировать CI
   evidence и отдельно принять автоматический merge policy.

## Ограничения безопасности

- credentials берутся из credential manager или environment;
- Authorization header не записывается в logs и отчёты;
- watcher не редактирует репозиторий;
- watcher не выполняет merge без отдельного разрешения;
- сетевые ошибки, отсутствие run и timeout отличаются от CI failure.

## Приёмочные сценарии

1. После push найден правильный `pull_request` run по SHA.
2. Два запуска (`push` и `pull_request`) не смешиваются.
3. Все matrix jobs дождались завершения.
4. Failed job выдаёт ссылку и сокращённый log excerpt.
5. Cancelled run не считается success.
6. Отсутствующий run завершается timeout с понятной диагностикой.
7. Повторный watcher для завершённого SHA не создаёт новый run.
8. Token отсутствует в любом сохранённом отчёте.

## Граница текущего изменения

Реализация первой версии находится в `scripts/ci-watch.ps1`, command — в
`.opencode/commands/ci-watch.md`, правило обязательного использования — в
`.opencode/skills/ci-watcher/SKILL.md`, автоматический запуск — в
`.githooks/pre-push` и `scripts/install-hooks.ps1`.

Git не предоставляет клиентский `post-push` hook, поэтому выбран `pre-push`:
он получает remote, branch и SHA до отправки pack и запускает watcher
отсоединённым процессом. Синхронная проверка перед merge всё равно выполняется
через `/ci-watch`. Отдельное улучшение может добавить постоянный webhook/service
вместо запуска watcher из текущей harness-сессии.
