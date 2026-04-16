FROM golang:1.22-alpine AS builder

WORKDIR /app

RUN apk --no-cache add git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /bin/deployiq ./cmd/deployiq

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /bin/deployiq-server ./cmd/server

FROM alpine:3.19

RUN apk --no-cache add ca-certificates curl

COPY --from=builder /bin/deployiq /usr/local/bin/deployiq
COPY --from=builder /bin/deployiq-server /usr/local/bin/deployiq-server
COPY helm/ /etc/deployiq/helm/

RUN addgroup -S deployiq && adduser -S deployiq -G deployiq
USER deployiq

EXPOSE 8080

ENTRYPOINT ["deployiq-server"]
