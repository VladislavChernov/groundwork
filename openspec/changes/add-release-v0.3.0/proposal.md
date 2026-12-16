# Proposal: release `v0.3.0`

## Почему

После v0.2.0 в `main` вошёл принятый Markdown-aware source parsing для
`docs.links`: optional `source_scope.source_types`, фильтрация fenced code
blocks и same-line inline code spans, `invalid_configuration` при несовпавшем
selector. Дополнительно зафиксирована политика расширения error kinds и
реализован детерминированный CI watcher для harness.

Принятые bundle архивированы, CI подтверждает сборку, тесты и self-check.
Нужен release record и portable assets, чтобы пользователи получили одну
версию, соответствующую состоянию `main`.

## Объём

- версия CLI `0.3.0`;
- release record и changelog evidence;
- CI artifacts для Linux amd64/arm64, Windows amd64 и macOS arm64;
- SHA-256 checksums;
- Git tag `v0.3.0` и GitHub Release.

## Не входит

- новые runtime features сверх уже принятого `source_types`;
- error kind `source_type_selector_no_match` и изменение
  `stable-json-result`;
- расширение portability claim за пределы двух проверенных профилей;
- локальная сборка или локальный Go toolchain;
- переписывание исторических release records.
