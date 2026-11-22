# Production image for the Go API. Built by deploy/deploy.sh (on the server)
# and by CI. See docs/deploy.md.

# --- Build stage: compile a static binary ---
FROM golang:1.27-alpine AS build
WORKDIR /src

# Download modules first, so this layer is cached until go.mod/go.sum change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO off gives a static binary that runs on the tiny distroless base.
# The migrations and PDF fonts are embedded (go:embed), so the binary is
# the whole app.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /storyteller ./cmd/main.go

# --- Run stage: no shell, no package manager, runs as a non-root user ---
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /storyteller /storyteller
EXPOSE 3000
ENTRYPOINT ["/storyteller"]
