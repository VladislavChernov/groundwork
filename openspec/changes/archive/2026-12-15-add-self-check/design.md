# Design: self-check repository-owned cases

## Граница решения

Self-check — отдельный режим проверки собственных контрактных материалов
`groundwork`. Он потребляет уже существующий pipeline `docs.links`, но core
проверок не зависит от self-check. Пользовательский scan не выполняет self-check
неявно.

## Логическая модель

Manifest содержит версию формата и список cases. Каждый case объявляет:

- стабильный identifier;
- путь к approved или draft profile;
- repository root/context для case;
- ожидаемый exit code и верхнеуровневый status;
- ожидаемый result JSON либо ссылку на него;
- optional reference expectations для проверки counters/statuses;
- краткое описание проверяемого контракта.

Case должен быть полностью root-relative и не должен обращаться к внешнему
репозиторию или абсолютному пути. Путь к profile, expected result и fixture
должен существовать; ошибка manifest или недоступный input считается failure
self-check.

## Поведение

1. Команда получает manifest только через явный флаг.
2. Manifest валидируется до запуска cases.
3. Cases выполняются детерминированно в порядке, заданном стабильным manifest
   contract; результат фиксирует каждый case.
4. Для каждого case pipeline запускается в изолированном fixture context.
5. Self-check сравнивает только контрактные поля: expected exit/status/errors,
   findings, families, summary, excluded sources и optional references.
6. Диагностические сообщения могут содержать diff, но не должны менять expected
   files.
7. При полном успехе команда возвращает `0`; при mismatch или invalid manifest
   возвращает ненулевой код и сообщает failing cases. Автоматическое исправление
   запрещено.

## Стабильность и границы

- порядок cases, findings и diagnostics детерминирован;
- machine-readable output self-check не изменяет `docs.links` result schema;
- timestamps, абсолютные пути и machine-specific data не входят в сравнение;
- self-check не записывает в repository и не изменяет profile approval;
- обычные exit codes `groundwork docs.links` остаются самостоятельным контрактом.

## CI и authoring

CI запускает self-check на repository-owned manifest и fixtures. Failure self-check
блокирует merge. Human/LLM authoring guide может рекомендовать добавлять case для
нового profile/fixture, но core не вызывает LLM и не создаёт case автоматически.

## Решения для первого среза

- Self-check пишет стабильный JSON-результат в stdout; человекочитаемая
  диагностика может дублироваться в stderr. JSON self-check является отдельным
  контрактом и не изменяет `docs.links` result schema.
- Manifest cases используют полные expected JSON и optional
  `expected_references`; компактные assertions не входят в первый срез.
- Первый repository-owned manifest покрывает существующие docs.links fixture
  cases: clean, findings, invalid/preflight и approval cases. Внешние
  portability profiles и сетевые источники не включаются.

Эти решения являются частью предлагаемого контракта и требуют contract
acceptance до реализации.
