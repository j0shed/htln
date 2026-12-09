FROM golang:1.27.3 AS builder

WORKDIR /app
COPY . .

RUN CGO_ENABLED=0 go build -ldflags "-X main.version=$(git describe --tags --always --dirty)" -o /app/server cmd/htln-hotline-server/main.go && chmod a+x /app/server

FROM scratch

COPY --from=builder /app/server /app/server
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /app/cmd/htln-hotline-server/htln/config /usr/local/var/htln/config

EXPOSE 5500 5501

ENTRYPOINT ["/app/server"]
