# Production image for the Go API. Built by deploy/deploy.sh (on the server)
# and by CI. See docs/deploy.md.

# --- Build stage: compile a static binary ---
# Keep the Go version in step with .github/workflows/ci.yml.
FROM golang:1.27-alpine AS build
WORKDIR /src

# Download modules first, so this layer is cached until go.mod/go.sum change.
# The cache mounts (BuildKit) keep Go's module and build caches between
# builds, so a code change only recompiles what changed instead of every
# dependency. They aren't part of the image.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
# CGO off gives a static binary that runs on the tiny distroless base.
# The migrations and PDF fonts are embedded (go:embed), so the binary is
# the whole app.
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /storyteller ./cmd/main.go

# --- Run stage: no shell, no package manager, runs as a non-root user ---
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /storyteller /storyteller
EXPOSE 3000
ENTRYPOINT ["/storyteller"]
