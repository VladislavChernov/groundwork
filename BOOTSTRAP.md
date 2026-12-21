# Bootstrap переносимого harness

Этот файл — инструкция для агента, а не исполняемый установщик. Отдельного
Go-установщика, CLI-движка установки и lifecycle-команд (`doctor`, `update`,
`uninstall`) нет. Агент выполняет шаги обычными доступными ему файловыми,
git- и shell-операциями. Если агенту не хватает доступа к файлам или выполнения
shell-команд, он MUST остановиться на этом шаге и объяснить человеку, что именно
не может сделать; имитировать установку, проверку или успешный результат
запрещено.

Harness изначально проектировался под OpenCode. В нейтральном режиме доступны
только общие инструкции, перенесённые skills и прямые запуски бинарников;
слэш-команды, автоматическая загрузка skills и ограниченные permissions
субагента `gate-reviewer` требуют OpenCode-адаптера.

Supported targets (используются в именах архивов и бинарников):

- `linux/amd64`, `linux/arm64`;
- `windows/amd64`, `windows/arm64`;
- `darwin/amd64`, `darwin/arm64`.

## 1. Preflight: определить окружение без вопросов человеку

До любых вопросов и записи файлов молча определи:

1. ОС и архитектуру. Если цель не входит в 6 поддерживаемых выше, остановись до
   записи файлов и явно сообщи отказ; не предлагай частичный режим как успешный.
2. Наличие `git` и POSIX `sh` (включая `sh` из Git for Windows). Проверяй их
   всегда. Если чего-то нет, сообщи, какая предпосылка отсутствует, и не начинай
   запись.
3. Хост-агента и его возможности: OpenCode ли это, есть ли чтение/запись файлов,
   shell, сетевые инструменты, субагенты и permissions.
4. Стек и структуру проекта: `docs/`, `openspec/`, существующие `AGENTS.md`,
   `.opencode/`, `.groundwork/`, `.githooks/`, `git config --get core.hooksPath`.
5. Наличие бинарников `groundwork` и `groundwork-ci-watch` (на Windows —
   `groundwork.exe`, `groundwork-ci-watch.exe`): локально в корне распакованного
   релизного архива рядом с `BOOTSTRAP.md`, в `PATH`, в `.groundwork/bin/` или в
   корне проекта.
6. Прочитай `harness/manifest.json`, чтобы получить точный список частей,
   зависимостей, конфликтов, путей и параметров. Общий каталог описан в
   `harness/README.md`; у каждой части есть свой `README.md` с ответом «что это
   и зачем нужно».

Проверки сети, доступа к GitHub и credentials (`GH_TOKEN`, `GITHUB_TOKEN` или
`git credential fill`) выполняй только если человек выберет модуль
`ci-watcher`. Для остальных наборов отсутствие сети и credentials MUST NOT
блокировать preflight, dry-run или установку.

## 2. Выбор частей: одно сообщение и один вопрос

Покажи человеку короткую сводку окружения и рекомендованный набор по умолчанию:

- `core-rules` — обязательный минимум обобщённых правил;
- адаптер под обнаруженного агента: `adapters/opencode` только если хост —
  OpenCode, иначе `adapters/neutral`.

В одном сообщении покажи человеку все части из `harness/manifest.json`:
название, «зачем нужно», выбрано ли по умолчанию, зависимости, конфликты и
внешние требования. Явно укажи:

- `adapters/neutral` и `adapters/opencode` взаимно конфликтуют; выбрать можно
  только один адаптер;
- `review-gate` требует `adapters/opencode`;
- `docs-links` требует доступный бинарник `groundwork` (он вызывается как
  отдельный процесс);
- `ci-watcher` требует бинарник `groundwork-ci-watch`, GitHub Actions, сеть,
  доступ к GitHub и credentials; поддерживается только провайдер
  `github-actions`;
- `sdd` — опциональный процессный модуль с настраиваемым layout change bundle;
- `presets` — опциональные примеры правил, не входящие в обязательный минимум.

В том же сообщении явно предупреди, что harness изначально проектировался под
OpenCode и что в нейтральном режиме недоступны слэш-команды `/ci-watch`,
`/review-change`, автоматическая загрузка skills и ограничение permissions
субагента `gate-reviewer`. Спроси подтверждение рекомендованного набора или его
корректировку. Пошаговый опрос по каждому файлу не нужен. Опциональные части
нельзя выбирать молча. После корректировки пересчитай зависимости и конфликты и
покажи итоговый выбор.

## 3. Dry-run: план и внешние предпосылки до записи

Перед любой записью:

1. Разреши `requires` и `conflicts` по `harness/manifest.json`. Убедись, что
   выбран ровно один адаптер и все зависимости выбраны. При неразрешённом
   конфликте или зависимости покажи причину и остановись до выбора человеком.
