# Multi-stage build: Node builds the Nuxt UI into internal/web/static, Go
# embeds it and compiles the server, distroless ships only the binary.

# --- UI stage: generate the SPA and copy it into internal/web/static ---------
FROM node:22-alpine AS ui
WORKDIR /src

# Install dependencies first so the layer is cached independently of source.
# The glob makes the lockfile optional; without it, fall back to `npm install`.
COPY web/package.json web/package-lock.json* ./web/
RUN if [ -f web/package-lock.json ]; then npm --prefix web ci; else npm --prefix web install; fi

COPY web/ ./web/
# `npm run build` runs `nuxt generate` then scripts/copy-to-static.mjs, which
# writes /src/internal/web/static (creating the parent dir if needed).
RUN npm --prefix web run build
RUN test -f /src/internal/web/static/index.html

# --- Go stage: embed the static dir and build a static binary ----------------
FROM golang:{{.GoVersion}}-alpine AS build
WORKDIR /src

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
COPY --from=ui /src/internal/web/static /src/internal/web/static

RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/{{.AppName}} ./cmd/{{.AppName}}

# --- Final stage: distroless ------------------------------------------------
FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/{{.AppName}} /{{.AppName}}
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/{{.AppName}}"]
