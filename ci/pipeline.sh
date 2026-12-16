#!/usr/bin/env bash
set -euo pipefail

build_ip=192.168.56.11
deploy_ip=192.168.56.10
revision=$(git rev-parse HEAD)
build_dir="builds/$revision"
export COPYFILE_DISABLE=1

remote() {
    local host=$1
    shift
    ssh -o BatchMode=yes -o IdentitiesOnly=yes -o ConnectTimeout=10 \
        -o StrictHostKeyChecking=yes -o UserKnownHostsFile="$KNOWN_HOSTS" \
        -i "$SSH_KEY" "datecast@$host" "$@"
}

case "${1:-}" in
    check)
        # Send only versioned sources. The build host never receives the runtime secrets.
        git archive HEAD:datecast Dockerfile .dockerignore go.mod go.sum cmd config internal |
            remote "$build_ip" "mkdir -p $build_dir && tar -xf - -C $build_dir"
        remote "$build_ip" "cd $build_dir && bash -se" <<'CHECK'
set -eu
hostname
docker run --rm -v "$PWD:/src:ro" -w /src -v datecast-mod:/go/pkg/mod \
    -v datecast-lint:/root/.cache golangci/golangci-lint:v2.7.2 \
    golangci-lint run --default=none --enable=govet,ineffassign --timeout=10m ./...
docker run --rm -v "$PWD:/src:ro" -w /src -v datecast-mod:/go/pkg/mod \
    -v datecast-test:/root/.cache golang:1.25-alpine go test -count=1 -v ./...
CHECK
        ;;
    build)
        remote "$build_ip" "hostname && cd $build_dir && docker build -t datecast:$revision ."
        ;;
    deploy)
        remote "$deploy_ip" "hostname && mkdir -p datecast"
        remote "$build_ip" "docker save datecast:$revision" | remote "$deploy_ip" "docker load"
        git archive HEAD:datecast docker-compose.yml monitoring |
            remote "$deploy_ip" "tar -xf - -C datecast"
        remote "$deploy_ip" "cd datecast && umask 077 && cat > .env.new &&
            printf '\\nIMAGE_TAG=%s\\nBIND_IP=%s\\n' '$revision' '$deploy_ip' >> .env.new &&
            docker compose --env-file .env.new config -q && mv .env.new .env &&
            docker compose up --no-build -d --wait --wait-timeout 180 &&
            docker compose ps" < "$DEPLOY_ENV"
        ;;
    smoke)
        python3 ci/smoke.py "$deploy_ip"
        ;;
    *) echo "Usage: $0 check|build|deploy|smoke" >&2; exit 2 ;;
esac