2. Проверь `git` и POSIX `sh` всегда. Если выбран `ci-watcher`, проверь
   бинарник watcher, GitHub Actions, сеть/GitHub и credentials; если выбран
   `docs-links`, проверь доступность `groundwork`.
3. Сформируй план и покажи его человеку: выбранные части, разрешённые
   зависимости и конфликты, целевые пути для каждой части, состояние каждого
   целевого файла (новый, совпадает, отличается/конфликт), предлагаемое действие
   и результаты проверки внешних предпосылок. Для `ci-watcher` перечисли
   параметры проектного конфига, которые будут записаны.
4. Если существующий файл отличается от устанавливаемого, покажи diff или
   конфликт и предложи способ разрешения: управляемый блок, слияние или отказ.
   Запись начинается только после явного подтверждения плана человеком.

## 4. Получение бинарников

- Если `BOOTSTRAP.md` читается из распакованного релизного архива и рядом лежат
  подходящие бинарники цели, бери их локально из пакета и не скачивай из сети.
- Если это клон репозитория, а подходящих бинарников нет в `PATH`, скачай
  релизный архив для текущей ОС/архитектуры из GitHub Releases доступным тебе
  HTTP-способом. Имя архива:
  `groundwork-<version>-<os>-<arch>.tar.gz` для Linux/macOS и
  `groundwork-<version>-<os>-<arch>.zip` для Windows, где `<version>` — версия
  из `VERSION`/релиза без ведущего `v`. Проверь скачанный архив или файлы по
  `SHA256SUMS`, если он доступен и есть инструмент вычисления SHA-256.
- Если сети нет или скачивание невозможно, не собирай бинарники из исходников
  без явного решения человека и не имитируй установку. Выдай явную инструкцию:
  какой архив и `SHA256SUMS` скачать вручную с GitHub Releases, куда положить и
  как распаковать. Продолжай только безопасные шаги, не требующие бинарника;
  иначе сообщи, что установка выбранных частей заблокирована до загрузки.
- Используй нативные бинарники цели: на Windows только `.exe`, на Unix —
  исполняемые файлы без расширения. Не запускай PowerShell-скрипты и не
  используй `pwsh`/`powershell` для установки или hooks.

## 5. Применение выбранных частей

Копируй файлы только выбранных частей. Для OpenCode создавай
OpenCode-специфичные файлы; для другого агента используй только нейтральный
baseline. Целевые пути:

| Часть | Источник в каталоге | Целевой путь |
|---|---|---|
| `core-rules` | `harness/core-rules/rules.md` | управляемый блок `<!-- harness:start -->` … `<!-- harness:end -->` в `AGENTS.md` |
| `adapters/neutral` | `harness/adapters/neutral/neutral-baseline.md` | `docs/harness/neutral-baseline.md` |
| `adapters/opencode` | `harness/adapters/opencode/commands/ci-watch.md`, `harness/adapters/opencode/commands/review-change.md`, `harness/adapters/opencode/agents/gate-reviewer.md` | `.opencode/commands/ci-watch.md`, `.opencode/commands/review-change.md`, `.opencode/agents/gate-reviewer.md` |
| `docs-links` | `harness/docs-links/SKILL.md` и `harness/docs-links/templates/profile.json` | skill выбранного адаптера; шаблон → `.groundwork/profile.template.json` |
| `ci-watcher` | `harness/ci-watcher/SKILL.md`, `harness/ci-watcher/templates/ci-watch.json`, `harness/ci-watcher/hooks/pre-push` | skill выбранного адаптера; конфиг → `.groundwork/ci-watch.json`; hook → `.githooks/pre-push` |
| `review-gate` | `harness/review-gate/SKILL.md` и `harness/review-gate/references/checklist.md`, `harness/review-gate/references/report-contract.md`, `harness/review-gate/references/review-registry-template.md` | `.opencode/skills/review-gate/SKILL.md` и `.opencode/skills/review-gate/references/…`; требует `adapters/opencode` |
| `sdd` | `harness/sdd/SKILL.md` | skill выбранного адаптера |
| `presets` | `harness/presets/go-cli.md`, `harness/presets/openspec-workflow.md` | `docs/harness/presets/go-cli.md`, `docs/harness/presets/openspec-workflow.md` |

Правила skill-файлов: при `adapters/opencode` skills выбранных модулей
устанавливаются в `.opencode/skills/<module>/SKILL.md` (для `review-gate` также
каталог `references/`); при `adapters/neutral` — в
`docs/harness/skills/<module>/SKILL.md`. Модуль `docs-links` не создаёт
отдельный бинарник настройщика и не одобряет профиль сам: шаблон
`.groundwork/profile.template.json` — черновик с `status: "draft"` и
`approval: null`; создавать `.groundwork/profile.json` можно только с согласия
человека и только как черновик, а одобрение вносит человек.

