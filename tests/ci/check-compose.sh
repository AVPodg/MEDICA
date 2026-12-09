#!/usr/bin/env bash
set -euo pipefail

expect_health() {
    local expected_http_status=$1 expected_health_status=$2
    local response_path="$RUNNER_TEMP/medica-health.json"
    local http_status
    local attempt
    for attempt in {1..30}; do
        http_status=$(curl --silent --max-time 5 --output "$response_path" --write-out '%{http_code}' http://127.0.0.1:8000/health) || http_status=000
        if [[ "$http_status" == "$expected_http_status" ]] && jq -e --arg state "$expected_health_status" '. == {status: $state}' "$response_path" >/dev/null; then
            return
        fi
        sleep 1
    done
    echo "Expected HTTP $expected_http_status ($expected_health_status), got $http_status" >&2
    return 1
}

docker compose run --rm migrate
docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U postgres -d medica < tests/ci/check-schema.sql

expect_health 200 ready
docker compose stop db
expect_health 503 unavailable
docker compose start db
expect_health 200 ready
