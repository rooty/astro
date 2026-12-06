#!/usr/bin/env bash
set -euo pipefail

APP_DIR="/opt/astro-service"
SERVICE_NAME="astro-service.service"
BIN_SRC="${1:-./astro-service}"

if [ "$(id -u)" -ne 0 ]; then
  echo "Запустите скрипт с правами root (sudo $0 [путь_к_бинарнику])"
  exit 1
fi

if [ ! -f "$BIN_SRC" ]; then
  echo "Бинарник не найден: $BIN_SRC"
  echo "Соберите его (go build -o astro-service ./cmd/server) или скачайте из GitHub Releases."
  exit 1
fi

if ! id -u astro >/dev/null 2>&1; then
  useradd --system --no-create-home --shell /usr/sbin/nologin astro
fi

mkdir -p "$APP_DIR/data"
install -m 0755 "$BIN_SRC" "$APP_DIR/astro-service"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
if [ ! -f "$APP_DIR/.env" ] && [ -f "$SCRIPT_DIR/../../.env.example" ]; then
  cp "$SCRIPT_DIR/../../.env.example" "$APP_DIR/.env"
  chmod 0600 "$APP_DIR/.env"
  echo "Создан $APP_DIR/.env из .env.example — при необходимости отредактируйте его."
fi

chown -R astro:astro "$APP_DIR"

install -m 0644 "$SCRIPT_DIR/$SERVICE_NAME" "/etc/systemd/system/$SERVICE_NAME"
systemctl daemon-reload
systemctl enable --now "$SERVICE_NAME"

echo "Сервис установлен и запущен. Проверить статус: systemctl status $SERVICE_NAME"
