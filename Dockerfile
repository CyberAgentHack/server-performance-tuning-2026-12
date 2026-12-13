# syntax=docker/dockerfile:1

## Build
FROM golang:1.27-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY main.go ./
COPY ./pkg/. ./pkg/
# 実行するマシンの CPU に合わせてビルドする (Apple Silicon でエミュレーションを使わない)
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build -o /wsperf

## Deploy
FROM gcr.io/distroless/static-debian13

WORKDIR /

COPY --from=build /wsperf /wsperf

EXPOSE 8080

USER nonroot:nonroot

CMD ["/wsperf"]
