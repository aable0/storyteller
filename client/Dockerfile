# Production image for the web app: the static SvelteKit build served by
# Caddy, which also passes /api/* on to the Go API. Built by
# deploy/deploy.sh (on the server) and by CI. See docs/deploy.md.

# --- Build stage: compile the app into plain files in build/ ---
FROM node:24-alpine AS build
WORKDIR /app

# Install first, so this layer is cached until the lockfile changes. The
# cache mount (BuildKit) keeps npm's download cache for when it does.
COPY package.json package-lock.json .npmrc ./
RUN --mount=type=cache,target=/root/.npm npm ci

COPY . .
# Empty: the API is on the same origin, so requests go to relative
# /api/... paths. ($env/static/public needs the variable to exist.)
ARG PUBLIC_API_URL=""
ENV PUBLIC_API_URL=$PUBLIC_API_URL
RUN npm run build

# --- Run stage: Caddy serves the files ---
FROM caddy:2-alpine
COPY Caddyfile /etc/caddy/Caddyfile
COPY --from=build /app/build /srv
EXPOSE 8080
