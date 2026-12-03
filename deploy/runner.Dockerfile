# The sandbox for the "debug a codebase" interview practice (#351): runs a
# user's code against a project's tests. The container has no network
# (network_mode: none in docker-compose.yml) and holds no secrets; the API
# reaches it through a Unix socket on a shared volume. Each run is its own
# unprivileged user with resource limits (see internal/debugrun/runner.go).
FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
ARG COMMIT=unknown
RUN CGO_ENABLED=0 go build -trimpath \
      -ldflags="-s -w -X wera/internal/buildinfo.Version=${VERSION} -X wera/internal/buildinfo.Commit=${COMMIT}" \
      -o /out/wera ./cmd/wera

FROM alpine:3.24
RUN apk add --no-cache nodejs python3 tzdata ca-certificates \
 && apk add --no-cache --virtual .build npm \
 && mkdir -p /opt/node && cd /opt/node \
 && npm init -y >/dev/null && npm install --omit=dev --no-audit --no-fund express@4.21.2 \
 && apk del .build && rm -rf /root/.npm \
 && python3 -m venv /opt/py \
 && /opt/py/bin/pip install --no-cache-dir "django==5.2.*" "pytest==8.3.*" "pytest-django==4.9.*" \
 && mkdir -p /work /run/wera-runner && chmod 0711 /work /run/wera-runner
COPY --from=build /out/wera /app/wera
ENV NODE_PATH=/opt/node/node_modules
ENTRYPOINT ["/app/wera"]
CMD ["runner"]
