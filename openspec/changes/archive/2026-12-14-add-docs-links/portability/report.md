# Проверка переносимости `docs.links` на внешних репозиториях

**Дата:** 2026-12-13
**Задачи:** `add-docs-links` tasks 16–17.
**Статус:** внешняя проверка выполнена. Публичный portability claim не
заявляется: evidence подтверждает работу на двух конкретных репозиториях с
конкретными профилями, а не переносимость на произвольные reference-форматы.

## Метод

Проверка выполнялась портативным Windows-бинарником, собранным CI на `main`
(`eef8b56`) и скачанным из артефакта workflow:

| Параметр | Значение |
|---|---|
| Commit | `eef8b568f867267a1cec990ecc98d17f4e514648` |
| Binary | `groundwork-windows-amd64.exe` |
| SHA-256 | `03e4bf861e8d7e2a9a460693d7d3a66b138f394e5bc508477870f8fae4b8dc8a` |
| Host | Windows, только PowerShell и `git`; Go, Python и Node не установлены |

Ядро не менялось: на каждом репозитории создан один каталог `groundwork/` с
профилем и сгенерированным `records`-каталогом. Каталоги получены из
собственных registry-файлов репозиториев, а не из ручного списка.

Оба профиля имеют `status: approved` с **validation-only** approval record.
`approver` — «Portability validation reviewer», это техническая запись для
запуска scan, а не производственное человеческое одобрение.

На каждом репозитории выполнены три контроля:

1. **clean** — исходное дерево, ожидается exit `0`, `status: clean`;
2. **unresolved-injected** — в документ внесён несуществующий id, ожидается
   exit `1` и ровно один `unresolved_reference`;
3. **ambiguous-injected** — в каталог добавлен дубликат существующего id,
   ожидается exit `1` и `ambiguous_reference` на затронутые ссылки.

После каждой инъекции файл восстанавливался через `git checkout`, затем
повторялся clean-прогон; ожидался снова exit `0`. Это проверяет
воспроизводимость и отсутствие побочных эффектов scan.

## Репозитории и коммиты

