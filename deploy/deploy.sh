#!/usr/bin/env bash
# Deploy/atualização no servidor. Uso: bash deploy/deploy.sh
# Na primeira execução cria deploy/.env com senhas aleatórias.
set -euo pipefail
cd "$(dirname "$0")"

if [ ! -f .env ]; then
  cat > .env <<ENV
DOMAIN=newlife.tiiv.com.br
POSTGRES_PASSWORD=$(openssl rand -hex 16)
APP_PASSWORD=$(openssl rand -base64 12 | tr -dc 'A-Za-z0-9' | head -c 12)
SESSION_SECRET=$(openssl rand -hex 32)
APP_PORT=8080
ENV
  chmod 600 .env
  echo ">> .env criado. Senha de acesso ao app: $(grep APP_PASSWORD .env | cut -d= -f2)"
fi

git -C .. pull --ff-only || true

# Usa o Caddy próprio só se as portas 80/443 estiverem livres (ou já forem dele).
PROFILE=""
if ! ss -ltn '( sport = :80 or sport = :443 )' | grep -q LISTEN || docker compose ps caddy 2>/dev/null | grep -q caddy; then
  PROFILE="--profile caddy"
else
  echo ">> Portas 80/443 já em uso: subindo sem Caddy. Configure o proxy existente (veja deploy/nginx-newlife.conf)."
fi

docker compose $PROFILE up -d --build
docker compose ps
