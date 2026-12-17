# Задачи: release v0.3.0

- [x] 1. Проверить version output `groundwork 0.3.0` у CI artifact. Evidence:
  Windows artifact печатает `groundwork 0.3.0`, exit `0`.
- [x] 2. Проверить `gofmt`, build, vet, test и cross-compile matrix. Evidence:
  push run `49742521934` для коммита `30a0521`, все jobs зелёные.
- [x] 3. Скачать CI artifacts и проверить имена/архитектуры binaries. Evidence:
  четыре ожидаемых имени, Linux amd64/arm64, Windows amd64, macOS arm64.
- [x] 4. Рассчитать SHA-256 для всех release assets. Evidence: таблица в
  `release-v0.3.0.md`.
- [x] 5. Провести отдельную human acceptance release record и assets. Evidence:
  пользователь явно поручил выпуск v0.3.0 2026-12-16.
- [x] 6. Создать tag `v0.3.0` и GitHub Release после merge release PR. Evidence:
  tag `v0.3.0` указывает на `8495394`, release опубликован 2026-12-16:
  https://github.com/VladislavChernov/groundwork/releases/tag/v0.3.0.
