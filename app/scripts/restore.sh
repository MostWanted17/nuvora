#!/bin/sh
# Restauro de uma cópia criada por scripts/backup.sh.
#
#   scripts/restore.sh caminho/nuvora-AAAAMMDD-HHMMSS.tar.gz
#
# ATENÇÃO: substitui a base de dados, a configuração e a pasta ./dados actuais.
set -eu

[ $# -eq 1 ] || { echo "uso: $0 ficheiro.tar.gz" >&2; exit 2; }
cd "$(dirname "$0")/.."
archive=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
[ -f "$archive" ] || { echo "não encontrado: $archive" >&2; exit 1; }

docker compose stop nuvora
trap 'docker compose start nuvora >/dev/null' EXIT
[ -f .env ] && . ./.env
mkdir -p "${NUVORA_DATA_DIR:-./dados}"
dados=$(cd "${NUVORA_DATA_DIR:-./dados}" && pwd)

docker run --rm \
  -v nuvora_nuvora-database:/restore/database \
  -v nuvora_nuvora-config:/restore/config \
  -v "$dados":/restore/dados \
  -v "$archive":/in.tar.gz:ro \
  busybox:1.37.0-musl sh -c '
    set -e
    for d in database config dados; do find /restore/$d -mindepth 1 -delete; done
    tar xzf /in.tar.gz -C /restore
    chown -R 1000:1000 /restore/database /restore/config /restore/dados'

echo "Restauro concluído a partir de $archive"
