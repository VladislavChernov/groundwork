# Спецификация: review gate

## Requirements

### Requirement: review-gate-is-explicit-and-advisory

Review gate MUST запускаться только явной командой пользователя и MUST NOT
включаться автоматически для всех задач. Его отчёт является advisory и не
является approval, acceptance или решением о bundle.

#### Scenario: Пользователь явно запускает ревью

**WHEN** пользователь вызывает `/review-change <slug-or-path>`

**THEN** команда направляет указанную цель read-only reviewer'у и просит вернуть
отчёт, не принимая решение вместо человека

#### Scenario: Другой запрос не запускает review gate

**WHEN** пользователь выполняет любую задачу без явного вызова review-команды

**THEN** review gate не запускается автоматически

#### Scenario: Отчёт без findings

**WHEN** reviewer не обнаружил findings

**THEN** verdict равен `no-blockers`, а отчёт явно говорит, что это не approval

### Requirement: review-gate-permissions

Reviewer MUST быть OpenCode V2 subagent с deny-by-default permissions. Он MAY
читать файлы и использовать glob/grep, MAY загружать только skill `review-gate`
и MAY редактировать только `review/**`. Все остальные редактирования и actions
`shell`, `webfetch`, `websearch`, `subagent`, `question` и
`external_directory` MUST быть запрещены.

#### Scenario: Reviewer сохраняет локальный отчёт

**WHEN** reviewer выполняет разрешённое сохранение отчёта или реестра

**THEN** изменяемый путь находится только под `review/`

#### Scenario: Reviewer пробует запрещенное действие

**WHEN** reviewer пытается отредактировать другой путь, выполнить shell, сеть,
запустить subagent, задать интерактивный вопрос или открыть external directory

**THEN** permission policy отклоняет действие

### Requirement: review-change-target-resolution

Команда MUST принимать change slug либо локальный bundle path. Пустая,
неизвестная или недоступная цель MUST приводить к сообщению об ошибке и
прекращению ревью без угадывания цели и без интерактивного вопроса.

#### Scenario: Цель задана slug

**WHEN** пользователь передаёт существующий slug

**THEN** reviewer читает соответствующую директорию `openspec/changes/<slug>/`

#### Scenario: Цель задана path

**WHEN** пользователь передаёт существующий bundle path внутри workspace

**THEN** reviewer использует только указанную директорию

#### Scenario: Ввод отсутствует или не разрешается

**WHEN** аргумент пуст, bundle не существует или path находится вне доступной
границы workspace

**THEN** команда сообщает usage либо причину пропуска и не начинает ревью

### Requirement: review-report-contract

Каждый сохранённый отчёт MUST содержать run number, date, reviewer, model,
change, HEAD, working-tree state, прочитанные и непрочитанные inputs, verdict,
findings, вопросы, verification boundaries, staleness inputs и Boundary.
Неизвестные значения MUST быть помечены как неизвестные, а не выдуманы.

Verdict MUST быть одним из `findings`, `no-blockers`, `incomplete` и MUST NOT
использоваться как approval. Finding MUST содержать стабильный finding ID,
rule ID из checklist, severity (`blocker`, `major` или `minor`), category (`planned`, `silent-debt` или
`doc-lie`), `file:line` либо ссылку на предоставленное command evidence и
recommendation.

#### Scenario: У отчёта есть находки

**WHEN** reviewer описывает finding

**THEN** он включает все обязательные поля и evidence location, а verdict
равен `findings`

#### Scenario: Часть входов не прочитана

**WHEN** вход отсутствует, недоступен или пропущен

**THEN** он перечисляется как непрочитанный, verification boundaries ограничены,
а verdict не скрывает неполноту

#### Scenario: Граница отчёта

**WHEN** reviewer завершает отчёт

**THEN** Boundary говорит, что отчёт не является approval и reviewer не менял
tracked files (`tracked tree unchanged by this reviewer: yes`); непереданное
состояние working tree не объявляется проверенным

### Requirement: review-finding-classification

Reviewer MUST различать объявленную незавершённую работу, нераскрытый долг и
фактическое противоречие. Непомеченная `[ ]` задача сама по себе MUST NOT
становиться finding.

#### Scenario: В bundle есть незавершённый task

**WHEN** задача остаётся `[ ]` и bundle не заявляет её выполнение

**THEN** reviewer классифицирует её как planned либо отмечает в coverage, но не
объявляет дефектом только из-за checkbox

#### Scenario: Утверждение противоречит evidence

**WHEN** фактическое утверждение опровергается прочитанным файлом или переданной
command evidence

**THEN** finding получает категорию `doc-lie` и указывает доказательство

### Requirement: review-checklist-coverage

Skill MUST предоставлять фиксированный checklist со стабильными kebab-case
rule IDs для обязательных файлов, proposal scope/hypothesis, design, delta/EARS,
tasks, claims/evidence, paths, layer boundary, public docs, documented V2 fields
и explicit open questions. При конфликте `openspec/project.md` является
каноническим источником.

#### Scenario: Reviewer оценивает bundle

**WHEN** reviewer применяет checklist

**THEN** findings ссылаются на его rule IDs, а отсутствие evidence или
неоднозначность явно отражаются в coverage/questions

### Requirement: local-review-registry

Отчёты и реестр MUST находиться в локальном `review/`, который исключён из Git.
Имена отчётов MUST соответствовать
`review/YYYY-MM-DD_gate-reviewer_review-NN_<scope>.md`. Реестр MUST содержать
номер, файл, дату, reviewer, объект и указание следующего номера; его форма
основана на tracked template в skill references.

#### Scenario: Создание следующего отчёта

**WHEN** reviewer сохраняет новый отчёт

**THEN** он выбирает следующий свободный номер из локального реестра, соблюдает
имя файла, сохраняет отчёт и обновляет registry только внутри `review/`

### Requirement: review-report-staleness

Отчёт MUST перечислять все прочитанные staleness inputs. Если любой такой вход
впоследствии изменён, добавлен или удалён, отчёт MUST считаться stale и
требовать нового полного прогона.

#### Scenario: Вход изменился после отчёта

**WHEN** человек обнаруживает изменение любого staleness input

**THEN** прежний отчёт не используется как актуальное evidence и ревью
повторяется полностью

### Requirement: review-gate-fixture-and-evidence

Tracked fixture MUST находиться вне `openspec/changes/`, включать не менее шести
посаженных дефектов и `expected.md` с mapping дефектов к checklist rule IDs.
Наличие fixture само по себе MUST NOT считаться evidence успешного прогона.

#### Scenario: Проверка ожидаемых находок

**WHEN** пользователь проводит реальные slash-command прогоны на fixture

**THEN** результаты записываются только после выполнения, а не выводятся из
ожидаемого mapping

### Requirement: harness-core-boundary

Review gate MUST оставаться в harness/documentation слоях и MUST NOT создавать
зависимость между checks core и harness.

#### Scenario: Harness отсутствует

**WHEN** `.opencode/` и review documentation отсутствуют

**THEN** работа `docs.links` и checks core не меняется
