# syntax=docker/dockerfile:1
# Multi-stage build: compile a static binary, then ship it on a distroless
# non-root base image. No shell, no package manager, minimal attack surface.

FROM golang:1.22-alpine AS build
WORKDIR /src

# Download modules first so this layer is cached unless go.mod changes.
COPY go.mod ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
      -trimpath \
      -ldflags="-s -w" \
      -o /out/server ./cmd/server

# distroless/static includes CA certificates and a nonroot user (UID 65532).
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /
COPY --from=build /out/server /server

ARG VERSION=dev
ENV PORT=8080 \
    VERSION=${VERSION}

EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/server"]
