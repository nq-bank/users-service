# Contributing — users-service

Спасибо за вклад! Работаем по **GitHub Flow** и **Conventional Commits**.

## GitHub Flow

1. `main` всегда в рабочем состоянии (собирается, тесты зелёные).
2. Отвечаешь ветку от актуального `main`: `feat/<short-name>`, `fix/<short-name>`, `docs/<short-name>`, `chore/<short-name>`.
3. Вносишь изменения небольшими логичными коммитами (см. ниже).
4. Открываешь Pull Request в `main`: что сделано, зачем, как проверено; ссылка на задачу/issue, если есть.
5. PR проходит CI (`go test ./...`, сборка образа при теге) и ревью (минимум 1 апрув).
6. Мерж — squash-merge, ветка удаляется. Прямые пуши в `main` запрещены.

## Conventional Commits

Формат: `<type>[optional scope]: <description>`

Типы: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`.

Примеры:

```
feat(handler): validate email on CreateUser
fix(store): guard map with RWMutex on List
test(handler): cover NotFound case
ci: pin setup-go to 1.23
```

Правила: повелительное наклонение («add», не «added»), ≤ 72 символов, без точки в конце. Тело коммита — подробности и мотивы; ломающие изменения — `BREAKING CHANGE:` в футере или `feat!:`.

## Специфика этого репозитория

- Контракт не живёт здесь: `.proto` и `gen/` — только в `proto-contracts`; версия зависимости в `go.mod` обновляется отдельным PR (`go.mod` требует `proto-contracts v1.0.0`).
- Перед PR: `just build && just test` (и при изменениях в сборке — `just docker`).
- Релиз: git-тег `vX.Y.Z` на `main` запускает CI и публикует `ghcr.io/nq-bank/users-service:<tag>`.
- Не коммитить секреты и `token.txt`.
