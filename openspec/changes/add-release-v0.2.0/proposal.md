# Proposal: release `v0.2.0`

## Почему

После v0.1.0 проект получил token-boundary и ASCII case folding для `docs.links`,
self-check repository-owned fixtures и архитектурный governance для review gate.
Принятые bundle архивированы, а CI подтверждает сборку и тесты.

Нужен отдельный release record и portable assets, чтобы пользователи получили
одну версию, соответствующую состоянию `main`.

## Объём

- версия CLI `0.2.0`;
- release record и changelog evidence;
- CI artifacts для Linux amd64/arm64, Windows amd64 и macOS arm64;
- SHA-256 checksums;
- Git tag `v0.2.0` и GitHub Release.

## Не входит

- новые runtime features;
- изменение portability claim;
- локальная сборка или локальный Go toolchain;
- переписывание исторических release records.
