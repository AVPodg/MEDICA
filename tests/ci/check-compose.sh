#!/usr/bin/env bash
set -euo pipefail

expect_health() {
    local expected_code=$1 expected_body=$2
    local body="$RUNNER_TEMP/medica-health.json"
    local status
    for attempt in {1..30}; do
        status=$(curl --silent --max-time 5 --output "$body" --write-out '%{http_code}' http://127.0.0.1:8000/health) || status=000
        if [[ "$status" == "$expected_code" ]] && jq -e --arg state "$expected_body" '. == {status: $state}' "$body" >/dev/null; then
            return
        fi
        sleep 1
    done
    echo "Expected HTTP $expected_code ($expected_body), got $status" >&2
    return 1
}

docker compose run --rm migrate
docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U postgres -d medica < tests/ci/check-schema.sql

expect_health 200 ready
docker compose stop db
expect_health 503 unavailable
docker compose start db
expect_health 200 ready
