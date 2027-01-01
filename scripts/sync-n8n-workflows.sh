#!/usr/bin/env bash
# Import n8n/workflows/*.json into the running n8n container.
# From this laptop: rsync then SSH. On the VM: import only.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
REMOTE_HOST="${N8N_SSH_HOST:-oci-ai-workers}"
REMOTE_DIR="${N8N_REMOTE_DIR:-/home/cursor/ai-workers}"
# Execute Workflow refuses inactive children. Webhooks also stay dark after import.
# filesPlace0000001, delayApply0000001, opsTelegram00001, and acadTelegram00001 stay unpublished.
# Ops and Academy Telegram inbound is Go. Do not republish those ids (n8n would steal the webhook).
DEFAULT_PUBLISH="paystackPaid000001,custWhatsApp0001,inbdEmailImap0001,booksWriteDoc0001,crmUpsertCont0001,emailOutbox000001,adsPlace00000001,adsPrune00000001,adsGa4Daily00001,commWeeklyPing01,commScholDaily01,commEngageDaily01,commEngageAirtime1,deliveryDaily00001,pmNotesFathom00001,seoGa4Daily00001,seoGscDaily00001,socialCycle000001"
PUBLISH="${N8N_PUBLISH:-$DEFAULT_PUBLISH}"

instance_field() {
  python3 - "$1" "$2" <<'PY'
import json, sys
print(json.load(open(sys.argv[1])).get(sys.argv[2]) or "")
PY
}

# n8n 2.x import --userId tries to re-own credentials/workflows and dies when they
# already belong to that user ("can't be re-owned"). --projectId is the 2.x owner.
# Re-own on an existing id is an update, not a failure.
import_one() {
  local cpath="$1"
  local project_id="$2"
  local out st=0
  if [[ -n "$project_id" ]]; then
    out="$(docker compose exec -T n8n n8n import:workflow --input="$cpath" --projectId="$project_id" 2>&1)" || st=$?
  else
    out="$(docker compose exec -T n8n n8n import:workflow --input="$cpath" 2>&1)" || st=$?
  fi
  printf '%s\n' "$out"
  if [[ "$st" -eq 0 ]]; then
    return 0
  fi
  if [[ "$out" == *"can't be re-owned"* ]]; then
    echo "already owned; retry $cpath without owner flags" >&2
    if ! docker compose exec -T n8n n8n import:workflow --input="$cpath"; then
      echo "still owned; $cpath already on this instance" >&2
    fi
    return 0
  fi
  return "$st"
}

import_on_this_host() {
  local root="$1"
  local project_id
  project_id="$(instance_field "$root/n8n/instance.json" projectId)"
  cd "$root"

  if ! docker compose exec -T n8n test -d /home/node/workflows; then
    echo "n8n container is missing /home/node/workflows. Recreate n8n after updating docker-compose.yml." >&2
    exit 1
  fi

  local f base
  for f in "$root/n8n/workflows/"*.json; do
    base="$(basename "$f")"
    echo "import $base"
    import_one "/home/node/workflows/$base" "$project_id"
  done

  if [[ -n "$PUBLISH" ]]; then
    IFS=',' read -r -a ids <<< "$PUBLISH"
    for id in "${ids[@]}"; do
      [[ -z "$id" ]] && continue
      docker compose exec -T n8n n8n publish:workflow --id="$id"
    done
  fi

  # CLI import/publish writes Postgres but does not bind webhooks in the running
  # process (n8n#2155). Restart so Telegram/WhatsApp triggers actually listen.
  restart_n8n_for_webhooks

  docker compose exec -T n8n n8n list:workflow
}

crash_stale_n8n_executions() {
  # Restart leaves status=running rows. n8n then resumes them and Telegram
  # Send waits behind a pile of Files/Delay jobs. Wait-node jobs are
  # status=waiting and are left alone.
  if [[ ! -f .env ]] || ! command -v psql >/dev/null; then
    echo "skip crashing stale n8n executions (no .env or psql)" >&2
    return 0
  fi
  set +u
  # shellcheck disable=SC1091
  . ./.env
  set -u
  PGPASSWORD="${POSTGRES_PASSWORD:-}" psql -h 127.0.0.1 -U "${POSTGRES_USER:-n8n}" -d "${POSTGRES_DB:-n8n}" -v ON_ERROR_STOP=1 \
    -c "UPDATE execution_entity SET status = 'crashed', \"stoppedAt\" = NOW() WHERE status = 'running';"
}

restart_n8n_for_webhooks() {
  echo "stop n8n, crash leftover running executions, start so webhooks bind"
  docker compose stop n8n
  crash_stale_n8n_executions || true
  docker compose start n8n
  local i code=""
  for i in $(seq 1 45); do
    if docker compose exec -T n8n wget -qO- http://127.0.0.1:5678/healthz >/dev/null 2>&1; then
      break
    fi
    sleep 2
  done
  # healthz is up before Start Active Workflows. 403 = Telegram secret check
  # (hook is live). 404 = still unregistered.
  for i in $(seq 1 30); do
    code="$(curl -sS -o /dev/null -w '%{http_code}' -X POST http://127.0.0.1:5678/webhook/telegram-ops/webhook \
      -H 'Content-Type: application/json' -d '{}' --max-time 5 || true)"
    if [[ "$code" == "403" || "$code" == "200" || "$code" == "201" ]]; then
      echo "ops Telegram webhook bound (HTTP $code)"
      return 0
    fi
    sleep 2
  done
  echo "ops Telegram webhook still HTTP ${code:-none} after restart" >&2
}

on_vm() {
  [[ -d /home/cursor/ai-workers/n8n/workflows ]] && [[ "$(id -un)" == "cursor" ]]
}

if on_vm; then
  import_on_this_host /home/cursor/ai-workers
  exit 0
fi

rsync -az --delete \
  -e "ssh -o BatchMode=yes" \
  "$ROOT/n8n/" \
  "${REMOTE_HOST}:${REMOTE_DIR}/n8n/"
rsync -az \
  -e "ssh -o BatchMode=yes" \
  "$ROOT/scripts/sync-n8n-workflows.sh" \
  "${REMOTE_HOST}:${REMOTE_DIR}/scripts/sync-n8n-workflows.sh"

ssh -o BatchMode=yes "$REMOTE_HOST" "chmod +x ${REMOTE_DIR}/scripts/sync-n8n-workflows.sh && N8N_PUBLISH=$(printf '%q' "$PUBLISH") ${REMOTE_DIR}/scripts/sync-n8n-workflows.sh"
