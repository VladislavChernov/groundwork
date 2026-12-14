# Proposal: настраиваемые границы и ASCII-регистр для `docs.links`

Change slug: `add-docs-links-token-boundary`. Capability: `docs-links`.

## Почему

`template-v1` сейчас возвращает любой непересекающийся regex match. Для
expression, заканчивающегося `{digits}`, текст `REF-30XZ` поэтому может дать
частичное reference `REF-30`. Фиксированный класс `word` недостаточен для
форматов, где продолжением идентификатора также являются, например, дефис или
точка. Другая подтверждённая потребность — литеральные ссылки с разным ASCII
регистром, например `dep0209` и `DEP0209`.

У профиля должны быть declarative, opt-in способы уточнить обе семантики без raw
regex/lookaround и без изменения resolution. При этом отсутствие полей обязано
сохранять прежний результат и authored approval bindings.

## Решение

Добавить в `syntax.pattern`:

- `boundary` с независимыми `before` и `after`; стороны содержат optional
  `kind: "none" | "word"` (default `none`) и optional `chars`;
- `case_folding: "none" | "ascii"` (default `none`).

`word` — ASCII `[A-Za-z0-9_]`. `chars` дополняет класс стороны печатными ASCII
символами `0x20`–`0x7E`; максимум 32 уникальных символа на сторону. При
`kind: "none"` заданные `chars` образуют класс сами по себе. Отсутствующий либо
пустой объект `boundary` не включает фильтрацию. Ошибка типов, неизвестный ключ
или kind, повтор символа, control/non-ASCII символ и превышение лимита дают
`invalid_profile` до сканирования.

`ascii` folds только ASCII-буквы литералов и `{slug}` в detector grammar.
Исходный полный match и извлечённый capture сохраняются; каталог по-прежнему
сравнивает value побайтово и точно. Unicode case folding/normalization не
выполняются.

## Совместимость и approval

Оба поля optional. Compile-time defaults не записываются в authored JSON и не
меняют fingerprints профилей, которые их не используют. Добавление или изменение
любого из них меняет authored `syntax`, является scan-affecting edit и требует
повторного human approval. `internal/profile/binding.go` не требует изменений:
он уже fingerprint'ит authored JSON.

Изменение применяется одинаково до обработки `enabled`, `disabled` и
`detection_only`. Отклонённый границей match не считается reference, не создаёт
finding и не входит в counters.

## Scope

- строгий разбор новых полей в `internal/checks/docslinks`;
- boundary post-filter с сохранением `raw`, порядка и line semantics;
- ASCII-only detection folding, без изменения capture/resolution;
- unit, end-to-end manifest и approval-staleness tests;
- синтетические fixtures и обновление human/LLM profile authoring docs;
- delta-контракт в `specs/docs-links/spec.md`.

## Не входит

- новые token types, regex grammar или автоматические lookarounds;
- case-insensitive catalog matching, normalization или Unicode folding;
- markdown parsing, новые источники и форматы catalog;
- новые finding kinds, counters, result schema или CLI flags;
- автоматическое изменение portability claims.

README portability claim остаётся без изменений.

## Проверка

Unit tests покрывают defaults, оба края, custom chars/лимиты, punctuation/end,
reject-then-valid, raw/capture preservation, ASCII literal и slug folding,
strict invalid declarations. Manifest case проходит через production pipeline
для всех modes и показывает, что точное resolution не изменилось. Run tests
проверяют invalid-profile pre-scan и stale approval после изменения syntax.
Go-команды, build и runtime fixture verification выполняются в CI; локально
`git diff --check` и статический review не заменяют эти проверки.
