# Design: явный review gate

## Граница решения

Review gate — локальный workflow для advisory-ревью документационного OpenSpec
change bundle. Он запускается человеком явной командой, читает bundle по
фиксированным правилам, сохраняет отчёт и обновляет локальный реестр.

Это не runtime и не gate, автоматически включённый в остальные задачи. Отчёт
не принимает решения. Пользователь сам определяет, требуется ли review gate и
как использовать его вывод.

## Поверхность OpenCode V2

В change используются только поля Markdown frontmatter, документированные для
V2: agent — `description`, `mode`, `permissions`; command — `description`,
`agent`; skill — `name`, `description`. Тело Markdown является system prompt,
prompt template или инструкцией соответственно. Command использует
документированный `$ARGUMENTS` для slug-or-path. Модель не закрепляется и
наследуется из текущей сессии.

Поля сверены с официальными V2 страницами Agents, Commands, Skills и
Permissions. В текущем проекте до этого change нет OpenCode-файлов, поэтому
примеров project frontmatter нет. Конфигурационные поля и permission actions не
расширяются недокументированными значениями.

## Поток

1. Пользователь вызывает `/review-change <slug-or-path>`.
2. Команда направляет вход agent `gate-reviewer`, не выполняя shell и не читая
   bundle самостоятельно.
3. Reviewer проверяет вход: slug означает `openspec/changes/<slug>/`; path
   должен указывать на bundle внутри текущего workspace. При пустом или
   неизвестном входе reviewer сообщает usage/ошибку и прекращает проход, не
   подбирая ближайший bundle и не задавая интерактивный вопрос.
4. Reviewer читает доступные артефакты и checklist, записывает покрытие,
   findings, вопросы и ограничения.
5. Reviewer берёт следующий свободный двузначный номер из `review/README.md`,
   формирует имя `review/YYYY-MM-DD_gate-reviewer_review-NN_<scope>.md`,
   записывает отчёт под `review/` и обновляет реестр.
6. Человек рассматривает отчёт отдельно от любого решения о принятии bundle.

Slug/path трактуется буквально; неизвестный путь не разрешает искать или
читать произвольные директории. Запрещён `external_directory`.

## Разделение полномочий

Порядок permission rules: широкое deny, далее узкие разрешения. Разрешены
`read`, `glob`, `grep`, загрузка только `review-gate` и `edit` только на
`review/**`. В OpenCode V2 действие `edit` покрывает edit/write/patch.
Запрещены любые иные edit-пути, `shell`, `webfetch`, `websearch`, `subagent`,
`question` и `external_directory`. Правила не делают reviewer частью всех
сессий: единственная рекомендация в `AGENTS.md` напоминает о ручной команде.

Путь отчёта — единственное разрешённое место изменений. Файлы `review/` и
реестр игнорируются Git; отдельный `review-registry-template.md` в skill —
tracked шаблон для создания локального реестра. Реестр хранит No, файл, дату,
reviewer, объект и явную подсказку следующего номера.

## Checklist и классификация

Checklist ссылается на `openspec/project.md` как канонический источник и
содержит устойчивые kebab-case rule IDs для структуры bundle, EARS delta,
проверяемости задач, evidence, существования путей, границы слоёв, публичных
документов, V2 полей и явных неизвестных.

Незавершённая checkbox-задача — запланированная работа, не finding сама по
себе. При наличии отдельной проблемы finding получает одну категорию:

- `planned` — уже явно перечисленная будущая работа; обычно фиксируется в
  coverage/questions, а не как дефект;
- `silent-debt` — отсутствующая или непроверенная обязанность, которую bundle
  не обозначает как план/ограничение;
- `doc-lie` — фактическое утверждение противоречит доступному файлу или
  предоставленной command evidence.

Reviewer не запускает команды, поэтому command evidence допустима только если
она дана во входных материалах. Нельзя выдавать чтение за выполненную проверку.

## Контракт отчёта и staleness

Отчёт фиксирует номер, дату, reviewer, фактическую model ID или unknown,
изменение, HEAD и состояние working tree (переданные значения либо
`unavailable`), прочитанные/непрочитанные входы и verdict из строго заданного
набора: `findings`, `no-blockers`, `incomplete`. Verdict не является решением.

Каждый finding содержит устойчивый ID, checklist rule ID, severity, category,
точное `file:line` или ссылку на вложенную command evidence и рекомендацию.
Report включает вопросы, verification boundaries, staleness inputs и `Boundary`.
Он говорит, что reviewer не изменял tracked files, при этом не выдаёт
непредоставленное состояние Git за независимо проверенный факт.

Staleness определяется по списку `staleness inputs`: если после даты отчёта
изменён, добавлен или удалён любой перечисленный вход, отчёт требует полного
повторного прогона. Hash и machine-readable формат не вводятся.

## Fixture и доказательства

Намеренно сломанный bundle расположен в `docs/harness/fixtures/review-gate/`,
вне `openspec/changes/`, и помечен как тестовый материал. `expected.md` связывает
не менее шести конкретных дефектов с checklist IDs. Он позволяет провести
будущий эксперимент, но сам по себе не доказывает успешность reviewer.

В `tasks.md` реальные запуски на fixture, существующих bundle и permission
probes остаются unchecked до выполнения slash-команды. Статическая проверка
конфигурации не заменяет эти прогоны.

## Не входит

- human approval/acceptance record, автоматическое принятие или архивирование;
- ambient review для всех запросов или задач;
- глобальные policies, новый runtime, JSON evidence или валидатор;
- запуск checks/Go, review кода или оценка семантики прозы;
- изменения `internal/`, `cmd/`, `go.mod` и поведения `docs.links`.