Для `ci-watcher` запиши проектный конфиг `.groundwork/ci-watch.json` по схеме
`groundwork-ci-watch-config-v1`: `provider` только `github-actions`,
`repository`, точное имя `workflow`, непустой `required_jobs` с точными именами
jobs (каждый matrix job — отдельной записью), `event`, таймауты, `report_dir`,
`logs_dir`. Не оставляй шаблонные значения молча: согласуй их с человеком и
проверь по workflow проекта. Скопируй `harness/ci-watcher/hooks/pre-push` в
`.githooks/pre-push` и сделай файл исполняемым POSIX `sh` (на Unix добавь
исполняемый бит). Non-executable hooks не устанавливай.

Перед изменением `core.hooksPath` проверь `git config --get core.hooksPath`.
Если значение пусто или равно `.githooks`, подключи hook командой
`git config core.hooksPath .githooks`. Если там уже чужой путь, не затирай его
молча: покажи конфликт и предложи цепочку/слияние либо отказ по решению
человека. Hook поддерживает `GROUNDWORK_CI_WATCH=never` для разового
отключения; допустимы только `auto`, `always`, `never`, иное значение даёт
ошибку exit `2`.

Бинарники размещай нативно для цели: если применяешь архив не в его корне,
скопируй `groundwork`/`groundwork.exe` и `groundwork-ci-watch`/
`groundwork-ci-watch.exe` в `.groundwork/bin/` (или оставь в корне пакета,
откуда их находит hook) и при необходимости добавь каталог в `PATH`. Не
переименовывай Unix-бинарники в `.exe` и наоборот.

## 6. Конфликты и идемпотентность

Молчаливая перезапись существующих файлов запрещена.

- Если целевой файл поддерживает комментарии (`AGENTS.md`, Markdown) и
  отличается, покажи diff и предложи вставку/обновление только содержимого
  между `<!-- harness:start -->` и `<!-- harness:end -->`, слияние или отказ.
  Остальной текст файла сохраняется. Повторный запуск с тем же содержимым не
  создаёт дубликат блока.
- Для JSON-файлов (`.groundwork/ci-watch.json`,
  `.groundwork/profile.template.json`) комментарии не поддерживаются: при
  отличии покажи diff и запроси слияние или отказ. При отказе файл остаётся без
  изменений.
- Если все целевые файлы уже совпадают с устанавливаемыми, не переписывай их и
  выдай тот же идемпотентный результат.
- Никакое состояние установки не сохраняется. Повторный запуск `BOOTSTRAP.md` —
  это новая первичная установка с контрактом конфликтов, а не `update` или
  `upgrade`.

## 7. Пост-проверка

После применения выполни фактические проверки и не заявляй об успехе без них:

1. Все установленные файлы существуют, имеют ожидаемое содержимое; Unix-хук и
   Unix-бинарники имеют исполняемый бит.
2. Записанные JSON-конфиги синтаксически валидны и содержат обязательные поля;
   для `ci-watcher` проверь `schema_version`, `provider: "github-actions"`,
   `repository`, `workflow`, непустой `required_jobs`, таймауты и пути.
3. `groundwork version` и `groundwork help` (при наличии бинарника), а при
   выбранном `ci-watcher` — `groundwork-ci-watch --help`, завершаются успешно.
4. Если выбран hook: `sh -n .githooks/pre-push` проходит, файл исполняем, а
   `GROUNDWORK_CI_WATCH=never sh .githooks/pre-push <remote> <url>` завершается
   без запуска watcher и без PowerShell.
5. Если выбран `docs-links`: `groundwork docs.links` доступен; если человек
   согласовал черновик `.groundwork/profile.json`, запусти
   `groundwork docs.links --profile .groundwork/profile.json` и объясни, что до
   одобрения человеком ожидается `profile_not_approved` (exit `2`) без
   сканирования. Не подменяй одобрение и не заявляй clean без фактического
   успешного запуска.
6. Если выбран `ci-watcher`: при наличии сети и credentials проверка конфига и
   запуск watcher возможны; отсутствие сети/credentials — явный ручной шаг, а не
   молчаливый успех.

Итоговый отчёт обязан перечислить: что установлено и куда, что пропущено и по
какой причине, ограничения нейтрального режима/OpenCode, результаты фактических
проверок и оставшиеся ручные шаги (например, одобрение профиля человеком или
настройка credentials). При провале проверки сообщи фактические детали и ручные
шаги, не заявляй об успешной установке. Отчёт не является манифестом
установленного состояния.

## 8. Lifecycle отсутствует

После установки файлы принадлежат пользователю. В harness нет команд `doctor`,
`update`, `uninstall`, скрытого манифеста установленного состояния и механизма
управления установленными частями. Обновление и удаление выполняй вручную по
своему усмотрению; не ссылайся на несуществующие команды.
