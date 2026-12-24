#!/bin/sh
# Run against a locally built image; never touches deployed containers or volumes.
set -eu
image=${1:?usage: sh scripts/test-container-bootstrap.sh IMAGE}
container=
cleanup() {
    if [ -n "$container" ]; then
        docker rm -fv "$container" >/dev/null
        container=
    fi
}
trap cleanup EXIT
trap 'exit 1' INT TERM
wait_ready() {
    attempt=0
    until docker exec "$container" wget -q -O /dev/null http://127.0.0.1:8080/health/ready; do
        attempt=$((attempt + 1))
        if [ "$attempt" -ge 30 ]; then
            docker logs "$container"
            return 1
        fi
        sleep 1
    done
}
for scenario in default custom separate; do
    if [ "$scenario" = default ]; then
        database=/var/lib/jkb/jkb.sqlite
        set -- --mount type=volume,destination=/var/lib/jkb
    else
        database=/data/board.sqlite
        set -- --mount type=volume,destination=/data \
            -e JKB_DATABASE_PATH="$database" -e JKB_STORAGE_PATH=/data/files
    fi
    if [ "$scenario" = separate ]; then
        set -- --mount type=volume,destination=/data \
            -e JKB_DATABASE_PATH="$database" -e JKB_STORAGE_PATH=/var/lib/jkb/files
    fi
    container=$(docker run -d --network none "$@" "$image")
    wait_ready
    docker exec "$container" test -f "$database"
    owner=$(docker exec "$container" stat -c '%u:%g %a' "$database")
    [ "$owner" = '10001:10001 600' ]
    docker exec "$container" sh -ec 'test ! -e /usr/local/bin/jkb-admin; test ! -e /usr/local/bin/jkb-migrate'
    docker exec "$container" jkb admin user add --help
    docker exec "$container" jkb migrate up
    # Restart must retain the schema and allow the same explicit command again.
    docker restart "$container" >/dev/null
    wait_ready
    docker exec "$container" jkb migrate up
    cleanup
    echo "PASS: $scenario database bootstrap and restart"
done
