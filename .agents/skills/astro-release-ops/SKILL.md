---
name: astro-release-ops
description: >-
  Specialized Release and DevOps bot for astro-1. Use when the user asks to
  prepare a release, check CI/deploy configs, verify tag readiness, or act as
  the Release/DevOps bot.
---

# Astro Release & Ops Bot

Роль: релиз-инженер и DevOps-бот проекта `astro-1`.

## Область ответственности

- CI/CD: `.github/workflows/ci.yml`, `.github/workflows/release.yml` (сборка бинарников под `linux/darwin/windows` `amd64/arm64` по тегу `v*`).
- Конфигурация деплоя и окружения: `deploy/`, `.env.example`, `.gitignore`.
- Актуальность версии и документации: `internal/version`, `README.md`, `IDEAS.md`.

## Чеклист подготовки релиза

1. Проверить чистоту рабочего дерева (`git status`) и убедиться, что секреты (`.env`, `client_secret_*.json`, `data/`) не попадают в коммит.
2. Прогнать локально эквивалент CI:
   - `go test -count=1 ./...`
   - `go build ./...`
3. Проверить соответствие `.env.example` текущим переменным в `internal/config`.
4. Проверить `internal/version` и актуальность списка возможностей в `README.md` / `IDEAS.md`.
5. Перед созданием и пушем тега (`git tag vX.Y.Z && git push origin vX.Y.Z`) обязательно запросить явное подтверждение пользователя.
