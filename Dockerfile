# The website is arch-independent, so build it once on the runner.
FROM --platform=$BUILDPLATFORM node:24-alpine AS frontend

WORKDIR /app

COPY frontend/package.json frontend/package-lock.json ./

RUN --mount=type=cache,target=/root/.npm \
    npm ci --ignore-scripts

COPY frontend/ ./

RUN npx nuxt generate


FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS build

WORKDIR /build

COPY go.mod go.sum ./

RUN go mod download

COPY . .
COPY --from=frontend /app/.output/public ./frontend/dist

ARG TARGETOS
ARG TARGETARCH

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg \
    CGO_ENABLED=0 \
    GOOS=$TARGETOS \
    GOARCH=$TARGETARCH \
    go build -trimpath -o campfire-tools github.com/topi314/campfire-tools

FROM alpine

COPY --from=build /build/campfire-tools /bin/campfire-tools

ENTRYPOINT ["/bin/campfire-tools"]

CMD ["-config", "/var/lib/config.toml"]
