# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod ./
COPY main.go ./
COPY pkg ./pkg
RUN CGO_ENABLED=0 go build -o /external-api

FROM gcr.io/distroless/static-debian13
COPY --from=build /external-api /external-api
EXPOSE 9090
USER nonroot:nonroot
CMD ["/external-api"]
