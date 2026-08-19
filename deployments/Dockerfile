FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /server ./cmd/server
FROM alpine:3.20
RUN adduser -D -u 10001 ledger
USER ledger
WORKDIR /app
COPY --from=build /server /usr/local/bin/server
COPY migrations /app/migrations
COPY configs /app/configs
ENTRYPOINT ["server"]
