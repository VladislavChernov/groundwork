# Proposal: docs.links CLI и конкретный profile format

## Почему

Логический контракт `docs.links`, профили, scope, links engine и стабильный JSON
уже реализованы и проверены на синтетической фикстуре в CI. Но запускаемого
инструмента нет: production pipeline отсутствует, а конкретная сериализация
профиля, pattern notation, формат каталогов и CLI до сих пор не выбраны.
Пользователь не может запустить `docs.links` на своём репозитории, а обещанная
поставка в виде portable binary невозможна без entry point.

Этот change закрывает разрыв между «ядром» и готовым к использованию
инструментом, не меняя принятую логическую модель профиля.

## Что делаем

- Фиксируем concrete profile format v1 на базе уже используемого JSON:
  - `syntax.pattern.expression` — детерминированная template-нотация
    `template-v1` с ограниченным набором placeholders;
  - `target_catalog` — JSON-документ `{"records": [{"id": "..."}]}`;
  - `resolution` — точное сравнение извлечённого значения с `record.id`.
- Добавляем production pipeline `internal/checks/docslinks`, который выполняет
  profile preflight, выбор root, scope selection, чтение источников и каталогов,
  запуск `links` engine и сборку `contract.Result`.
- Добавляем `cmd/groundwork` с командой `docs.links` и флагами
  `--profile`, `--root`, `--output`, `--pretty`.
- Переводим fixture-тесты на production pipeline и удаляем test-only adapter,
  чтобы фикстуры проверяли реальный путь исполнения.
- Мапим ошибки чтения профиля, источников и каталогов в contract errors
  (`input_unreadable`, `missing_registry`, `invalid_registry`), а не в panic или
  Go-ошибку теста.
- Включаем сборку `groundwork` под Linux/Windows/macOS в существующем CI и
  выкладываем бинарники артефактами.

## Не входит

- harness-слой и его workflow/human gates;
- произвольные regex, внешние URL, Markdown anchors и `file.py:line`;
- семантическая проверка смысла ссылки;
- новые family syntaxes за пределами `template-v1`;
- portability claim на внешних репозиториях;
- конфигурационный файл CLI сверх явных флагов;
- финальная приёмка и архивирование change.

## Спека

`specs/docs-links/spec.md` добавляет нормативные требования:

- `concrete-profile-format-v1` — JSON serialization и обязательные поля;
- `template-v1-reference-syntax` — grammar, extraction и ошибки компиляции;
- `records-target-catalog-v1` — формат каталога и его ошибки;
- `exact-reference-resolution-v1` — правила сопоставления и cardinality;
- `docs-links-cli-contract` — команда, флаги, stdout/stderr и exit codes;
- `docs-links-io-error-mapping` — ошибки чтения как contract errors.

## Проверка

- `gofmt`, `go vet`, `go test ./...` и кросс-сборка в GitHub Actions.
- Все случаи `internal/testdata/docslinks/manifest.json` проходят через
  production pipeline, а не через test-only adapter.
- CLI smoke-тесты: clean → exit `0`, findings → exit `1`, invalid/draft/stale
  profile → exit `2`; вывод — валидный JSON с ожидаемым `status`.
- `go build ./cmd/groundwork` для `linux/amd64`, `linux/arm64`,
  `windows/amd64`, `darwin/arm64`; артефакты доступны в run.
- Ручная проверка: запуск собранного бинарника на `internal/testdata/docslinks`.
