# Delta: ci-watcher

## MODIFIED Requirements

### Requirement: ci-watcher-run-discovery

Watcher MUST находить GitHub Actions run по точному совпадению имени workflow, `head_sha` = переданному SHA и выбранному `event` (по умолчанию `pull_request`), с ограниченным discovery-таймаутом и polling. Поиск MUST проходить страницы ответа, пока не получены все результаты по `total_count`, не получена пустая страница или не достигнут предел в 1000 результатов, установленный GitHub для фильтров `event` и `head_sha`. Если на первой странице нет подходящего run, watcher MUST NOT считать поиск исчерпанным, пока остаются страницы в пределах этого предела. Превышение предела без исчерпания ответа MUST давать явную ошибку, а не неполный результат. Run разных событий для одного SHA MUST NOT смешиваться. При нескольких совпадающих run выбор MUST быть детерминированным (самый новый по времени создания, при равенстве — по `run_id`). Отсутствие run до истечения таймаута MUST давать `timeout`, а не success.

#### Scenario: Задержанное появление run

**WHEN** после push run ещё не создан, но появляется в пределах `discovery_timeout_minutes`

**THEN** watcher MUST продолжить polling и подхватить run с точным SHA, workflow и event

#### Scenario: Два run на один push

**WHEN** для одного SHA существуют run с event `push` и run с event `pull_request`

**THEN** watcher MUST выбрать только run с event из конфига (по умолчанию `pull_request`) и MUST NOT смешивать jobs из разных run

#### Scenario: Run не появился

**WHEN** discovery-таймаут истёк, а подходящий run не найден

**THEN** результат MUST иметь состояние `timeout`, код возврата `1` и диагностическое сообщение, а watcher MUST NOT ждать бесконечно

#### Scenario: PR head ещё не совпал с SHA

**WHEN** задан PR и `wait_for_head_seconds > 0`, а head PR ещё не равен переданному SHA

**THEN** watcher MUST ждать совпадения в пределах таймаута

**AND** при истечении таймаута MUST вернуть не-success

#### Scenario: Run находится на следующей странице

**WHEN** подходящий run отсутствует на первой странице ответа GitHub, но присутствует на последующей странице в пределах 1000 результатов

**THEN** watcher MUST загрузить эту страницу и рассматривать run наравне с остальными совпадающими результатами

#### Scenario: Пагинация исчерпана или достигла предела

**WHEN** GitHub возвращает пустую страницу или собраны все записи по `total_count`

**THEN** watcher MUST завершить пагинацию без дополнительных запросов

**WHEN** после десяти страниц по 100 записей API сообщает, что результаты ещё остались

**THEN** watcher MUST вернуть явную ошибку API discovery и MUST NOT выдавать неполный список как завершённый
