# Multi-stage build for a single Saldo service module.
#
# Build context MUST be the repo root so the shared `api/` and `pkg/` modules
# (referenced via `replace ../../...`) are available. Select the service with
# the SERVICE build arg, e.g.:
#   docker build -f deploy/compose/Dockerfile --build-arg SERVICE=identity -t saldo-identity .
#
# Each service is built standalone with GOWORK=off, proving the per-module
# replace directives are self-sufficient without the workspace file.
FROM golang:1.26-alpine AS build
ARG SERVICE
WORKDIR /src

# The replace directives resolve to ../../api and ../../pkg, so the on-disk
# layout under /src must mirror the repo.
COPY pkg/ ./pkg/
COPY api/ ./api/
COPY services/${SERVICE}/ ./services/${SERVICE}/

WORKDIR /src/services/${SERVICE}
ENV GOWORK=off
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/app ./cmd/${SERVICE}

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/app /usr/local/bin/app
# Non-root for safety.
RUN adduser -D -u 10001 saldo
USER saldo
ENTRYPOINT ["/usr/local/bin/app"]
