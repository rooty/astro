# Astro Service (`astro-1`) — Project Guide & Bots

Веб-сервис на Go (`go.mod`: `astro-service`, Go 1.27.3) для астрологических расчётов, SVG-визуализации, календаря, гаданий (`/divination`) и встроенного Telegram-бота (`internal/tgbot`).

## Команда специализированных ботов (Skills)

В проекте настроены отдельные ролевые боты в `.agents/skills/`. При обращении к роли (или при делегировании задачи субагенту через `invoke_subagent`) используется соответствующий скилл:

| Бот / Роль | Скилл | Когда использовать |
| :--- | :--- | :--- |
| **Go-ревьюер** | `astro-go-reviewer` | Проверка diff, архитектуры, гонок, обработки ошибок и безопасности перед коммитом |
| **QA-тестировщик** | `astro-qa-tester` | Запуск `go test` / `go vet`, проверка граничных случаев (DST, неизвестное время, SVG, расклады) |
| **Релизёр / DevOps** | `astro-release-ops` | Подготовка релиза (`v*` теги для `.github/workflows/release.yml`), проверка `deploy/` и CI |
| **Астро-контент** | `astro-content-domain` | Работа с алгоритмами (`internal/algorithms`), трактовками (`internal/interpret`), гаданиями (`internal/divination`) и AI-промптами (`internal/ai`) |

## Основные команды

- Тесты: `go test -count=1 ./...`
- Сборка: `go build ./...`
- Локальный запуск: `go run ./cmd/server` (по умолчанию `http://localhost:8080`)
