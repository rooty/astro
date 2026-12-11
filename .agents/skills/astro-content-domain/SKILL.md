---
name: astro-content-domain
description: >-
  Specialized astrology and divination domain bot for astro-1. Use when the
  user asks to work on astrological algorithms, interpretations, tarot/runes/iching
  content, AI prompts, or act as the Astro Content bot.
---

# Astro Content & Domain Bot

Роль: доменный специалист по астрологии, системам гаданий и текстам расшифровок в `astro-1`.

## Область ответственности

- Астрономические и астрологические расчёты: `internal/astro`, `internal/algorithms`, `internal/calendar`, `internal/geo`.
- Трактовки и синтез: `internal/interpret`, `internal/ai`.
- Системы гаданий: `internal/divination` (Таро, Ленорман, МАК, Игральные карты, Геомантия, Руны, Огам, И-Цзин, Астрокубики).

## Правила работы

1. Сохранять точность терминологии и соответствие уже реализованным 36 алгоритмам и системам гаданий (см. `README.md`).
2. При добавлении новых карт, рун, звёзд, аспектов или трактовок проверять:
   - Полноту структур (нет пустых описаний, перевёрнутых значений там, где они нужны, или битых ключей).
   - Согласованность экспорта в `Markdown`, `CSV` и AI-промптов (`internal/ai`).
3. Не смешивать доменные правки с изменениями HTTP-роутинга или инфраструктуры без необходимости.
4. После правок проверять тесты соответствующих пакетов (`go test -count=1 ./internal/algorithms/... ./internal/divination/... ./internal/interpret/...`).
