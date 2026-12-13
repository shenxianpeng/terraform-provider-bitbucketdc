#!/usr/bin/env bash
# Start a throwaway Bitbucket Data Center in Docker for acceptance tests.
# Needs BITBUCKET_DC_LICENSE: Atlassian's 10-user, 3-hour timebomb license for
# Bitbucket Data Center (https://developer.atlassian.com/platform/marketplace/timebomb-licenses-for-testing-server-apps/).
set -euo pipefail

: "${BITBUCKET_DC_LICENSE:?set BITBUCKET_DC_LICENSE to the Bitbucket DC timebomb license}"
IMAGE="${BITBUCKET_DC_IMAGE:-atlassian/bitbucket:latest}"
NAME="${BITBUCKET_DC_CONTAINER:-bitbucketdc-acc}"
PORT="${BITBUCKET_DC_PORT:-7990}"
ADMIN_PASSWORD="${BITBUCKET_DC_ADMIN_PASSWORD:-acc-admin-password}"

docker rm -f "$NAME" >/dev/null 2>&1 || true
docker run -d --name "$NAME" -p "$PORT:7990" \
  -e SEARCH_ENABLED=false \
  -e SETUP_DISPLAYNAME=bitbucketdc-acc \
  -e SETUP_BASEURL="http://localhost:$PORT" \
  -e SETUP_LICENSE="$(printf '%s' "$BITBUCKET_DC_LICENSE" | tr -d '\n\r ')" \
  -e SETUP_SYSADMIN_USERNAME=admin \
  -e SETUP_SYSADMIN_PASSWORD="$ADMIN_PASSWORD" \
  -e SETUP_SYSADMIN_DISPLAYNAME=Admin \
  -e SETUP_SYSADMIN_EMAILADDRESS=admin@example.test \
  "$IMAGE" >/dev/null

echo "Waiting for Bitbucket on port $PORT..."
for _ in $(seq 1 60); do
  if curl -fsS --noproxy localhost "http://localhost:$PORT/status" 2>/dev/null | grep -q RUNNING; then
    echo "Bitbucket is running."
    exit 0
  fi
  if docker logs "$NAME" 2>&1 | grep -q 'setup.license in bitbucket.properties is not valid'; then
    echo "Bitbucket rejected BITBUCKET_DC_LICENSE. Use the Bitbucket Data Center timebomb license from" >&2
    echo "https://developer.atlassian.com/platform/marketplace/timebomb-licenses-for-testing-server-apps/" >&2
    docker logs "$NAME" 2>&1 | grep -E '(WARN|ERROR).*[Ll]icense' | tail -3 >&2
    exit 1
  fi
  sleep 5
done
echo "Bitbucket did not start in time" >&2
docker logs --tail 50 "$NAME" >&2
exit 1
