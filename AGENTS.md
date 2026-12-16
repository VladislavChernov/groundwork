# Project instructions

- Для явного ревью OpenSpec change запусти `/review-change <slug-or-path>`; ревью не запускается автоматически.
- Если решение, merge или delivery зависит от CI, обязательно загрузи skill `ci-watcher` и запусти `/ci-watch -Repository <owner/name> -PullRequest <number> -Sha <sha>` после push.
- Дождись итогового состояния watcher перед заявлением о CI success, merge или delivery acceptance; ручной API snapshot не заменяет watcher.
- Для автоматического запуска после push установи hooks командой `powershell -File scripts/install-hooks.ps1`; pre-push hook запускает watcher фоновым процессом и пишет отчёт в `.git/ci-watch/`, но не заменяет обязательный `/ci-watch` перед merge.
