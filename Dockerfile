FROM golang:1.27-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /cdc ./cmd/server

FROM alpine:3.20

RUN adduser -D -u 10001 cdc && mkdir -p /data && chown cdc /data
COPY --from=build /cdc /cdc
USER cdc

ENV CDC_PORT=8080 \
    CDC_DB_PATH=/data/cdc.db

VOLUME /data
EXPOSE 8080

ENTRYPOINT ["/cdc"]
