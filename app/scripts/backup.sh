#!/bin/sh
# Cópia de segurança da NUVORA: base de dados, configuração e ficheiros
# (pasta ./dados ou NUVORA_DATA_DIR, também lida do ficheiro .env).
#
#   scripts/backup.sh [pasta-destino]      (por omissão ./backups)
#
# Pára o contentor durante a cópia para a base de dados ficar consistente e
# volta a arrancá-lo no fim. Gera nuvora-AAAAMMDD-HHMMSS.tar.gz.
# Cifre o ficheiro antes de o guardar fora desta máquina (ex.: age, gpg).
set -eu

cd "$(dirname "$0")/.."
dest=${1:-./backups}
mkdir -p "$dest"
dest=$(cd "$dest" && pwd)
name="nuvora-$(date +%Y%m%d-%H%M%S).tar.gz"
[ -f .env ] && . ./.env
dados=$(cd "${NUVORA_DATA_DIR:-./dados}" && pwd)

docker compose stop nuvora
trap 'docker compose start nuvora >/dev/null' EXIT

docker run --rm \
  -v nuvora_nuvora-database:/backup/database:ro \
  -v nuvora_nuvora-config:/backup/config:ro \
  -v "$dados":/backup/dados:ro \
  -v "$dest":/out \
  busybox:1.37.0-musl tar czf "/out/$name" -C /backup database config dados

echo "Cópia criada: $dest/$name"
