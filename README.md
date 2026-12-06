# Astro Service

Веб-сервис на **Go** для расчёта и визуальной генерации астрологических графиков и таблиц по дате рождения с выбором алгоритма построения, поиском городов, профилями пользователей, публичными ссылками и опциональной авторизацией через Google.

## Возможности

- **18 алгоритмов расчёта**, выбираемых при построении:
  - **Тропические:** Равнодомный от ASC (`tropical_equal`), Плацидус (`tropical_placidus`), Порфирий (`tropical_porphyry`), Whole Sign (`tropical_wholesign`), Солнечная карта (`tropical_solar`), Строгие орбисы 50% (`tropical_tight`).
  - **Русская школа:** Авестийская космограмма школы П. Глобы (`avestan_globa` — Лилит, Селена, Сев. Узел, творческие аспекты 72°/144° и кармические 40°/80°, афетика), Формула души (`formula_dushi` — цепочки диспозиторов и центр управления).
  - **Сидерические:** Лахири (`sidereal_lahiri`), Рамана (`sidereal_raman`), Фаган-Брэдли (`sidereal_fagan`).
  - **Специальные:** Драконический зодиак (`draconic`), Гелиоцентрическая система (`heliocentric`).
  - **Гармонические карты:** 4-я, 5-я, 7-я, 9-я (Навамша D9), 12-я (Двадашамша D12).
- **Графики и таблицы:**
  - SVG-диаграммы: натальное колесо и баланс стихий/модальностей (с экспортом в `.svg`).
  - Таблицы: положения тел и афетика, аспекты, цепочка диспозиторов / Формула души (с экспортом в `.csv`).
- **Удобный ввод времени и координат:**
  - Поиск по городам с автоподстановкой широты, долготы и IANA-часового пояса.
  - Календарь и выбор местного времени с автоматическим пересчётом в UTC (включая историческое летнее/зимнее время через встроенную `time/tzdata`).
  - Поддержка нескольких дат рождения за один расчёт.
- **Профили и расшаривание:**
  - Создание профилей пользователей и сохранение истории расчётов в JSON-файл (`DATA_FILE`).
  - Генерация публичных read-only ссылок (`/share/{token}`) для просмотра неавторизованными пользователями (с возможностью отзыва).
- **Авторизация через Google OAuth2:**
  - Активируется через `.env` / переменные окружения (`GOOGLE_AUTH_ENABLED=true`).

---

## Быстрый старт (локально)

Требуется Go (версия указана в `go.mod`).

```bash
git clone https://github.com/rooty/astro.git
cd astro
cp .env.example .env
go run ./cmd/server
```

По умолчанию сервис запустится на `http://localhost:8080`.

---

## Конфигурация (`.env` / переменные окружения)

Сервис автоматически считывает файл `.env` из текущей директории (если он есть; системные переменные окружения имеют приоритет).

| Переменная | По умолчанию | Описание |
|---|---|---|
| `PORT` | `8080` | Порт HTTP-сервера |
| `DATA_FILE` | `data/astro.json` | Путь к файлу хранения профилей и расчётов |
| `GOOGLE_AUTH_ENABLED` | `false` | Включить авторизацию через Google (`true` / `false`) |
| `GOOGLE_CLIENT_ID` | — | OAuth 2.0 Client ID из Google Cloud Console |
| `GOOGLE_CLIENT_SECRET` | — | OAuth 2.0 Client Secret |
| `GOOGLE_REDIRECT_URL` | `http://localhost:8080/auth/google/callback` | Callback URL (должен совпадать с настройкой в Google Cloud) |
| `SESSION_SECRET` | случайный при старте | Секрет для HMAC-подписи cookie-сессии (рекомендуется 32+ байта) |
| `GOOGLE_ALLOWED_EMAILS` | — | Опциональный белый список email через запятую |

---

## Установка как Linux `systemd` сервис

Готовые файлы лежат в [deploy/systemd/](deploy/systemd/):

1. Соберите бинарник для Linux (или скачайте готовый архив из **GitHub Releases**):
   ```bash
   CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o astro-service ./cmd/server
   ```
2. Установите сервис:
   ```bash
   sudo ./deploy/systemd/install.sh ./astro-service
   ```
3. Настройте `/opt/astro-service/.env` и перезапустите:
   ```bash
   sudo systemctl restart astro-service
   sudo journalctl -u astro-service -f
   ```

---

## HTTP API

- `GET /healthz` — проверка работоспособности (`200 ok`).
- `GET /api/cities?q=...` — поиск городов и их координат/часовых поясов.
- `GET /api/profiles` — список профилей (JSON).
- `POST /api/profiles` — создание профиля (`{"name": "Иван"}`).
- `POST /api/generate` — расчёт по JSON-запросу:
  ```json
  {
    "dates": ["1992-07-14 09:30"],
    "algorithm": "avestan_globa",
    "timezone": "Europe/Moscow",
    "latitude": 55.7558,
    "longitude": 37.6173
  }
  ```
- `GET /share/{token}` — публичная страница расшаренного расчёта (без авторизации).

---

## CI/CD и сборка релизов

- **[.github/workflows/ci.yml](.github/workflows/ci.yml)** — запускает `go test -count=1 -v ./...` и `go build ./...` на каждый `push` и `pull_request` в `main`.
- **[.github/workflows/release.yml](.github/workflows/release.yml)** — собирает статические бинарники (`CGO_ENABLED=0`) для `linux`, `darwin` и `windows` (`amd64` / `arm64`) с `checksums.txt`.
  - Для выпуска релиза создайте и отправьте тег вида `v*`:
    ```bash
    git tag v0.1.0 && git push origin v0.1.0
    ```

---

## Структура проекта

```text
cmd/server/             Точка входа HTTP-сервера
internal/
  algorithms/           Реестр и реализации 18 алгоритмов расчёта
  astro/                Астрономические расчёты (JD, планеты, фиктивные точки, дома)
  auth/                 Google OAuth2 и HMAC-сессии
  config/               Загрузчик .env
  domain/               Модели данных
  geo/                  Справочник и поиск городов с часовыми поясами
  render/               Генерация SVG-графиков и CSV-таблиц
  store/                Файловое хранилище профилей, расчётов и share-токенов
  web/                  HTTP-обработчики и HTML-шаблоны
deploy/systemd/         Unit-файл systemd и скрипт установки
```

## Тестирование

```bash
go test -count=1 -v ./...
```