| Репозиторий | Checkout | Commit |
|---|---|---|
| [`nodejs/node`](https://github.com/nodejs/node) | sparse `doc/api` | `51647ddd843bfb314474f7255260c35199f0f8e7` |
| [`python/peps`](https://github.com/python/peps) | полный | `fdd929a15027c564ee31691f773d47509f6c6cb7` |

Семейства различаются: `deprecation` / `DEP{digits}` у Node.js и `pep` /
`PEP {digits}` у Python. Каталоги тоже разной природы: коды из markdown-реестра
`deprecations.md` и номера из имён файлов `pep-NNNN.rst`.

## Node.js: `DEP{digits}`

Профиль: [`node/profile.json`](node/profile.json), каталог:
[`node/catalog.json`](node/catalog.json) — 216 записей (`0001`–`0216`).

Scope: `doc/api/**/*.md`, исключён `doc/api/deprecations.md` как сам реестр.

| Контроль | Exit | Status | Scanned | Excluded | Detected | Resolved | Unresolved | Ambiguous | Findings |
|---|---:|---|---:|---:|---:|---:|---:|---:|---:|
| clean | 0 | clean | 70 | 1 | 75 | 75 | 0 | 0 | 0 |
| unresolved-injected (`DEP9999`) | 1 | findings | 70 | 1 | 76 | 75 | 1 | 0 | 1 |
| ambiguous-injected (дубль `0013`) | 1 | findings | 70 | 1 | 75 | 45 | 0 | 30 | 30 |

Результаты: [`node/results/`](node/results/).

Инъекция `DEP9999` дала ровно одну находку в `doc/api/fs.md`; после
восстановления файла clean-прогон снова вернул exit `0` и 75/75 resolved.

## Python: `PEP {digits}`

### Узкий контрольный профиль

Профиль: [`pep/profile.json`](pep/profile.json), каталог:
[`pep/catalog.json`](pep/catalog.json) — 748 записей из `peps/pep-NNNN.rst`.

Scope: `peps/pep-0501.rst`, `peps/pep-0770.rst` — два файла с наибольшим числом
литеральных ссылок и без посторонних форм.

| Контроль | Exit | Status | Scanned | Detected | Resolved | Unresolved | Ambiguous | Findings |
|---|---:|---|---:|---:|---:|---:|---:|---:|
| clean | 0 | clean | 2 | 33 | 33 | 0 | 0 | 0 |
| unresolved-injected (`PEP 99999`) | 1 | findings | 2 | 34 | 33 | 1 | 0 | 1 |
| ambiguous-injected (дубль `501`) | 1 | findings | 2 | 33 | 30 | 0 | 3 | 3 |

Результаты: [`pep/results/`](pep/results/).

### Широкий exploratory-профиль

Профиль: [`pep/profile-broad.json`](pep/profile-broad.json). Scope:
`peps/**/*.rst` (767 файлов). Это не эталонный clean-контроль: цель — увидеть,
как инструмент ведёт себя на реальном объёме.

| Exit | Status | Scanned | Detected | Resolved | Unresolved | Ambiguous | Findings |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | findings | 767 | 680 | 664 | 16 | 0 | 16 |

Результат: [`pep/results/broad-real-findings.json`](pep/results/broad-real-findings.json).

## False positives

### `PEP 30XZ` → ложное `PEP 30`

Три находки:

- `peps/pep-3125.rst:216` — `PEP 30XZ: Simplified Parsing, van Rossum`
- `peps/pep-3126.rst:357` — `PEP 30XZ: Simplified Parsing, Skip`
- `peps/pep-3126.rst:360` — та же ссылка

`template-v1` `{digits}` не требует границы справа, поэтому `PEP 30XZ`
разбирается как `PEP 30`. Это ограничение detection-грамматики, а не дефект
документов. Выражение `PEP {digits}` не позволяет задать lookahead; обходной
путь в рамках v1 — не включать такие документы в scope, но это скрывает и
валидные ссылки. Ограничение зафиксировано для будущего расширения грамматики
(граница токена/слова), а не исправлено в этом change.

### `PEP 0` → индекс, а не файл

Шесть находок в `peps/docs/build.rst:54` и
`peps/docs/rendering_system.rst:82,200,203,224,231`. `PEP 0` — это
сгенерированная индексная страница, файла `pep-0000.rst` в репозитории нет,
поэтому каталог, построенный по именам файлов, её не содержит. Ссылки
осмысленные; classification зависит от модели каталога: добавить синтетическую
запись `0` или исключить docs-файлы из scope.

### `PEP 9876` → намеренная шутка

Шесть находок в `peps/pep-0287.rst:555,563,577,586,612,614`. В тексте прямо
написано «Let's Hope We Never Get Here»: это заведомо несуществующий PEP,
использованный как шутка. Для проверки ссылок — ожидаемый false positive,
триаж: игнорировать.

## False negatives

- **Node.js, строчные anchor-формы.** В `doc/api` есть 17 вхождений `dep\\d+`
  (например, `dep0209` в URL-фрагментах `child_process.md`). Шаблон
  `DEP{digits}` регистрозависим, поэтому сами фрагменты не детектируются.
  Вреда в выбранном scope нет: видимая метка ссылки (`[DEP0209]`) набрана
  заглавными и детектируется. Но документ, где есть только строчный anchor без
  заглавной метки, был бы пропущен.
- **Python, альтернативные формы.** В двух файлах узкого scope не
  детектируются роли `:pep:` (55 + 9 вхождений), формы `pep-N` (11 + 0) и
  другие варианты. Инструмент ищет только литеральное `PEP {digits}`.
- **Общий вывод.** `docs.links` проверяет заданную профилем литеральную
  грамматику, а не «все ссылки на PEP/DEP». Это ожидаемая граница дизайна и
  причина не заявлять универсальную переносимость.

## Стоимость настройки

- Изменений в коде groundwork — ноль.
- На репозиторий: один профиль и один сгенерированный каталог. Каталог Node.js
  получен выборкой `DEP\\d+` из `deprecations.md`; каталог PEP — из имён
  `pep-(\\d+)\\.(rst|txt)`.
- Approval binding должен совпадать с профилем в каноническом компактном JSON
  (sorted keys). Формат `exclude_selectors` различается: в `approval` это
  строки, в `source_scope` — объекты `{selector, reason}`; binding нормализует
  их к селекторам.
- Внешние зависимости для запуска не нужны: только скачанный бинарник.
- Основная стоимость — не запуск, а human triage находок и решение о модели
  каталога (например, включать ли `PEP 0`).

## Человеческая приёмка и триаж

| Находка | Кол-во | Вердикт |
|---|---:|---|
| `PEP 30` из `PEP 30XZ` | 3 | false positive detection-грамматики; задокументировано |
| `PEP 0` (индекс) | 6 | осмысленная ссылка вне файлового каталога; нужен выбор модели каталога |
| `PEP 9876` | 6 | намеренная шутка; игнорировать |
| `PEP 795` (`pep-0805.rst:1041`) | 1 | выглядит как реальная висячая ссылка; нужен upstream-триаж |
| Node.js clean | 75 | 75/75 resolved, ложных срабатываний не найдено |

## Ограничения и статус claim

Evidence подтверждает: портативный бинарник запускается без Go/Python/Node,
детектирует и разрешает литеральные ссылки по профильным `records`-каталогам,
корректно различает clean / unresolved / ambiguous и воспроизводим после
восстановления дерева на двух несвязанных репозиториях.

Evidence **не** подтверждает: произвольные reference-синтаксисы, markdown-ссылки
как отдельный слой, границы токенов, авторитетное решение о «правильной» модели
каталога. Поэтому публичный portability claim в README/docs не добавлен;
формулировка остаётся на отдельное решение пользователя.

## Артефакты

```text
portability/
  report.md
  node/profile.json
  node/catalog.json
  node/results/clean.json
  node/results/unresolved-injected.json
  node/results/ambiguous-injected.json
  pep/profile.json
  pep/profile-broad.json
  pep/catalog.json
  pep/results/clean.json
  pep/results/unresolved-injected.json
  pep/results/ambiguous-injected.json
  pep/results/broad-real-findings.json
```
