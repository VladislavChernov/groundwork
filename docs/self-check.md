# Self-check

`groundwork self-check` проверяет собственные repository-owned profiles и
fixtures проекта. Он запускается только явно и не является скрытым режимом
пользовательской команды `groundwork docs.links`.

```sh
groundwork self-check --manifest path/to/self-check-manifest.json
```

Путь к manifest всегда передаёт владелец конкретного репозитория. Путь
`internal/testdata/selfcheck/manifest.json` используется только в CI самого
`groundwork` и не является CLI default или встроенным repository path.

Manifest содержит cases с root-relative путями к profile и expected JSON.
Self-check сравнивает exit code, status, полный result JSON и optional reference
expectations. При mismatch он выдаёт стабильный JSON с failing cases и не
переписывает profile, fixture или expected files.

Первый manifest покрывает clean, findings, preflight, approval и token-boundary
cases из `internal/testdata/docslinks`. Внешние репозитории и сетевые источники
не используются. CI запускает этот manifest отдельным job.

Self-check остаётся подкомандой единого CLI `groundwork`, а не отдельным
релизным бинарником, и не входит в bootstrap-каталог частей harness. В v0.4.0
поведение `self-check` не изменилось: релизный архив содержит только
`groundwork` и `groundwork-ci-watch` на каждую цель.

Для нового profile/fixture maintainer должен добавить positive case и expected
result, а при изменении контракта — намеренно broken expected case. LLM может
подготовить draft case, но человек проверяет paths, expected JSON и scope;
self-check не вызывает LLM и не исправляет расхождения автоматически.
