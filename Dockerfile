# syntax=docker/dockerfile:1
FROM golang:1.26-alpine@sha256:111d79159b2326f7e80c4a4706e1ba166acb0e2611df853955f3621828cd49e8 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -tags netgo -ldflags="-s -w -extldflags '-static'" -o /out/app .

FROM gcr.io/distroless/static-debian12:nonroot@sha256:b7ebc675e6df3e26840de28a9d119969806b5542902111bfd111964d0930c08a

# Ensure container runs as non-root
USER nonroot:nonroot

COPY config.yaml /config.yaml
COPY --from=build /out/app /app
EXPOSE 8080
ENTRYPOINT ["/app"]
