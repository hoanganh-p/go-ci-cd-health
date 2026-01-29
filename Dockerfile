# Stage 1: Build
FROM golang:1.22-alpine AS builder

ARG VERSION=dev
ARG COMMIT=none
ARG BUILD_TIME=unknown

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build \
    -ldflags="-X 'github.com/hoanganh.p/go-ci-cd-health/internal/version.Version=${VERSION}' \
              -X 'github.com/hoanganh.p/go-ci-cd-health/internal/version.Commit=${COMMIT}' \
              -X 'github.com/hoanganh.p/go-ci-cd-health/internal/version.BuildTime=${BUILD_TIME}'" \
    -o app ./cmd/server

# Stage 2: Runtime
FROM alpine:3.19

WORKDIR /app

RUN apk --no-cache add ca-certificates

COPY --from=builder /app/app .

EXPOSE 8080

CMD ["./app"]