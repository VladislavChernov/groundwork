# Proposal: release `v0.5.0`

## Почему

После v0.4.0 в `main` вошли принятые поставки `agents.static`,
`docs.consistency`, `docs.freshness`, `adr.status` и `docs.asbuilt`, а также
интегрированные исправления review. Все они проверены в CI, приняты
пользователем и сведены в канонические спецификации; их bundles архивированы.
Нужен release record и portable assets, чтобы пользователи получили одну
версию, соответствующую состоянию `main`.

## Объём

- версия CLI `0.5.0` и синхронные значения в `harness/manifest.json` и
  `docs/docs-freshness.md`;
- release record и changelog evidence;
- CI artifacts для 6 целей: Linux amd64/arm64, Windows amd64/arm64, macOS
  amd64/arm64 (по два бинарника на цель);
- SHA-256 checksums;
- Git tag `v0.5.0` и GitHub Release.

## Не входит

- новые runtime features сверх уже принятых поставок;
- изменение списка 14 CI jobs и `.groundwork/ci-watch.json`;
- переписывание исторических release records.
